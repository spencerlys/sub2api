package service

import (
	"log/slog"
	"sync/atomic"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

// A deployment can name the models an Antigravity account serves by default:
// gateway.antigravity_default_models (GATEWAY_ANTIGRAVITY_DEFAULT_MODELS), for
// example the models the Antigravity app itself offers. Empty (the default)
// keeps the whole built-in catalogue.
//
// When it is set:
//   - an account without a model list of its own serves these models only;
//   - the admin console pre-fills the list of a new account with them;
//   - an account's own list is served exactly as saved. The entries normally
//     filled in at runtime are not added, so a model removed from an account
//     stays removed, and any other model works once it is added to that account.
//
// Each name routes to its target in the built-in catalogue, or to itself when
// the catalogue does not know it. The model allowlist still bounds everything.
var antigravityDefaultModels atomic.Pointer[map[string]string]

// SetAntigravityDefaultModels installs the default models. Call it once at
// start-up, before accounts are loaded: resolved mappings are cached per account.
// Each entry may hold several comma-separated names. It returns the names in effect.
func SetAntigravityDefaultModels(entries []string) []string {
	names := splitCommaSeparatedEntries(entries)
	if len(names) == 0 {
		antigravityDefaultModels.Store(nil)
		return nil
	}
	mapping := make(map[string]string, len(names))
	for _, name := range names {
		target := domain.DefaultAntigravityModelMapping[name]
		if target == "" {
			target = name
		}
		mapping[name] = target
	}
	antigravityDefaultModels.Store(&mapping)
	slog.Info("antigravity default models active", "models", names)
	return names
}

func antigravityDefaultModelsConfigured() bool {
	return antigravityDefaultModels.Load() != nil
}

// antigravityDefaultModelMapping is what an Antigravity account without a model
// list of its own serves. The result is shared: callers must not modify it.
func antigravityDefaultModelMapping() map[string]string {
	if mapping := antigravityDefaultModels.Load(); mapping != nil {
		return *mapping
	}
	return domain.DefaultAntigravityModelMapping
}

// AntigravityModelListRestricted reports whether this deployment narrows what
// Antigravity accounts serve, by an allowlist or by configured default models.
func AntigravityModelListRestricted() bool {
	return AntigravityModelAllowlistActive() || antigravityDefaultModelsConfigured()
}
