// @author Seok Kyun. Choi.
// @since 2026-12-22
package auth

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

const threeProfiles = `default:
  client_id: default-id
  client_secret: default-secret
  refresh_token: rt-default
  scopes: {gmail: readonly}
profiles:
  own:
    client_id: own-id
    client_secret: own-secret
    refresh_token: rt-own
  app:
    builtin_client: true
    refresh_token: rt-app
  shared:
    refresh_token: rt-shared
    scopes: {drive: file}
  bare:
`

func setConfig(t *testing.T, home, yaml string, fromEnv bool) {
	t.Helper()
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "")
	t.Setenv("GOOGLE_CLI_CLIENT_SECRET", "")
	if fromEnv {
		t.Setenv(config.ConfigDataEnv, yaml)
		return
	}
	t.Setenv(config.ConfigDataEnv, "")
	if err := os.WriteFile(filepath.Join(home, "config.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
}

func isArg(err error) bool {
	var a *cliutil.ArgError
	return errors.As(err, &a)
}

func TestEachProfileUsesItsOwnClientAndToken(t *testing.T) {
	for _, fromEnv := range []bool{false, true} {
		home := noUserClient(t)
		c := newCloud(t)
		f := newOAuthFake(t)
		setConfig(t, home, threeProfiles, fromEnv)

		// app 프로필은 클라우드로만 갱신한다.
		before := f.calls
		if _, _, err := execAll(t, "auth", "status", "--verify", "--profile", "app"); err != nil {
			t.Fatal(err)
		}
		if got := c.Requests("refresh"); len(got) != 1 || got[0]["refresh_token"] != "rt-app" || f.calls != before {
			t.Errorf("env=%t app: %v", fromEnv, got)
		}
		for profile, want := range map[string][2]string{
			"default": {"default-id", "rt-default"},
			"own":     {"own-id", "rt-own"},
			"shared":  {"default-id", "rt-shared"},
		} {
			out, errOut, err := execAll(t, "auth", "status", "--verify", "--profile", profile)
			if err != nil {
				t.Fatalf("env=%t %s: %v", fromEnv, profile, err)
			}
			form := f.forms[len(f.forms)-1]
			if form.Get("client_id") != want[0] || form.Get("refresh_token") != want[1] {
				t.Errorf("env=%t %s: client_id=%q refresh_token=%q", fromEnv, profile, form.Get("client_id"), form.Get("refresh_token"))
			}
			if strings.Contains(out+errOut, "rt-") {
				t.Errorf("token in output: %s %s", out, errOut)
			}
		}
	}
}

func TestProfileScopes(t *testing.T) {
	home := noUserClient(t)
	setConfig(t, home, threeProfiles, false)
	for profile, want := range map[string]map[string]string{
		"own":    nil,
		"app":    nil,
		"shared": {"drive": "file"},
		"bare":   {"gmail": "readonly"},
	} {
		t.Setenv("GOOGLE_CLI_PROFILE", profile)
		cfg, err := config.Load(nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Default.Scopes) != len(want) {
			t.Errorf("%s: %v", profile, cfg.Default.Scopes)
		}
		for k, v := range want {
			if cfg.Default.Scopes[k] != v {
				t.Errorf("%s: %v", profile, cfg.Default.Scopes)
			}
		}
		// default.scopes has gmail, which a cloud login must not ask for unasked.
		if profile == "app" {
			p, err := cfg.LoginProfile(nil, true) // app has its own (empty) scopes
			if err != nil || len(p) != 1 || p[google.SvcCalendar] == "" {
				t.Errorf("app login profile: %v %v", p, err)
			}
		}
	}
}

func TestUnknownProfileSendsNothing(t *testing.T) {
	home := noUserClient(t)
	f := newOAuthFake(t)
	setConfig(t, home, threeProfiles, false)

	for _, args := range [][]string{{"auth", "status", "--verify"}, {"auth", "export"}} {
		_, _, err := execAll(t, append(args, "--profile", "nope")...)
		if !isArg(err) {
			t.Fatalf("%v: %v", args, err)
		}
		msg := err.Error()
		if !strings.Contains(msg, "nope") || !strings.Contains(msg, "app, bare, default, own, shared") || strings.Contains(msg, "rt-") {
			t.Errorf("%v: %s", args, msg)
		}
	}
	out, _, err := execAll(t, "--agent", "auth", "status", "--profile", "nope")
	if err != nil || data(t, out)["tokenSource"] != "none" {
		t.Errorf("status = %s, %v", out, err)
	}
	if _, _, err := execAll(t, "auth", "status", "--verify", "--profile", "bare"); err == nil || isArg(err) {
		t.Errorf("bare: %v", err)
	}
	if f.calls != 0 {
		t.Errorf("requests: %d", f.calls)
	}
}

func TestLoginOfNewProfileAndTokenFileOnly(t *testing.T) {
	home := noUserClient(t)
	f := newOAuthFake(t)
	setConfig(t, home, threeProfiles, false)
	other := filepath.Join(home, "token-own.json")
	if err := os.WriteFile(other, []byte(`{"refresh_token":"rt-file-own"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, _, err := execAll(t, "auth", "login", "--profile", "fresh", "--services", "calendar"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := execAll(t, "auth", "status", "--verify", "--profile", "fresh"); err != nil {
		t.Fatal(err)
	}
	if form := f.forms[len(f.forms)-1]; form.Get("client_id") != "default-id" || form.Get("refresh_token") != "REFRESH-1" {
		t.Errorf("form = %v", form)
	}
	if b, _ := os.ReadFile(other); string(b) != `{"refresh_token":"rt-file-own"}` {
		t.Errorf("other token file changed: %s", b)
	}
	if _, err := os.Stat(filepath.Join(home, "token.json")); err == nil {
		t.Error("default token file must not be written")
	}
}

func TestDefaultProfileNameKeepsDefaultToken(t *testing.T) {
	home := noUserClient(t)
	f := newOAuthFake(t)
	const yaml = `default:
  profile: work
  client_id: default-id
  refresh_token: rt-default
profiles:
  other:
    refresh_token: rt-other
`
	for _, fromEnv := range []bool{false, true} {
		setConfig(t, home, yaml, fromEnv)
		if _, _, err := execAll(t, "auth", "status", "--verify"); err != nil {
			t.Fatal(err)
		}
		if got := f.forms[len(f.forms)-1].Get("refresh_token"); got != "rt-default" {
			t.Errorf("refresh_token = %q", got)
		}
		before := f.calls
		if _, _, err := execAll(t, "auth", "status", "--verify", "--profile", "typo"); !isArg(err) || f.calls != before {
			t.Errorf("typo: %v", err)
		}
	}
}

func TestBuiltinReadsNoConfig(t *testing.T) {
	home := noUserClient(t)
	newCloud(t)
	setConfig(t, home, "default: [broken", false)
	out, _, err := execAll(t, "--agent", "auth", "builtin")
	if err != nil || data(t, out)["builtinClientReady"] != true {
		t.Errorf("builtin = %s, %v", out, err)
	}
}

// A new login over a config token wins until the config value changes.
func TestReloginBeatsConfigToken(t *testing.T) {
	home := noUserClient(t)
	f := newOAuthFake(t)
	setConfig(t, home, threeProfiles, false)

	state := func(profile string) (rotated any, exported any) {
		t.Helper()
		out, _, err := execAll(t, "--agent", "auth", "status", "--profile", profile)
		if err != nil {
			t.Fatal(err)
		}
		rotated = data(t, out)["refreshTokenRotated"]
		out, _, err = execAll(t, "--agent", "auth", "export", "--profile", profile)
		if err != nil {
			t.Fatal(err)
		}
		return rotated, data(t, out)["refresh_token"]
	}

	if r, tok := state("own"); r != false || tok != "rt-own" {
		t.Fatalf("before login: %v %v", r, tok)
	}
	if _, _, err := execAll(t, "auth", "login", "--profile", "own", "--services", "calendar"); err != nil {
		t.Fatal(err)
	}
	if r, tok := state("own"); r != true || tok != "REFRESH-1" {
		t.Errorf("after login: %v %v", r, tok)
	}
	if _, _, err := execAll(t, "auth", "status", "--verify", "--profile", "own"); err != nil {
		t.Fatal(err)
	}
	if form := f.forms[len(f.forms)-1]; form.Get("refresh_token") != "REFRESH-1" || form.Get("client_id") != "own-id" {
		t.Errorf("request after login: %v", form)
	}
	if r, tok := state("default"); r != false || tok != "rt-default" {
		t.Errorf("other profile: %v %v", r, tok)
	}
	setConfig(t, home, strings.Replace(threeProfiles, "rt-own", "rt-own-new", 1), false)
	if r, tok := state("own"); r != false || tok != "rt-own-new" {
		t.Errorf("after the config value changed: %v %v", r, tok)
	}
}
