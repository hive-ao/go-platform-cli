// @author Seok Kyun. Choi.
// @since 2026-12-22
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
)

const threeProfiles = `default:
  client_id: default-id
  client_secret: default-secret
  refresh_token: rt-default
profiles:
  own:
    client_id: own-id
    client_secret: own-secret
    refresh_token: rt-own
  app:
    builtin_client: true
    refresh_token: rt-app
  bare:
`

// setConfig gives yaml to the CLI as a file or as CONFIG_DATA.
func setConfig(t *testing.T, dir, yaml string, fromEnv bool) {
	t.Helper()
	if fromEnv {
		t.Setenv(config.ConfigDataEnv, yaml)
		return
	}
	t.Setenv(config.ConfigDataEnv, "")
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestEachProfileUsesItsOwnClientAndToken(t *testing.T) {
	for _, fromEnv := range []bool{false, true} {
		dir, c := loginEnv(t)
		g := newGoogle(t)
		setConfig(t, dir, threeProfiles, fromEnv)

		// The app profile refreshes through the cloud only.
		if _, _, err := g.run(t, "channel", "view", "--profile", "app"); err != nil {
			t.Fatal(err)
		}
		if got := c.Requests("refresh"); len(got) != 1 || got[0]["refresh_token"] != "rt-app" || len(g.token) != 0 {
			t.Errorf("env=%t app: %v %v", fromEnv, got, g.token)
		}
		for profile, want := range map[string][2]string{
			"default": {"default-id", "rt-default"},
			"own":     {"own-id", "rt-own"},
		} {
			out, errOut, err := g.run(t, "channel", "view", "--profile", profile)
			if err != nil {
				t.Fatalf("env=%t %s: %v", fromEnv, profile, err)
			}
			form := g.lastToken(t)
			if form.Get("client_id") != want[0] || form.Get("refresh_token") != want[1] {
				t.Errorf("env=%t %s: client_id=%q refresh_token=%q", fromEnv, profile, form.Get("client_id"), form.Get("refresh_token"))
			}
			if strings.Contains(out+errOut, "rt-") {
				t.Errorf("token in output: %s %s", out, errOut)
			}
		}
	}
}

func TestUnknownProfileSendsNothing(t *testing.T) {
	dir, _ := loginEnv(t)
	g := newGoogle(t)
	setConfig(t, dir, threeProfiles, false)

	for _, args := range [][]string{{"channel", "view"}, {"auth", "export"}} {
		_, _, err := g.run(t, append(args, "--profile", "nope")...)
		if err == nil || cliutil.ExitCode(err) != 3 {
			t.Fatalf("%v: %v", args, err)
		}
		msg := err.Error()
		if !strings.Contains(msg, "nope") || !strings.Contains(msg, "app, bare, default, own") || strings.Contains(msg, "rt-") {
			t.Errorf("%v: %s", args, msg)
		}
	}
	out, _, err := g.run(t, "auth", "status", "--profile", "nope")
	if err != nil || decode(t, out)["tokenSource"] != "none" {
		t.Errorf("status = %s, %v", out, err)
	}
	// An entry without a token is a known profile.
	if _, _, err := g.run(t, "channel", "view", "--profile", "bare"); err == nil || cliutil.ExitCode(err) != 2 {
		t.Errorf("bare: %v", err)
	}
	if len(g.token) != 0 {
		t.Errorf("token requests: %v", g.token)
	}
}

func TestLoginOfNewProfileLeavesOthersAlone(t *testing.T) {
	dir, _ := loginEnv(t)
	g := newGoogle(t)
	setConfig(t, dir, threeProfiles, false)
	other := filepath.Join(dir, "token-own.json")
	if err := os.WriteFile(other, []byte(`{"refresh_token":"rt-file-own"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, _, err := g.run(t, "auth", "login", "--profile", "fresh"); err != nil {
		t.Fatal(err)
	}
	// Now that it has a token file the profile is known and uses the default client.
	if _, _, err := g.run(t, "channel", "view", "--profile", "fresh"); err != nil {
		t.Fatal(err)
	}
	if form := g.lastToken(t); form.Get("client_id") != "default-id" {
		t.Errorf("client_id = %q", form.Get("client_id"))
	}
	if b, _ := os.ReadFile(other); string(b) != `{"refresh_token":"rt-file-own"}` {
		t.Errorf("other token file changed: %s", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "token.json")); err == nil {
		t.Error("default token file must not be written")
	}
}

func TestDefaultProfileNameKeepsDefaultToken(t *testing.T) {
	dir, _ := loginEnv(t)
	g := newGoogle(t)
	const yaml = `default:
  profile: work
  client_id: default-id
  refresh_token: rt-default
profiles:
  other:
    refresh_token: rt-other
`
	for _, fromEnv := range []bool{false, true} {
		setConfig(t, dir, yaml, fromEnv)
		if _, _, err := g.run(t, "channel", "view"); err != nil {
			t.Fatal(err)
		}
		if form := g.lastToken(t); form.Get("refresh_token") != "rt-default" {
			t.Errorf("refresh_token = %q", form.Get("refresh_token"))
		}
		// Another chosen name does not get the default token.
		before := len(g.token)
		if _, _, err := g.run(t, "channel", "view", "--profile", "typo"); err == nil || len(g.token) != before {
			t.Errorf("typo: %v", err)
		}
	}
}
