package proxyurl

import (
	"net/url"
	"strings"
)

// redactedUserinfo replaces the whole userinfo (username and password) of a
// proxy URL in logs. Proxy usernames often carry session or account tokens, so
// the username is hidden too, not only the password as url.URL.Redacted does.
const redactedUserinfo = "xxxxx"

// unparseableProxyURL is logged instead of a proxy URL that cannot be parsed,
// since the raw string may still contain credentials.
const unparseableProxyURL = "<unparseable proxy URL>"

// Redact returns a proxy URL that is safe to log: scheme://host:port, with any
// userinfo replaced by "xxxxx" and path, query and fragment dropped.
//
//   - "" (direct connection) → ""
//   - "http://user:pass@1.2.3.4:8080" → "http://xxxxx@1.2.3.4:8080"
//   - "socks5://1.2.3.4:1080" → "socks5://1.2.3.4:1080"
//   - a value that does not parse as scheme://host → "<unparseable proxy URL>"
func Redact(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return unparseableProxyURL
	}
	var b strings.Builder
	b.WriteString(parsed.Scheme)
	b.WriteString("://")
	if parsed.User != nil {
		b.WriteString(redactedUserinfo)
		b.WriteByte('@')
	}
	b.WriteString(parsed.Host)
	return b.String()
}
