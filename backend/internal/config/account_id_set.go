package config

import (
	"slices"
	"strconv"
	"strings"
)

// AccountIDSet is a parsed account allowlist: a set of account IDs, or every
// account when the list contains "*". The zero value matches no account.
type AccountIDSet struct {
	all bool
	ids map[int64]struct{}
}

// ParseAccountIDSet parses account-ID list entries. Each entry may itself hold
// several comma-separated IDs, so a single environment variable ("12,34") and a
// YAML list ([12, 34]) parse the same way. "*" selects every account. Blank
// entries are skipped; anything that is not a positive integer is returned in
// invalid and otherwise ignored.
func ParseAccountIDSet(entries []string) (set AccountIDSet, invalid []string) {
	for _, entry := range entries {
		for _, part := range strings.Split(entry, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if part == "*" {
				set.all = true
				continue
			}
			id, err := strconv.ParseInt(part, 10, 64)
			if err != nil || id <= 0 {
				invalid = append(invalid, part)
				continue
			}
			if set.ids == nil {
				set.ids = make(map[int64]struct{})
			}
			set.ids[id] = struct{}{}
		}
	}
	return set, invalid
}

// All reports whether the set selects every account ("*").
func (s AccountIDSet) All() bool { return s.all }

// Empty reports whether the set selects no account at all.
func (s AccountIDSet) Empty() bool { return !s.all && len(s.ids) == 0 }

// Contains reports whether accountID is selected.
func (s AccountIDSet) Contains(accountID int64) bool {
	if s.all {
		return true
	}
	_, ok := s.ids[accountID]
	return ok
}

// String renders the set for logs: "*", the sorted IDs joined by commas, or "".
func (s AccountIDSet) String() string {
	if s.all {
		return "*"
	}
	ids := make([]int64, 0, len(s.ids))
	for id := range s.ids {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(parts, ",")
}

// NextAccounts returns the parsed gateway.tls_fingerprint.next_account_ids list.
// Invalid entries are dropped silently here; load() warns about them once.
func (c TLSFingerprintConfig) NextAccounts() AccountIDSet {
	set, _ := ParseAccountIDSet(c.NextAccountIDs)
	return set
}
