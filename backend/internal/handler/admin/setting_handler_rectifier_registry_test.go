package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type rectifierRegistrySettingRepo struct {
	service.SettingRepository
	values map[string]string
}

func (r *rectifierRegistrySettingRepo) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := r.values[key]; ok {
		return v, nil
	}
	return "", service.ErrSettingNotFound
}

func (r *rectifierRegistrySettingRepo) Set(_ context.Context, key, value string) error {
	r.values[key] = value
	return nil
}

func putRectifier(t *testing.T, h *SettingHandler, body string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings/rectifier", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")
	h.UpdateRectifierSettings(c)
	var resp struct {
		Data map[string]any `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	return rec.Code, resp.Data
}

func TestUpdateRectifierSettings_SignatureRegistryFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &rectifierRegistrySettingRepo{values: map[string]string{}}
	h := &SettingHandler{settingService: service.NewSettingService(repo, &config.Config{})}

	base := `"enabled":true,"thinking_signature_enabled":true,"thinking_budget_enabled":true`

	code, data := putRectifier(t, h, `{`+base+`}`)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, true, data["signature_registry_record_enabled"], "recording defaults to on")
	require.EqualValues(t, 30, data["signature_registry_ttl_days"])

	code, data = putRectifier(t, h, `{`+base+`,"signature_registry_record_enabled":false,"signature_registry_ttl_days":7}`)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, false, data["signature_registry_record_enabled"])
	require.EqualValues(t, 7, data["signature_registry_ttl_days"])

	// A client that does not know the new fields must not reset them.
	code, data = putRectifier(t, h, `{`+base+`}`)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, false, data["signature_registry_record_enabled"])
	require.EqualValues(t, 7, data["signature_registry_ttl_days"])

	code, _ = putRectifier(t, h, `{`+base+`,"signature_registry_ttl_days":0}`)
	require.Equal(t, http.StatusBadRequest, code)
}
