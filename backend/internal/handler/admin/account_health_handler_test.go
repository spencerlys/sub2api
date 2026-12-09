//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type accountHealthReaderStub struct {
	calls       int
	rangeKey    string
	ownerFilter *int64
	ctxOwner    int64
	query       service.AccountHealthQuery
	setCalls    int
	setIDs      []int64
}

func (s *accountHealthReaderStub) GetAccountHealth(ctx context.Context, q service.AccountHealthQuery) (*service.AccountHealthReport, error) {
	s.calls++
	s.rangeKey, s.ownerFilter, s.ctxOwner, s.query = q.Range, q.OwnerUserID, adminaccess.OwnerUserID(ctx), q
	return &service.AccountHealthReport{Range: q.Range, Items: []service.AccountHealthItem{{ID: 1, Name: "a", RequestsOK: 9, ErrorsTotal: 1, ErrorRate: 0.1}}}, nil
}

func (s *accountHealthReaderStub) GetInternalUsers(context.Context) (*service.AccountHealthInternalUsers, error) {
	return &service.AccountHealthInternalUsers{UserIDs: []int64{5}, Users: []service.AccountHealthUserLabel{{ID: 5, Email: "ops@example.com"}}, Max: 100}, nil
}

func (s *accountHealthReaderStub) SetInternalUsers(_ context.Context, ids []int64) (*service.AccountHealthInternalUsers, error) {
	s.setCalls++
	s.setIDs = ids
	return &service.AccountHealthInternalUsers{UserIDs: ids, Users: []service.AccountHealthUserLabel{}, Max: 100}, nil
}

func newAccountHealthRouter(ownerID int64, reader accountHealthReader) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := &AccountHandler{adminService: &ownerScopeTestService{accounts: map[int64]*int64{}}, accountHealth: reader}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if ownerID > 0 {
			principal := &adminaccess.Principal{OwnerUserID: ownerID, Policy: adminaccess.OwnerPolicy()}
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), principal))
		}
	}, h.OwnerResourceScope)
	router.GET("/api/v1/admin/accounts/health", h.GetHealth)
	router.GET("/api/v1/admin/settings/account-health-internal-users", h.GetHealthInternalUsers)
	router.PUT("/api/v1/admin/settings/account-health-internal-users", h.UpdateHealthInternalUsers)
	// /:id 同时登记，确认 health 不会被当成账户 ID。
	router.GET("/api/v1/admin/accounts/:id", func(c *gin.Context) { c.Status(http.StatusTeapot) })
	return router
}

func accountHealthCall(router *gin.Engine, query string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/accounts/health"+query, nil))
	return w
}

func TestAccountHealthHandler_RangeValidation(t *testing.T) {
	reader := &accountHealthReaderStub{}
	router := newAccountHealthRouter(0, reader)
	for _, q := range []string{"?range=30d", "?range=14d", "?range=2h", "?range=0", "?exclude_internal=maybe", "?windows=yes"} {
		require.Equal(t, http.StatusBadRequest, accountHealthCall(router, q).Code, q)
	}
	require.Zero(t, reader.calls)

	w := accountHealthCall(router, "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "24h", reader.rangeKey)
	var body struct {
		Data service.AccountHealthReport `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "24h", body.Data.Range)
	require.Len(t, body.Data.Items, 1)
	// 响应不含请求用户身份字段（owner_user_id 为账户所有者，不是请求用户）。
	require.NotContains(t, w.Body.String(), `"user_id"`)
	require.NotContains(t, w.Body.String(), "api_key")

	require.Equal(t, http.StatusOK, accountHealthCall(router, "?range=7d").Code)
	require.Equal(t, "7d", reader.rangeKey)
	// 原有调用方：不排除、不附带矩阵。
	require.False(t, reader.query.ExcludeInternal)
	require.False(t, reader.query.IncludeWindows)

	require.Equal(t, http.StatusOK, accountHealthCall(router, "?range=1d&windows=true&exclude_internal=1").Code)
	require.Equal(t, "1d", reader.rangeKey)
	require.True(t, reader.query.ExcludeInternal)
	require.True(t, reader.query.IncludeWindows)
}

func TestAccountHealthHandler_AdminOwnerFilter(t *testing.T) {
	reader := &accountHealthReaderStub{}
	router := newAccountHealthRouter(0, reader)
	require.Equal(t, http.StatusOK, accountHealthCall(router, "?range=1h&owner_user_id=8").Code)
	require.NotNil(t, reader.ownerFilter)
	require.EqualValues(t, 8, *reader.ownerFilter)
	require.Equal(t, http.StatusBadRequest, accountHealthCall(router, "?owner_user_id=abc").Code)
	require.Equal(t, http.StatusBadRequest, accountHealthCall(router, "?owner_user_id=-1").Code)
}

func TestAccountHealthHandler_OwnerCannotFilterOtherOwners(t *testing.T) {
	reader := &accountHealthReaderStub{}
	router := newAccountHealthRouter(7, reader)

	require.Equal(t, http.StatusForbidden, accountHealthCall(router, "?owner_user_id=8").Code)
	require.Zero(t, reader.calls)
	// 所有者不得按用户或 API Key 筛选（由所有者资源中间件拦截）。
	require.Equal(t, http.StatusForbidden, accountHealthCall(router, "?user_id=1").Code)
	require.Zero(t, reader.calls)

	require.Equal(t, http.StatusOK, accountHealthCall(router, "?owner_user_id=7").Code)
	require.Nil(t, reader.ownerFilter)
	require.EqualValues(t, 7, reader.ctxOwner)

	require.Equal(t, http.StatusOK, accountHealthCall(router, "?range=1h").Code)
	require.Nil(t, reader.ownerFilter)
	require.EqualValues(t, 7, reader.ctxOwner)
}

func TestAccountHealthHandler_RouteAllowedForOwnerCatalogue(t *testing.T) {
	require.True(t, adminaccess.RouteAllowed(adminaccess.OwnerPolicy(), http.MethodGet, "/api/v1/admin/accounts/health"))
	require.False(t, adminaccess.RouteAllowed(adminaccess.OwnerPolicy(), http.MethodPost, "/api/v1/admin/accounts/health"))
}

func TestAccountHealthHandler_UnavailableWithoutService(t *testing.T) {
	router := newAccountHealthRouter(0, nil)
	require.Equal(t, http.StatusServiceUnavailable, accountHealthCall(router, "").Code)
}

// 所有者不能经健康接口传入或读取名单；名单接口本身对所有者不在准入目录中。
// exclude_internal=false 对所有者照常受理（部署中的旧前端会发送），由服务层按所有者上下文强制排除。
func TestAccountHealthHandler_OwnerCannotInfluenceInternalUsers(t *testing.T) {
	reader := &accountHealthReaderStub{}
	router := newAccountHealthRouter(7, reader)

	require.Equal(t, http.StatusOK, accountHealthCall(router, "?exclude_internal=true&internal_user_ids=7&user_ids=7").Code)
	require.True(t, reader.query.ExcludeInternal)
	require.EqualValues(t, 7, reader.ctxOwner)

	require.Equal(t, http.StatusOK, accountHealthCall(router, "?exclude_internal=false").Code)
	require.EqualValues(t, 7, reader.ctxOwner, "the service sees the owner principal and forces the exclusion")

	for _, method := range []string{http.MethodGet, http.MethodPut} {
		require.False(t, adminaccess.RouteAllowed(adminaccess.OwnerPolicy(), method, "/api/v1/admin/settings/account-health-internal-users"), method)
	}
}

func TestAccountHealthHandler_InternalUsersEndpoints(t *testing.T) {
	reader := &accountHealthReaderStub{}
	router := newAccountHealthRouter(0, reader)
	call := func(method, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/v1/admin/settings/account-health-internal-users", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		return w
	}
	w := call(http.MethodGet, "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"user_ids":[5]`)
	require.Contains(t, w.Body.String(), `"email":"ops@example.com"`)

	require.Equal(t, http.StatusBadRequest, call(http.MethodPut, `{}`).Code, "user_ids must be explicit")
	require.Equal(t, http.StatusBadRequest, call(http.MethodPut, `{"user_ids":"1"}`).Code)
	require.Zero(t, reader.setCalls)
	w = call(http.MethodPut, `{"user_ids":[3,4]}`)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, []int64{3, 4}, reader.setIDs)
	require.Equal(t, http.StatusOK, call(http.MethodPut, `{"user_ids":[]}`).Code)
	require.Equal(t, []int64{}, reader.setIDs)
}
