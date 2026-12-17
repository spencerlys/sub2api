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

type injectedUsageSettingRepo struct {
	service.SettingRepository
	data map[string]string
}

func (r *injectedUsageSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	v, ok := r.data[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return v, nil
}

func (r *injectedUsageSettingRepo) Set(_ context.Context, key, value string) error {
	r.data[key] = value
	return nil
}

func (r *injectedUsageSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := map[string]string{}
	for _, k := range keys {
		if v, ok := r.data[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

type injectedUsageOffsetsEnvelope struct {
	Code int `json:"code"`
	Data struct {
		TemplateHash        string                     `json:"template_hash"`
		CurrentTemplateHash string                     `json:"current_template_hash"`
		TemplateHashMatches bool                       `json:"template_hash_matches"`
		Offsets             map[string]json.RawMessage `json:"offsets"`
	} `json:"data"`
}

func TestInjectedPromptUsageOffsetsHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &injectedUsageSettingRepo{data: map[string]string{}}
	h := &SettingHandler{settingService: service.NewSettingService(repo, &config.Config{})}
	router := gin.New()
	router.GET("/offsets", h.GetInjectedPromptUsageOffsets)
	router.PUT("/offsets", h.UpdateInjectedPromptUsageOffsets)
	do := func(method, body string) (*httptest.ResponseRecorder, injectedUsageOffsetsEnvelope) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/offsets", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		var env injectedUsageOffsetsEnvelope
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		return rec, env
	}

	rec, env := do(http.MethodGet, "")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Len(t, env.Data.CurrentTemplateHash, 64)
	require.Empty(t, env.Data.TemplateHash)
	require.False(t, env.Data.TemplateHashMatches)
	require.Empty(t, env.Data.Offsets)
	current := env.Data.CurrentTemplateHash

	rec, _ = do(http.MethodPut, `{"template_hash":"","offsets":{"claude-opus-5-5":508}}`)
	require.Equal(t, http.StatusBadRequest, rec.Code, "offsets need the template hash")

	rec, env = do(http.MethodPut, `{"template_hash":"`+current+`","offsets":{"claude-opus-5-5":508,"Claude-Sonnet-4-6-20260101":{"no_client_system":358,"with_client_system":380}}}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.True(t, env.Data.TemplateHashMatches)
	require.JSONEq(t, `508`, string(env.Data.Offsets["claude-opus-5-5"]))
	require.JSONEq(t, `{"no_client_system":358,"with_client_system":380}`, string(env.Data.Offsets["claude-sonnet-4-6"]))
	require.Contains(t, repo.data[service.SettingKeyClaudeOAuthInjectedPromptUsageOffsets], current)

	rec, env = do(http.MethodGet, "")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, current, env.Data.TemplateHash)
	require.True(t, env.Data.TemplateHashMatches)
	require.Len(t, env.Data.Offsets, 2)

	rec, env = do(http.MethodPut, `{"offsets":{}}`)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Empty(t, env.Data.Offsets, "an empty map turns the feature off")
}
