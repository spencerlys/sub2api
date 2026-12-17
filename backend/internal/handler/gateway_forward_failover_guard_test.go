package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGatewayForwardMayFailover(t *testing.T) {
	gin.SetMode(gin.TestMode)
	newCtx := func() *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
		return c
	}
	plain := &service.UpstreamFailoverError{StatusCode: http.StatusBadGateway}
	heartbeatsOnly := &service.UpstreamFailoverError{StatusCode: http.StatusBadGateway, SafeToFailoverAfterWrite: true}

	t.Run("nothing written this attempt (earlier queue ping does not count)", func(t *testing.T) {
		c := newCtx()
		_, _ = c.Writer.WriteString("event: ping\ndata: {\"type\": \"ping\"}\n\n")
		before := c.Writer.Size()
		require.True(t, gatewayForwardMayFailover(c, before, false, plain))
		require.True(t, gatewayForwardMayFailover(c, before, true, plain))
	})

	t.Run("bytes written without the heartbeat-only flag block failover", func(t *testing.T) {
		c := newCtx()
		before := c.Writer.Size()
		_, _ = c.Writer.WriteString("event: message_start\ndata: {}\n\n")
		require.False(t, gatewayForwardMayFailover(c, before, false, plain))
	})

	t.Run("keepalive-only attempt of the generic Forward may fail over", func(t *testing.T) {
		c := newCtx()
		before := c.Writer.Size()
		_, _ = c.Writer.WriteString("event: ping\ndata: {\"type\": \"ping\"}\n\n")
		require.True(t, gatewayForwardMayFailover(c, before, false, heartbeatsOnly))
	})

	t.Run("delegated OpenAI chain keeps the strict byte check", func(t *testing.T) {
		c := newCtx()
		before := c.Writer.Size()
		_, _ = c.Writer.WriteString(": ping\n\n")
		require.False(t, gatewayForwardMayFailover(c, before, true, heartbeatsOnly))
	})
}
