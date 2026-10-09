// @author Seok Kyun. Choi.
// @since 2026-10-10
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
	for _, n := range []string{"config", "profile", "url", "type", "organization"} {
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

func writeConfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	y := "default:\n  url: http://localhost:9000\n  token: t-default\nprofiles:\n  cloud:\n    url: https://sonarcloud.io\n    token: t-cloud\n    type: cloud\n    organization: my-org\n"
	if err := os.WriteFile(path, []byte(y), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadProfilesAndPriority(t *testing.T) {
	path := writeConfig(t)

	cfg, err := Load(newFlags("--config", path))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ProfileName != "default" || cfg.Profile.URL != "http://localhost:9000" || cfg.Profile.Timeout != 30 {
		t.Errorf("default profile: %+v", cfg)
	}

	cfg, _ = Load(newFlags("--config", path, "--profile", "cloud"))
	if cfg.Profile.Type != "cloud" || cfg.Profile.Organization != "my-org" || cfg.Profile.Token != "t-cloud" {
		t.Errorf("cloud profile: %+v", cfg.Profile)
	}

	t.Setenv("SONAR_CLI_PROFILE", "cloud")
	t.Setenv("SONAR_CLI_ORGANIZATION", "env-org")
	cfg, _ = Load(newFlags("--config", path))
	if cfg.ProfileName != "cloud" || cfg.Profile.Organization != "env-org" {
		t.Errorf("env should select profile and beat file: %+v", cfg)
	}

	cfg, _ = Load(newFlags("--config", path, "--organization", "flag-org", "--agent"))
	if cfg.Profile.Organization != "flag-org" || !cfg.Agent.Enabled {
		t.Errorf("flag should beat env: %+v agent=%v", cfg.Profile, cfg.Agent.Enabled)
	}
}

func TestLoadUnknownProfile(t *testing.T) {
	_, err := Load(newFlags("--config", writeConfig(t), "--profile", "nope"))
	if err == nil || !strings.Contains(err.Error(), "cloud") {
		t.Errorf("want error listing available profiles, got %v", err)
	}
}

func TestSaveProfilePreservesOthers(t *testing.T) {
	path := writeConfig(t)
	if err := SaveProfile(path, "local", Profile{URL: "http://localhost:9001", Token: "t-local"}); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", st.Mode().Perm())
	}
	for name, want := range map[string]string{"": "http://localhost:9000", "cloud": "https://sonarcloud.io", "local": "http://localhost:9001"} {
		cfg, err := Load(newFlags("--config", path, "--profile", name))
		if err != nil || cfg.Profile.URL != want {
			t.Errorf("profile %q: url=%q err=%v, want %q", name, cfg.Profile.URL, err, want)
		}
	}
}
