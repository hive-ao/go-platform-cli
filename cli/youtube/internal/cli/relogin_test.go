// @author Seok Kyun. Choi.
// @since 2026-12-25
package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
)

// expireToken makes the next command refresh.
func expireToken(t *testing.T, path string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var tok map[string]any
	if err := json.Unmarshal(b, &tok); err != nil {
		t.Fatal(err)
	}
	tok["expiry"] = "2020-01-01T00:00:00Z"
	// The fake hands out one access token; the SDK saves only when it changes.
	tok["access_token"] = "stale-at"
	b, _ = json.Marshal(tok)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// state is what status and export say about a profile's token.
func state(t *testing.T, g *google, profile string) (rotated bool, source, token string) {
	t.Helper()
	out, errOut, err := g.run(t, "auth", "status", "--profile", profile)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"rt-own", "rt-app", "rt-default", "secret-rt", "cloud-rt"} {
		if strings.Contains(out+errOut, bad) {
			t.Errorf("status leaks %s: %s %s", bad, out, errOut)
		}
	}
	st := decode(t, out)
	out, _, err = g.run(t, "auth", "export", "--profile", profile)
	if err != nil {
		t.Fatal(err)
	}
	return st["refreshTokenRotated"].(bool), st["tokenSource"].(string), decode(t, out)["refresh_token"].(string)
}

func TestReloginBeatsConfigToken(t *testing.T) {
	for _, profile := range []string{"own", "app"} { // own client, hive cloud
		t.Run(profile, func(t *testing.T) {
			dir, c := loginEnv(t)
			g := newGoogle(t)
			setConfig(t, dir, threeProfiles, false)
			old := "rt-" + profile
			path := filepath.Join(dir, "token-"+profile+".json")

			if r, src, tok := state(t, g, profile); r || src != "config" || tok != old {
				t.Fatalf("before login: %v %s %s", r, src, tok)
			}
			_, errOut, err := g.run(t, "auth", "login", "--profile", profile)
			if err != nil {
				t.Fatal(err)
			}
			noSecrets(t, errOut)
			noCloudSecrets(t, c, errOut)

			r, src, fresh := state(t, g, profile)
			want := "secret-rt"
			if profile == "app" {
				want = "cloud-rt-1-alice"
			}
			if !r || src != "file" || fresh != want {
				t.Fatalf("after login: %v %s %s", r, src, fresh)
			}

			// Two refreshes: the seed must survive the first one's save.
			for i := range 2 {
				expireToken(t, path)
				out, errOut, err := g.run(t, "channel", "view", "--profile", profile)
				if err != nil {
					t.Fatal(err)
				}
				noSecrets(t, out, errOut)
				noCloudSecrets(t, c, out, errOut)
				var used string
				if profile == "app" {
					got := c.Requests("refresh")
					if len(got) != i+1 {
						t.Fatalf("refresh = %v", got)
					}
					used = got[i]["refresh_token"].(string)
				} else {
					form := g.lastToken(t)
					used = form.Get("refresh_token")
					if form.Get("client_id") != "own-id" || form.Get("grant_type") != "refresh_token" {
						t.Errorf("refresh form = %v", form)
					}
				}
				if used != fresh {
					t.Errorf("refresh %d used %q, want %q", i, used, fresh)
				}
				if r, src, tok := state(t, g, profile); !r || src != "file" || tok != fresh {
					t.Errorf("after refresh %d: %v %s %s", i, r, src, tok)
				}
			}

			if r, src, tok := state(t, g, "default"); r || src != "config" || tok != "rt-default" {
				t.Errorf("other profile: %v %s %s", r, src, tok)
			}

			// With config data the login's file is read but never written.
			expireToken(t, path)
			before, _ := os.ReadFile(path)
			setConfig(t, dir, threeProfiles, true)
			if _, _, err := g.run(t, "channel", "view", "--profile", profile); err != nil {
				t.Fatal(err)
			}
			if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
				t.Errorf("token file rewritten: %s", after)
			}

			setConfig(t, dir, strings.Replace(threeProfiles, old, old+"-new", 1), false)
			if r, src, tok := state(t, g, profile); r || src != "config" || tok != old+"-new" {
				t.Errorf("after the config value changed: %v %s %s", r, src, tok)
			}
		})
	}
}

func TestTokenFileWithoutSeedLosesToConfig(t *testing.T) {
	dir, _ := loginEnv(t)
	g := newGoogle(t)
	setConfig(t, dir, threeProfiles, false)
	if err := os.WriteFile(filepath.Join(dir, "token-own.json"), []byte(`{"refresh_token":"secret-rt"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if r, src, tok := state(t, g, "own"); r || src != "config" || tok != "rt-own" {
		t.Errorf("got %v %s %s", r, src, tok)
	}
	if _, _, err := g.run(t, "channel", "view", "--profile", "own"); err != nil {
		t.Fatal(err)
	}
	if got := g.lastToken(t).Get("refresh_token"); got != "rt-own" {
		t.Errorf("request used %q", got)
	}
}

func TestConfigDataLoginWritesNoTokenFile(t *testing.T) {
	_, _ = loginEnv(t)
	g := newGoogle(t)
	home := t.TempDir()
	t.Setenv("YOUTUBE_CLI_HOME", home)
	t.Setenv(config.ConfigDataEnv, threeProfiles)
	_, errOut, err := g.run(t, "auth", "login", "--profile", "own", "--print-refresh-token")
	if err != nil {
		t.Fatal(err)
	}
	noSecrets(t, errOut)
	if got := files(t, home); len(got) != 0 {
		t.Errorf("files written: %v", got)
	}
	if r, src, tok := state(t, g, "own"); r || src != "config" || tok != "rt-own" {
		t.Errorf("got %v %s %s", r, src, tok)
	}
}
