// @author Seok Kyun. Choi.
// @since 2026-12-31

package oauthlogin

import (
	"slices"
	"testing"
)

func TestCheckReturnTo(t *testing.T) {
	for _, ok := range []string{"https://hive.example/cb", "HTTPS://hive.example:8443/a?x=1&y=2"} {
		if err := CheckReturnTo(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "http://hive.example/cb", "https:///cb", "https://:443/cb", "https://u:p@hive.example/cb", "https://hive.example/cb#f", "https://hive.example/cb#", "hive.example/cb", "https://%zz"} {
		if CheckReturnTo(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestBrowserCommand(t *testing.T) {
	const u = "https://a.example/?a=1&b=2"
	for goos, want := range map[string][]string{
		"darwin":  {"open", u},
		"linux":   {"xdg-open", u},
		"windows": {"rundll32", "url.dll,FileProtocolHandler", u},
	} {
		name, args := browserCommand(goos, u)
		if got := append([]string{name}, args...); !slices.Equal(got, want) {
			t.Errorf("%s: %q", goos, got)
		}
	}
}
