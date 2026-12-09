//go:build unit

package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// 所有者经真实的管理员鉴权中间件进入账号健康页接口，并带上本人所有者上下文；
// 内部用户名单接口对所有者一律拒绝；普通用户两者都拒绝。
func TestAdminAuthOwnerAccountHealthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{JWT: config.JWTConfig{Secret: "test-secret", ExpireHour: 1}}
	authService := service.NewAuthService(nil, nil, nil, nil, cfg, nil, nil, nil, nil, nil, nil, nil, nil)
	users := map[int64]*service.User{
		7:  {ID: 7, Email: "owner@example.com", Role: service.RoleOwner, Status: service.StatusActive, Concurrency: 1},
		9:  {ID: 9, Email: "admin@example.com", Role: service.RoleAdmin, Status: service.StatusActive, Concurrency: 1},
		11: {ID: 11, Email: "user@example.com", Role: service.RoleUser, Status: service.StatusActive, Concurrency: 1},
	}
	userService := service.NewUserService(&stubUserRepo{getByID: func(_ context.Context, id int64) (*service.User, error) {
		if u, ok := users[id]; ok {
			clone := *u
			return &clone, nil
		}
		return nil, service.ErrUserNotFound
	}}, nil, nil, nil)

	var seenOwner int64
	router := gin.New()
	router.Use(gin.HandlerFunc(NewAdminAuthMiddleware(authService, userService, nil, nil)))
	router.GET("/api/v1/admin/accounts/health", func(c *gin.Context) {
		seenOwner = adminaccess.OwnerUserID(c.Request.Context())
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	ok := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) }
	router.GET("/api/v1/admin/accounts/:id", ok)
	router.GET("/api/v1/admin/settings/account-health-internal-users", ok)
	router.PUT("/api/v1/admin/settings/account-health-internal-users", ok)

	call := func(userID int64, method, path string) int {
		token, err := authService.GenerateToken(context.Background(), users[userID])
		require.NoError(t, err)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		router.ServeHTTP(w, req)
		return w.Code
	}

	require.Equal(t, http.StatusOK, call(7, http.MethodGet, "/api/v1/admin/accounts/health?windows=true&exclude_internal=true"))
	require.EqualValues(t, 7, seenOwner, "owner requests carry the owner principal used for scoping")
	require.Equal(t, http.StatusOK, call(9, http.MethodGet, "/api/v1/admin/accounts/health"))
	require.Zero(t, seenOwner, "admins are not owner-scoped")
	require.Equal(t, http.StatusForbidden, call(11, http.MethodGet, "/api/v1/admin/accounts/health"))

	for _, method := range []string{http.MethodGet, http.MethodPut} {
		require.Equal(t, http.StatusForbidden, call(7, method, "/api/v1/admin/settings/account-health-internal-users"), method)
		require.Equal(t, http.StatusForbidden, call(11, method, "/api/v1/admin/settings/account-health-internal-users"), method)
		require.Equal(t, http.StatusOK, call(9, method, "/api/v1/admin/settings/account-health-internal-users"), method)
	}
}
