package handler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

// clientGuideModels mirrors testdata/client_guide_models.json. The frontend spec
// UseKeyModal.guideModels.spec.ts regenerates it from every model ID the "Use
// key" guide, the CC Switch presets and the import dialog emit; this test makes
// sure each of those IDs is one the backend actually serves on that platform.
type clientGuideModels struct {
	Antigravity            []string `json:"antigravity"`
	AntigravityPresetSlots []string `json:"antigravityPresetSlots"`
	Gemini                 []string `json:"gemini"`
}

func loadClientGuideModels(t *testing.T) clientGuideModels {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "client_guide_models.json"))
	require.NoError(t, err)
	var fixture clientGuideModels
	require.NoError(t, json.Unmarshal(raw, &fixture))
	require.NotEmpty(t, fixture.Antigravity)
	require.NotEmpty(t, fixture.AntigravityPresetSlots)
	require.NotEmpty(t, fixture.Gemini)
	return fixture
}

func TestClientGuideModels_ResolveOnTheirPlatform(t *testing.T) {
	fixture := loadClientGuideModels(t)

	// An Antigravity account without its own model_mapping uses
	// DefaultAntigravityModelMapping as an allowlist: an ID missing there is
	// rejected with 404 model_not_found before any upstream call.
	antigravityAccount := &service.Account{Platform: service.PlatformAntigravity}
	for _, id := range fixture.Antigravity {
		target, ok := domain.DefaultAntigravityModelMapping[id]
		require.Truef(t, ok, "guide model %q is not in DefaultAntigravityModelMapping", id)
		require.NotEmptyf(t, target, "guide model %q maps to an empty upstream model", id)
		require.Truef(t, antigravityAccount.IsModelSupported(id), "default Antigravity account rejects guide model %q", id)
	}

	// Preset slot IDs are what clients send on every turn: they must also be
	// advertised by /antigravity/v1/models, not only routable.
	guideIDs := make(map[string]struct{}, len(fixture.Antigravity))
	for _, id := range fixture.Antigravity {
		guideIDs[id] = struct{}{}
	}
	for _, id := range fixture.AntigravityPresetSlots {
		_, inGuide := guideIDs[id]
		require.Truef(t, inGuide, "preset slot model %q is missing from the antigravity guide list", id)
		require.Truef(t, isAntigravityLatestModel(id), "preset slot model %q is not in the advertised Antigravity catalog", id)
	}

	geminiCatalog := make(map[string]struct{}, len(geminicli.DefaultModels))
	for _, model := range geminicli.DefaultModels {
		geminiCatalog[model.ID] = struct{}{}
	}
	for _, id := range fixture.Gemini {
		_, ok := geminiCatalog[id]
		require.Truef(t, ok, "Gemini guide model %q is not in geminicli.DefaultModels", id)
	}
}
