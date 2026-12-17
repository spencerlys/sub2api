package handler

import (
	"net/http"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// plainAnthropicGroupRequest reports whether the request is scheduled on a
// plain Anthropic group (no forced other platform, no composite routing). Only
// then can the platform-wide "model does not exist" record answer it locally.
func plainAnthropicGroupRequest(c *gin.Context, apiKey *service.APIKey) bool {
	if c == nil || c.Request == nil || apiKey == nil || apiKey.Group == nil || apiKey.Group.Platform != service.PlatformAnthropic {
		return false
	}
	if forced, ok := middleware2.GetForcePlatformFromContext(c); ok && forced != "" && forced != service.PlatformAnthropic {
		return false
	}
	if resolved, ok := service.ResolvedTargetPlatformFromContext(c.Request.Context()); ok && resolved != service.PlatformAnthropic {
		return false
	}
	return !service.GenericCompositePoolActive(c.Request.Context())
}

// respondAnthropicModelNotFound answers exactly like Anthropic does for a model
// that does not exist, without contacting any upstream account.
func (h *GatewayHandler) respondAnthropicModelNotFound(c *gin.Context, upstreamModel string, streamStarted bool) {
	service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalModelConfiguration)
	h.handleStreamingAwareError(c, http.StatusNotFound, "not_found_error", "model: "+upstreamModel, streamStarted)
}
