package admin

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type accountHealthReader interface {
	GetAccountHealth(ctx context.Context, q service.AccountHealthQuery) (*service.AccountHealthReport, error)
	GetInternalUsers(ctx context.Context) (*service.AccountHealthInternalUsers, error)
	SetInternalUsers(ctx context.Context, ids []int64) (*service.AccountHealthInternalUsers, error)
}

func (h *AccountHandler) SetAccountHealthService(s *service.AccountHealthService) {
	if s != nil {
		h.accountHealth = s
	}
}

// parseOptionalBool 解析可选布尔参数（true/false/1/0），缺省为 false。
func parseOptionalBool(c *gin.Context, name string) (bool, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return false, true
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		response.BadRequest(c, "Invalid "+name)
		return false, false
	}
	return v, true
}

// GetHealth 账号健康概况。
// GET /api/v1/admin/accounts/health?range=1h|1d|24h|7d[&owner_user_id=][&exclude_internal=true][&windows=true]
//   - range：明细窗口（错误分类、百分位、最近成功/错误及原有顶层字段），默认 24h；
//   - windows=true：附带今天/24h/7d/14d/30d 用量矩阵（一次条件聚合）；
//   - exclude_internal=true：排除管理员配置的内部用户的用量与错误；管理员缺省不排除（保持原有口径）。
//
// 所有者只能看到本人账户；owner_user_id 仅供管理员筛选，所有者传入他人 ID 一律拒绝。
// 所有者的报表总是排除内部用量（由服务层强制，exclude_internal 对所有者无效）。
// 内部用户名单从不经此接口传入或返回。
func (h *AccountHandler) GetHealth(c *gin.Context) {
	if h.accountHealth == nil {
		response.Error(c, http.StatusServiceUnavailable, "账号健康统计不可用")
		return
	}
	rangeKey, err := service.ParseAccountHealthRange(c.Query("range"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	excludeInternal, ok := parseOptionalBool(c, "exclude_internal")
	if !ok {
		return
	}
	includeWindows, ok := parseOptionalBool(c, "windows")
	if !ok {
		return
	}

	var ownerFilter *int64
	if raw := strings.TrimSpace(c.Query("owner_user_id")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid owner_user_id")
			return
		}
		ownerFilter = &id
	}
	if owner := adminaccess.OwnerFromContext(c.Request.Context()); owner != nil {
		if ownerFilter != nil && *ownerFilter != owner.OwnerUserID {
			response.Forbidden(c, "账号所有者只能查看本人账户")
			return
		}
		// 归属由服务层与仓储按上下文再次限定，这里不透传筛选。
		ownerFilter = nil
	}

	report, err := h.accountHealth.GetAccountHealth(c.Request.Context(), service.AccountHealthQuery{
		Range:           rangeKey,
		OwnerUserID:     ownerFilter,
		ExcludeInternal: excludeInternal,
		IncludeWindows:  includeWindows,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, report)
}

// UpdateAccountHealthInternalUsersRequest 整体替换内部用户名单；user_ids 必须显式提交，空数组为清空。
type UpdateAccountHealthInternalUsersRequest struct {
	UserIDs *[]int64 `json:"user_ids"`
}

// GetHealthInternalUsers 账号健康“排除内部用量”的内部用户名单（仅管理员；所有者由准入目录拒绝）。
// GET /api/v1/admin/settings/account-health-internal-users
func (h *AccountHandler) GetHealthInternalUsers(c *gin.Context) {
	if h.accountHealth == nil {
		response.Error(c, http.StatusServiceUnavailable, "账号健康统计不可用")
		return
	}
	out, err := h.accountHealth.GetInternalUsers(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}

// UpdateHealthInternalUsers 整体替换内部用户名单。
// PUT /api/v1/admin/settings/account-health-internal-users
func (h *AccountHandler) UpdateHealthInternalUsers(c *gin.Context) {
	if h.accountHealth == nil {
		response.Error(c, http.StatusServiceUnavailable, "账号健康统计不可用")
		return
	}
	var req UpdateAccountHealthInternalUsersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.UserIDs == nil {
		response.BadRequest(c, "user_ids is required")
		return
	}
	out, err := h.accountHealth.SetInternalUsers(c.Request.Context(), *req.UserIDs)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, out)
}
