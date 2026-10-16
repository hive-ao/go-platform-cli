// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const profilesYAML = `default:
  credentials_file: /d/key.json
  default_property: "100"
  timeout: 45
profiles:
  work:
    credentials_file: /w/key.json
    default_property: "200"
  home:
    default_property: "300"
`

func load(t *testing.T, args ...string) (*Config, error) {
	t.Helper()
	fs := newFlags()
	fs.String("profile", "", "")
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	return Load(fs)
}

func TestLoad_LegacyFileIsDefaultProfile(t *testing.T) {
	path := writeConfig(t, "default:\n  credentials_file: /d/key.json\n  default_property: \"100\"\n")
	cfg, err := load(t, "--config", path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != DefaultProfile || cfg.Default.CredentialsFile != "/d/key.json" || cfg.Default.Property != "100" {
		t.Errorf("cfg = %+v active=%q", cfg.Default, cfg.Active)
	}

	if _, err := load(t, "--config", path, "--profile", "default"); err != nil {
		t.Errorf("--profile default on a legacy file: %v", err)
	}
}

func TestLoad_SelectProfile(t *testing.T) {
	path := writeConfig(t, profilesYAML)

	cfg, err := load(t, "--config", path, "--profile", "work")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != "work" || cfg.Default.CredentialsFile != "/w/key.json" || cfg.Default.Property != "200" || cfg.Default.Timeout != 45 {
		t.Errorf("work: %+v", cfg.Default)
	}

	// A profile does not inherit default.* fields.
	cfg, err = load(t, "--config", path, "--profile", "home")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.CredentialsFile != "" || cfg.Default.Property != "300" {
		t.Errorf("home should not inherit default.credentials_file: %+v", cfg.Default)
	}

	// Flag and env override the selected profile.
	t.Setenv("GA4_CLI_PROPERTY", "999")
	cfg, _ = load(t, "--config", path, "--profile", "work")
	if cfg.Default.Property != "999" {
		t.Errorf("env should override profile, got %q", cfg.Default.Property)
	}
	cfg, _ = load(t, "--config", path, "--profile", "work", "--credentials-file", "/f.json", "--property", "1")
	if cfg.Default.CredentialsFile != "/f.json" || cfg.Default.Property != "1" {
		t.Errorf("flag should override profile, got %+v", cfg.Default)
	}
}

func TestLoad_ProfileOrder(t *testing.T) {
	path := writeConfig(t, "default:\n  profile: home\n"+profilesYAML[len("default:\n"):])

	cfg, err := load(t, "--config", path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != "home" {
		t.Errorf("default.profile should select home, got %q", cfg.Active)
	}

	t.Setenv("GA4_CLI_PROFILE", "work")
	cfg, _ = load(t, "--config", path)
	if cfg.Active != "work" {
		t.Errorf("GA4_CLI_PROFILE should beat default.profile, got %q", cfg.Active)
	}

	cfg, _ = load(t, "--config", path, "--profile", "default")
	if cfg.Active != "default" || cfg.Default.Property != "100" {
		t.Errorf("--profile should beat env, got %q %+v", cfg.Active, cfg.Default)
	}
}

func TestLoad_UnknownProfile(t *testing.T) {
	for _, content := range []string{profilesYAML, "default:\n  default_property: \"1\"\n"} {
		path := writeConfig(t, content)
		_, err := load(t, "--config", path, "--profile", "nope", "--agent")
		var pe *ProfileError
		if !errors.As(err, &pe) || pe.Name != "nope" {
			t.Errorf("want ProfileError, got %v", err)
		}
	}

	// LoadSettings still resolves agent mode for the error envelope.
	path := writeConfig(t, "agent:\n  enabled: true\n")
	fs := newFlags("--config", path)
	fs.String("profile", "nope", "")
	cfg, err := LoadSettings(fs)
	if err != nil || !cfg.Agent.Enabled {
		t.Errorf("LoadSettings: %v %+v", err, cfg)
	}
}

func TestProfiles(t *testing.T) {
	path := writeConfig(t, profilesYAML)
	fs := newFlags("--config", path)
	fs.String("profile", "", "")
	if err := fs.Parse([]string{"--profile", "work"}); err != nil {
		t.Fatal(err)
	}
	names, byName, active, err := Profiles(fs)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(names, []string{"default", "home", "work"}) || active != "work" || byName["default"].Property != "100" {
		t.Errorf("names=%v active=%q byName=%+v", names, active, byName)
	}

	empty := writeConfig(t, "output:\n  format: json\n")
	names, _, active, err = Profiles(newFlags("--config", empty))
	if err != nil || len(names) != 0 || active != DefaultProfile {
		t.Errorf("empty file: names=%v active=%q err=%v", names, active, err)
	}
}

func TestSaveProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := SaveProfile(path, "", "/d.json", "1"); err != nil {
		t.Fatal(err)
	}
	if err := SaveProfile(path, "work", "/w.json", "2"); err != nil {
		t.Fatal(err)
	}
	if err := SaveProfile(path, "work", "", "3"); err != nil {
		t.Fatal(err)
	}

	cfg, err := load(t, "--config", path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.CredentialsFile != "/d.json" || cfg.Default.Property != "1" {
		t.Errorf("default: %+v", cfg.Default)
	}
	cfg, err = load(t, "--config", path, "--profile", "work")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.CredentialsFile != "/w.json" || cfg.Default.Property != "3" {
		t.Errorf("work should merge: %+v", cfg.Default)
	}
}
