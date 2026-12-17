package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type memoryModelMarkStore struct {
	models map[string]time.Time
}

func (m *memoryModelMarkStore) RecordPlatformModelNotFound(context.Context, service.PlatformModelNotFoundRecord) (service.PlatformModelNotFoundResult, error) {
	return service.PlatformModelNotFoundResult{}, nil
}

func (m *memoryModelMarkStore) RecordPlatformModelServed(context.Context, string, string, time.Duration) (bool, error) {
	return false, nil
}

func (m *memoryModelMarkStore) ListPlatformModelsUnavailable(context.Context, string) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	for k, v := range m.models {
		out[k] = v
	}
	return out, nil
}

func (m *memoryModelMarkStore) ClearPlatformModelUnavailable(_ context.Context, _ string, model string) (bool, error) {
	_, ok := m.models[model]
	delete(m.models, model)
	return ok, nil
}

func TestAnthropicModelMarks_ListAndClear(t *testing.T) {
	gin.SetMode(gin.TestMode)
	until := time.Now().Add(time.Hour).Truncate(time.Second)
	store := &memoryModelMarkStore{models: map[string]time.Time{"claude-retired": until}}
	svc := service.NewRateLimitService(nil, nil, &config.Config{}, nil, nil)
	svc.SetPlatformModelUnavailableStore(store)
	h := &AccountHandler{rateLimitService: svc}
	router := gin.New()
	router.GET("/marks", h.ListAnthropicModelMarks)
	router.DELETE("/marks", h.ClearAnthropicModelMark)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/marks", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"model":"claude-retired"`)

	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/marks", nil))
	require.Equal(t, http.StatusBadRequest, w.Code)

	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/marks?model=claude-retired", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"cleared":true`)
	require.Empty(t, store.models)
}
