// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// Redacted replaces a secret header value in output.
const Redacted = "<redacted>"

// secretWords mark a header name as carrying a credential. A header whose
// lowercased name contains any of them is shown as Redacted unless
// --show-secrets is given.
var secretWords = []string{
	"authorization", "cookie", "token", "secret", "password", "passwd",
	"api-key", "apikey", "api_key", "session", "credential", "signature",
}

// IsSecretHeader reports whether the header name carries a credential.
func IsSecretHeader(name string) bool {
	n := strings.ToLower(name)
	for _, w := range secretWords {
		if strings.Contains(n, w) {
			return true
		}
	}
	return false
}

// Headers copies h for output with secret values replaced by Redacted (unless
// show). Keys are canonical header names; values keep their order.
func Headers(h http.Header, show bool) map[string][]string {
	out := make(map[string][]string, len(h))
	for k, vs := range h {
		cp := make([]string, len(vs))
		for i, v := range vs {
			if !show && IsSecretHeader(k) {
				cp[i] = Redacted
			} else {
				cp[i] = v
			}
		}
		out[http.CanonicalHeaderKey(k)] = cp
	}
	return out
}

// HeaderLines renders headers as "Key: value" lines sorted by key.
func HeaderLines(h map[string][]string) []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var lines []string
	for _, k := range keys {
		for _, v := range h[k] {
			lines = append(lines, k+": "+v)
		}
	}
	return lines
}

// URL returns u as a string with a password in userinfo hidden.
func URL(u *url.URL) string {
	if u == nil {
		return ""
	}
	return u.Redacted()
}

// RedactURLString is URL for a raw string; an unparsable string is returned
// unchanged.
func RedactURLString(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return s
	}
	return u.Redacted()
}
