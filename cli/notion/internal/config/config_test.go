// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func newFlags(args ...string) *pflag.FlagSet {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	for _, n := range []string{"config", "profile", "url"} {
		fs.String(n, "", "")
	}
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		panic(err)
	}
	return fs
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"NOTION_CLI_PROFILE", "NOTION_CLI_TOKEN", "NOTION_CLI_URL", "NOTION_CLI_VERSION", "NOTION_CLI_TIMEOUT", "NOTION_CLI_OUTPUT", "NOTION_CLI_AGENT_MODE", ConfigDataEnv} {
		t.Setenv(k, "")
	}
}

func TestLoadPriority(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "c.yaml")
	_ = os.WriteFile(path, []byte("default:\n  url: http://file\n  token: t-file\nprofiles:\n  work:\n    token: t-work\n"), 0o600)

	cfg, err := Load(newFlags("--config", path))
	if err != nil || cfg.Profile.Token != "t-file" || cfg.Profile.URL != "http://file" || cfg.Profile.Timeout != 30 {
		t.Fatalf("file: %v %+v", err, cfg)
	}
	t.Setenv("NOTION_CLI_TOKEN", "t-env")
	cfg, _ = Load(newFlags("--config", path))
	if cfg.Profile.Token != "t-env" {
		t.Errorf("env token = %q", cfg.Profile.Token)
	}
	cfg, _ = Load(newFlags("--config", path, "--url", "http://flag"))
	if cfg.Profile.URL != "http://flag" {
		t.Errorf("flag url = %q", cfg.Profile.URL)
	}
	t.Setenv("NOTION_CLI_TOKEN", "")
	cfg, err = Load(newFlags("--config", path, "--profile", "work"))
	if err != nil || cfg.Profile.Token != "t-work" {
		t.Errorf("profile: %v %+v", err, cfg)
	}
	if _, err = Load(newFlags("--config", path, "--profile", "nope")); err == nil || !strings.Contains(err.Error(), "work") {
		t.Errorf("unknown profile err = %v", err)
	}
}

func TestLoadConfigDataEnv(t *testing.T) {
	clearEnv(t)
	t.Setenv(ConfigDataEnv, "default:\n  token: t-env\nprofiles:\n  b:\n    token: t-b\n")
	cfg, err := Load(newFlags("--config", filepath.Join(t.TempDir(), "missing.yaml")))
	if err != nil || cfg.Profile.Token != "t-env" {
		t.Fatalf("%v %+v", err, cfg)
	}
	cfg, err = Load(newFlags("--profile", "b"))
	if err != nil || cfg.Profile.Token != "t-b" {
		t.Errorf("profile b: %v %+v", err, cfg)
	}
}

func TestLoadConfigDataEnvParseErrorHidesValue(t *testing.T) {
	clearEnv(t)
	t.Setenv(ConfigDataEnv, "default: [secret-xyz\n  : :")
	_, err := Load(newFlags())
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}

func TestSaveAndClearToken(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "d", "c.yaml")
	if err := SaveProfile(path, "work", Profile{Token: "t1", URL: "http://u"}); err != nil {
		t.Fatal(err)
	}
	if err := SaveProfile(path, "", Profile{Token: "t0"}); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", st.Mode())
	}
	cfg, _ := Load(newFlags("--config", path, "--profile", "work"))
	if cfg.Profile.Token != "t1" || cfg.Profile.URL != "http://u" {
		t.Errorf("work = %+v", cfg.Profile)
	}
	cleared, err := ClearToken(path, "work")
	if err != nil || !cleared {
		t.Fatalf("clear: %v %v", cleared, err)
	}
	cfg, _ = Load(newFlags("--config", path, "--profile", "work"))
	if cfg.Profile.Token != "" || cfg.Profile.URL != "http://u" {
		t.Errorf("after clear work = %+v", cfg.Profile)
	}
	cfg, _ = Load(newFlags("--config", path))
	if cfg.Profile.Token != "t0" {
		t.Errorf("default token lost: %+v", cfg.Profile)
	}
	if c, err := ClearToken(filepath.Join(t.TempDir(), "none.yaml"), ""); c || err != nil {
		t.Errorf("clear missing file: %v %v", c, err)
	}
}
