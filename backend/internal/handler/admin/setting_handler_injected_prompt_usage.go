package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// UpdateInjectedPromptUsageOffsetsRequest replaces the whole offsets setting.
// An empty offsets map turns the feature off for every group.
type UpdateInjectedPromptUsageOffsetsRequest struct {
	TemplateHash string                                       `json:"template_hash"`
	Offsets      map[string]service.InjectedPromptUsageOffset `json:"offsets"`
}

func (h *SettingHandler) injectedPromptUsageOffsetsResponse(c *gin.Context, settings *service.InjectedPromptUsageOffsetSettings) {
	current := h.settingService.CurrentClaudeOAuthInjectedTemplateHash(c.Request.Context())
	offsets := settings.Offsets
	if offsets == nil {
		offsets = map[string]service.InjectedPromptUsageOffset{}
	}
	response.Success(c, dto.InjectedPromptUsageOffsetSettings{
		TemplateHash:        settings.TemplateHash,
		CurrentTemplateHash: current,
		TemplateHashMatches: settings.TemplateHash != "" && settings.TemplateHash == current,
		Offsets:             offsets,
	})
}

// GetInjectedPromptUsageOffsets returns the calibrated injected-prompt offsets
// and the current injected template hash.
// GET /api/v1/admin/settings/injected-prompt-usage-offsets
func (h *SettingHandler) GetInjectedPromptUsageOffsets(c *gin.Context) {
	settings, err := h.settingService.GetInjectedPromptUsageOffsetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	h.injectedPromptUsageOffsetsResponse(c, settings)
}

// UpdateInjectedPromptUsageOffsets stores the calibrated injected-prompt offsets.
// PUT /api/v1/admin/settings/injected-prompt-usage-offsets
func (h *SettingHandler) UpdateInjectedPromptUsageOffsets(c *gin.Context) {
	var req UpdateInjectedPromptUsageOffsetsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	settings, err := h.settingService.SetInjectedPromptUsageOffsetSettings(c.Request.Context(), &service.InjectedPromptUsageOffsetSettings{
		TemplateHash: req.TemplateHash,
		Offsets:      req.Offsets,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	h.injectedPromptUsageOffsetsResponse(c, settings)
}
