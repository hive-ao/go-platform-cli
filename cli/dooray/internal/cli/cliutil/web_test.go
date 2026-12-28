// @author Seok Kyun. Choi.
// @since 2026-12-28

package cliutil

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cache"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

type fakeMe struct {
	mail  string
	err   error
	calls int
}

func (f *fakeMe) GetMe() (*dooray.Me, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return &dooray.Me{ExternalEmailAddress: f.mail}, nil
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// probeStub replaces the sign-in probe and records its requests.
func probeStub(t *testing.T, status int, err error) *[]*http.Request {
	t.Helper()
	var requests []*http.Request
	old := webProbeTransport
	t.Cleanup(func() { webProbeTransport = old })
	webProbeTransport = roundTrip(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r)
		if err != nil {
			return nil, err
		}
		header := http.Header{"Location": {"https://elsewhere.example.com/"}}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})
	return &requests
}

func webConfig(t *testing.T, host string) *config.Config {
	t.Helper()
	cfg := &config.Config{Active: config.DefaultProfile}
	cfg.Dooray.Host, cfg.Dooray.Token = host, "t1:secret"
	cfg.Cache.Path = filepath.Join(t.TempDir(), "cache.json")
	return cfg
}

func webFlags(refresh bool) *pflag.FlagSet {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.Bool("refresh", refresh, "")
	return fs
}

func TestWebBaseConfigured(t *testing.T) {
	requests := probeStub(t, http.StatusFound, nil)
	me := &fakeMe{mail: "a@example.com"}

	own := webConfig(t, "https://api.dooray.example")
	own.Dooray.Web = "https://own.example.com/"
	if got := WebBase(webFlags(false), own, me); got != "https://own.example.com" {
		t.Errorf("own web: got %q", got)
	}

	other := webConfig(t, "https://api.dooray.example")
	other.Profiles = map[string]*config.Profile{
		"a": {Token: "t2:x", Web: "https://wrong.example.com"},
		"b": {Token: "t1:x", Web: "https://same.example.com/"},
	}
	if got := WebBase(webFlags(false), other, me); got != "https://same.example.com" {
		t.Errorf("same tenant: got %q", got)
	}
	if me.calls != 0 || len(*requests) != 0 {
		t.Errorf("guessed although configured: calls=%d requests=%d", me.calls, len(*requests))
	}
}

func TestWebBaseGuess(t *testing.T) {
	const host, want = "https://api.dooray.example", "https://example.dooray.example"
	cases := []struct {
		name   string
		host   string
		me     fakeMe
		status int
		err    error
		want   string
		probes int
		// recorded reports whether the answer is kept in the cache.
		recorded bool
	}{
		{name: "found", me: fakeMe{mail: "a@Example.co.kr"}, status: 302, want: want, probes: 1, recorded: true},
		{name: "no such company", me: fakeMe{mail: "a@example.com"}, status: 404, probes: 1, recorded: true},
		{name: "server error", me: fakeMe{mail: "a@example.com"}, status: 500, probes: 1},
		{name: "not a redirect", me: fakeMe{mail: "a@example.com"}, status: 200, probes: 1},
		{name: "public mail", me: fakeMe{mail: "a@gmail.com"}, status: 302, recorded: true},
		{name: "no mail", status: 302, recorded: true},
		{name: "host without api.", host: "https://dooray.example", me: fakeMe{mail: "a@example.com"}, status: 302},
		{name: "timeout", me: fakeMe{mail: "a@example.com"}, err: context.DeadlineExceeded, probes: 1},
		{name: "GetMe error", me: fakeMe{err: errors.New("boom")}, status: 302},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requests := probeStub(t, c.status, c.err)
			if c.host == "" {
				c.host = host
			}
			cfg := webConfig(t, c.host)
			me := c.me

			if got := WebBase(webFlags(false), cfg, &me); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
			if len(*requests) != c.probes {
				t.Fatalf("probes = %d, want %d", len(*requests), c.probes)
			}
			for _, r := range *requests {
				if r.Header.Get("Authorization") != "" {
					t.Error("probe carried the token")
				}
				if r.URL.String() != want+"/auth/signin?nextUrl=%2F" {
					t.Errorf("probe url = %s", r.URL)
				}
			}
			if got := cache.Load(cfg.Cache.Path).Web("t1", cacheTTL(cfg)) != nil; got != c.recorded {
				t.Errorf("recorded = %t, want %t", got, c.recorded)
			}

			if c.recorded {
				calls, probes := me.calls, len(*requests)
				if got := WebBase(webFlags(false), cfg, &me); got != c.want || me.calls != calls || len(*requests) != probes {
					t.Errorf("second run: got %q, calls %d->%d, probes %d->%d", got, calls, me.calls, probes, len(*requests))
				}
				WebBase(webFlags(true), cfg, &me)
				if me.calls != calls+1 {
					t.Errorf("--refresh did not look up again: calls=%d", me.calls)
				}
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(cfg.Cache.Path), "config.yaml")); err == nil {
				t.Error("config file was written")
			}
		})
	}
}
