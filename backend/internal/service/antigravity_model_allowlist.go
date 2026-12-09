package service

import (
	"log/slog"
	"strings"
	"sync/atomic"
)

// A deployment can limit which models its Antigravity accounts serve, whatever
// each account's own model list says: gateway.antigravity_allowed_model_prefixes
// (GATEWAY_ANTIGRAVITY_ALLOWED_MODEL_PREFIXES), for example "gemini-4-" to serve
// the Gemini 4 series only. Empty (the default) changes nothing.
//
// It is applied to the effective model mapping of every Antigravity account -
// the default catalogue of an account without a list, an explicit list, and the
// entries filled in at runtime - so routing, the connection test and the public
// model list all agree, and an account added later is covered without anyone
// editing its list. An account's own list can narrow the set further but cannot
// widen it.
var antigravityAllowedModelPrefixes atomic.Pointer[[]string]

// SetAntigravityAllowedModelPrefixes installs the allowlist. Call it once at
// start-up, before accounts are loaded: resolved mappings are cached per account.
// Each entry may hold several comma-separated prefixes, so one environment
// variable and a YAML list read the same. It returns the prefixes in effect.
func SetAntigravityAllowedModelPrefixes(entries []string) []string {
	prefixes := splitCommaSeparatedEntries(entries)
	if len(prefixes) == 0 {
		antigravityAllowedModelPrefixes.Store(nil)
		return nil
	}
	antigravityAllowedModelPrefixes.Store(&prefixes)
	slog.Info("antigravity model allowlist active", "allowed_prefixes", prefixes)
	return prefixes
}

// splitCommaSeparatedEntries flattens entries that may each hold several
// comma-separated values, dropping blanks and repeats and keeping the order.
func splitCommaSeparatedEntries(entries []string) []string {
	values := make([]string, 0, len(entries))
	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		for _, part := range strings.Split(entry, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if _, dup := seen[part]; dup {
				continue
			}
			seen[part] = struct{}{}
			values = append(values, part)
		}
	}
	return values
}

func antigravityModelAllowlist() []string {
	if p := antigravityAllowedModelPrefixes.Load(); p != nil {
		return *p
	}
	return nil
}

// AntigravityModelAllowlistActive reports whether this deployment restricts the
// models of its Antigravity accounts.
func AntigravityModelAllowlistActive() bool {
	return len(antigravityModelAllowlist()) > 0
}

func antigravityModelNameAllowed(name string, prefixes []string) bool {
	name = strings.TrimSpace(name)
	for _, prefix := range prefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// restrictAntigravityModelMapping keeps the entries whose requested name and
// upstream target both carry an allowed prefix. The target is checked as well so
// an alias cannot send an allowed name upstream as a model outside the list.
// It never modifies its argument, which may be the shared default catalogue.
func restrictAntigravityModelMapping(mapping map[string]string) map[string]string {
	prefixes := antigravityModelAllowlist()
	if len(prefixes) == 0 || len(mapping) == 0 {
		return mapping
	}
	restricted := make(map[string]string, len(mapping))
	for requested, target := range mapping {
		if antigravityModelNameAllowed(requested, prefixes) && antigravityModelNameAllowed(target, prefixes) {
			restricted[requested] = target
		}
	}
	return restricted
}

// antigravityAllowlistDeniesAll reports an Antigravity account whose model list
// has nothing left under the allowlist. Elsewhere an empty mapping means "no
// restriction"; here it must mean "serves nothing".
func (a *Account) antigravityAllowlistDeniesAll(mapping map[string]string) bool {
	return a != nil && a.Platform == PlatformAntigravity && len(mapping) == 0 && len(antigravityModelAllowlist()) > 0
}

// AntigravityDefaultModelCatalogue is the default Antigravity model mapping as
// this deployment serves it: the configured default models or the whole
// catalogue, limited to the allowed part. The admin console uses it to pre-fill
// the model list of a new account.
func AntigravityDefaultModelCatalogue() map[string]string {
	return restrictAntigravityModelMapping(antigravityDefaultModelMapping())
}
