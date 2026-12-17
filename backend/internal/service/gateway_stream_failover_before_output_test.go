//go:build unit

package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const queueWaitPing = "event: ping\ndata: {\"type\": \"ping\"}\n\n"

func newStreamFailoverTestContext(t *testing.T, queuePing bool) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	if queuePing {
		// The handler already flushed an SSE ping while the request queued for a slot.
		c.Header("Content-Type", "text/event-stream")
		_, err := c.Writer.WriteString(queueWaitPing)
		require.NoError(t, err)
		c.Writer.Flush()
	}
	return c, rec
}

// B1: a read error before any upstream event must fail over even when a queue
// wait ping was written before this attempt started.
func TestHandleStreamingResponse_ReadErrorAfterQueuePing_FailsOver(t *testing.T) {
	svc := newMinimalGatewayService()
	c, rec := newStreamFailoverTestContext(t, true)
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: &streamReadCloser{err: io.ErrUnexpectedEOF}}

	result, err := svc.handleStreamingResponse(context.Background(), resp, c, &Account{ID: 1}, time.Now(), "model", "model", false)

	require.Nil(t, result)
	var failoverErr *UpstreamFailoverError
	require.True(t, errors.As(err, &failoverErr), "expected failover, got %v", err)
	require.Equal(t, http.StatusBadGateway, failoverErr.StatusCode)
	require.True(t, failoverErr.RetryableOnSameAccount)
	require.False(t, failoverErr.SafeToFailoverAfterWrite, "this attempt wrote nothing, the handler's byte check already allows failover")
	require.Equal(t, queueWaitPing, rec.Body.String(), "no error frame may reach the client before failover")
}

// B2(b): an upstream 200 stream that ends with no event at all fails over,
// also after a queue wait ping.
func TestHandleStreamingResponse_EmptyStreamAfterQueuePing_FailsOver(t *testing.T) {
	svc := newMinimalGatewayService()
	c, rec := newStreamFailoverTestContext(t, true)
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: &streamReadCloser{}}

	result, err := svc.handleStreamingResponse(context.Background(), resp, c, &Account{ID: 1}, time.Now(), "model", "model", false)

	require.Nil(t, result)
	var failoverErr *UpstreamFailoverError
	require.ErrorAs(t, err, &failoverErr)
	require.False(t, failoverErr.RetryableOnSameAccount)
	require.Contains(t, ExtractUpstreamErrorMessage(failoverErr.ResponseBody), "ended before any event")
	require.Equal(t, queueWaitPing, rec.Body.String())
}

// A stream that forwarded events but lost its terminal event keeps today's
// behaviour: no failover (output already reached the client), usage returned.
func TestHandleStreamingResponse_TruncatedAfterOutput_NoFailover(t *testing.T) {
	svc := newMinimalGatewayService()
	c, rec := newStreamFailoverTestContext(t, false)
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: &streamReadCloser{
		payload: []byte("event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":5}}}\n\n"),
	}}

	result, err := svc.handleStreamingResponse(context.Background(), resp, c, &Account{ID: 1}, time.Now(), "model", "model", false)

	require.ErrorContains(t, err, "missing terminal event")
	var failoverErr *UpstreamFailoverError
	require.False(t, errors.As(err, &failoverErr))
	require.NotNil(t, result)
	require.Equal(t, 5, result.usage.InputTokens)
	require.Contains(t, rec.Body.String(), "message_start")
}

// A partial event (no terminating blank line) means the upstream started to
// answer: keep today's behaviour and do not fail over.
func TestHandleStreamingResponse_PartialEventThenEOF_NoFailover(t *testing.T) {
	svc := newMinimalGatewayService()
	c, _ := newStreamFailoverTestContext(t, false)
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: &streamReadCloser{
		payload: []byte("event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":5}}}\n"),
	}}

	_, err := svc.handleStreamingResponse(context.Background(), resp, c, &Account{ID: 1}, time.Now(), "model", "model", false)

	require.ErrorContains(t, err, "missing terminal event")
	var failoverErr *UpstreamFailoverError
	require.False(t, errors.As(err, &failoverErr))
}

// B2(c): the upstream goes idle before its first event. The attempt only wrote
// its own keepalive pings, so it fails over and flags the written bytes as
// safe (no model output); no stream_timeout frame reaches the client.
func TestHandleStreamingResponse_IdleTimeoutBeforeFirstEvent_FailsOver(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &GatewayService{
		cfg: &config.Config{Gateway: config.GatewayConfig{
			StreamDataIntervalTimeout: 2,
			StreamKeepaliveInterval:   1,
			MaxLineSize:               defaultMaxLineSize,
		}},
		rateLimitService: &RateLimitService{},
	}
	c, rec := newStreamFailoverTestContext(t, false)
	pr, pw := io.Pipe()
	defer func() { _ = pw.Close() }()
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: pr}

	result, err := svc.handleStreamingResponse(context.Background(), resp, c, &Account{ID: 1}, time.Now(), "model", "model", false)
	_ = pr.Close()

	require.Nil(t, result)
	var failoverErr *UpstreamFailoverError
	require.ErrorAs(t, err, &failoverErr)
	require.Equal(t, http.StatusBadGateway, failoverErr.StatusCode)
	require.False(t, failoverErr.RetryableOnSameAccount)
	require.True(t, failoverErr.SafeToFailoverAfterWrite, "only keepalive pings were written during this attempt")
	require.Contains(t, rec.Body.String(), "event: ping")
	require.NotContains(t, rec.Body.String(), "stream_timeout")
	require.NotContains(t, rec.Body.String(), "event: error")
}

// Idle timeout after upstream output keeps today's behaviour: an in-stream
// stream_timeout error frame and no failover.
func TestHandleStreamingResponse_IdleTimeoutAfterOutput_SendsErrorFrame(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &GatewayService{
		cfg: &config.Config{Gateway: config.GatewayConfig{
			StreamDataIntervalTimeout: 1,
			MaxLineSize:               defaultMaxLineSize,
		}},
		rateLimitService: &RateLimitService{},
	}
	c, rec := newStreamFailoverTestContext(t, false)
	pr, pw := io.Pipe()
	defer func() { _ = pw.Close() }()
	go func() {
		_, _ = pw.Write([]byte("event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":5}}}\n\n"))
	}()
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: pr}

	result, err := svc.handleStreamingResponse(context.Background(), resp, c, &Account{ID: 1}, time.Now(), "model", "model", false)
	_ = pr.Close()

	require.ErrorContains(t, err, "stream data interval timeout")
	var failoverErr *UpstreamFailoverError
	require.False(t, errors.As(err, &failoverErr))
	require.NotNil(t, result)
	require.Contains(t, rec.Body.String(), "stream_timeout")
}

// B3: when the stream code writes its own terminal error frame it records the
// ops stream error and marks the response committed, so the handler does not
// append a second generic error frame.
func TestHandleStreamingResponse_InStreamErrorFrameMarksCommitted(t *testing.T) {
	svc := newMinimalGatewayService()
	c, rec := newStreamFailoverTestContext(t, false)
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: &streamReadCloser{
		payload: []byte("event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":5}}}\n\n"),
		err:     io.ErrUnexpectedEOF,
	}}

	_, err := svc.handleStreamingResponse(context.Background(), resp, c, &Account{ID: 1}, time.Now(), "model", "model", false)

	require.ErrorContains(t, err, "stream read error")
	require.True(t, IsResponseCommitted(c))
	streamErr, ok := GetOpsStreamError(c)
	require.True(t, ok)
	require.Equal(t, "stream_read_error", streamErr.ErrType)
	require.Equal(t, http.StatusBadGateway, streamErr.IntendedStatus)
	require.Equal(t, 1, strings.Count(rec.Body.String(), "event: error"))
}
