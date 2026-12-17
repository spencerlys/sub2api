package admin

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type anthropicModelMarkItem struct {
	Model string    `json:"model"`
	Until time.Time `json:"until"`
}

// ListAnthropicModelMarks lists the models currently hidden platform-wide
// because Anthropic answered "model does not exist" (read from Redis only).
//
// GET /api/v1/admin/accounts/anthropic-model-marks
func (h *AccountHandler) ListAnthropicModelMarks(c *gin.Context) {
	if h.rateLimitService == nil {
		response.Error(c, http.StatusServiceUnavailable, "rate limit service unavailable")
		return
	}
	marks, err := h.rateLimitService.AnthropicModelNotFoundMarks(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items := make([]anthropicModelMarkItem, 0, len(marks))
	for model, until := range marks {
		items = append(items, anthropicModelMarkItem{Model: model, Until: until.UTC()})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Model < items[j].Model })
	response.Success(c, gin.H{"items": items})
}

// ClearAnthropicModelMark removes one platform-wide mark and its per-account
// 404 records. Other instances stop hiding the model within seconds.
//
// DELETE /api/v1/admin/accounts/anthropic-model-marks?model=<name>
func (h *AccountHandler) ClearAnthropicModelMark(c *gin.Context) {
	if h.rateLimitService == nil {
		response.Error(c, http.StatusServiceUnavailable, "rate limit service unavailable")
		return
	}
	model := strings.TrimSpace(c.Query("model"))
	if model == "" || len(model) > 200 {
		response.BadRequest(c, "model is required")
		return
	}
	cleared, err := h.rateLimitService.ClearAnthropicModelNotFoundMark(c.Request.Context(), model)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"model": model, "cleared": cleared})
}
