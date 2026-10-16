// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func flagSet(t *testing.T, args ...string) *pflag.FlagSet {
	t.Helper()
	t.Setenv("GRAFANA_CLI_PROFILE", "")
	t.Setenv("GRAFANA_CLI_HOST", "")
	t.Setenv("GRAFANA_CLI_TOKEN", "")
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("profile", "", "")
	fs.String("host", "", "")
	fs.String("token", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	return fs
}

const legacy = "default:\n  host: https://legacy.example.com\n  token: LEGACY\n  timeout: 10\n"

func TestLoad_LegacyFileIsDefaultProfile(t *testing.T) {
	path := writeConfig(t, legacy)
	cfg, err := LoadRequired(flagSet(t, "--config", path))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != DefaultProfile || cfg.Default.Host != "https://legacy.example.com" || cfg.Default.Token != "LEGACY" || cfg.Default.Timeout != 10 {
		t.Errorf("cfg = %+v active=%s", cfg.Default, cfg.Active)
	}
}

const multi = legacy + "  profile: ops\nprofiles:\n  ops:\n    host: https://ops.example.com\n    token: OPS\n  stage:\n    host: https://stage.example.com\n"

func TestLoad_SelectionOrder(t *testing.T) {
	path := writeConfig(t, multi)

	cfg, err := Load(flagSet(t, "--config", path))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != "ops" || cfg.Default.Host != "https://ops.example.com" || cfg.Default.Token != "OPS" {
		t.Errorf("default.profile: %+v", cfg.Default)
	}

	fs := flagSet(t, "--config", path)
	t.Setenv("GRAFANA_CLI_PROFILE", "default")
	if cfg, _ = Load(fs); cfg.Active != "default" || cfg.Default.Token != "LEGACY" {
		t.Errorf("env: %+v", cfg.Default)
	}

	fs = flagSet(t, "--config", path, "--profile", "stage")
	t.Setenv("GRAFANA_CLI_PROFILE", "default")
	if cfg, _ = Load(fs); cfg.Active != "stage" || cfg.Default.Host != "https://stage.example.com" {
		t.Errorf("flag: %+v", cfg.Default)
	}
	// stage has no token: it must not inherit default.token.
	if cfg.Default.Token != "" {
		t.Errorf("stage inherited token %q", cfg.Default.Token)
	}
	if _, err := LoadRequired(fs); err == nil {
		t.Error("stage는 토큰이 없는데 LoadRequired가 통과했다")
	}
	if cfg.Default.Timeout != 10 {
		t.Errorf("timeout은 전역이어야 한다: %d", cfg.Default.Timeout)
	}
}

func TestLoad_OverridesApplyToSelectedProfile(t *testing.T) {
	path := writeConfig(t, multi)
	fs := flagSet(t, "--config", path, "--token", "FLAG")
	t.Setenv("GRAFANA_CLI_HOST", "https://env.example.com")
	cfg, err := Load(fs)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != "ops" || cfg.Default.Host != "https://env.example.com" || cfg.Default.Token != "FLAG" {
		t.Errorf("cfg = %+v", cfg.Default)
	}
}

func TestLoad_UnknownProfile(t *testing.T) {
	path := writeConfig(t, multi)
	_, err := Load(flagSet(t, "--config", path, "--profile", "nope"))
	var pe *ProfileError
	if !errors.As(err, &pe) || pe.Name != "nope" || len(pe.Available) != 3 {
		t.Fatalf("err = %v", err)
	}

	// Without a profiles section only "default" exists.
	path = writeConfig(t, legacy)
	if _, err := Load(flagSet(t, "--config", path, "--profile", "ops")); !errors.As(err, &pe) {
		t.Errorf("legacy + unknown profile: %v", err)
	}
}

func TestLoadGlobal_IgnoresUnknownProfile(t *testing.T) {
	path := writeConfig(t, multi+"agent:\n  enabled: true\n")
	cfg, err := LoadGlobal(flagSet(t, "--config", path, "--profile", "nope"))
	if err != nil || !cfg.Agent.Enabled {
		t.Errorf("cfg=%+v err=%v", cfg, err)
	}
}

func TestProfiles(t *testing.T) {
	path := writeConfig(t, multi)
	names, byName, active, err := Profiles(flagSet(t, "--config", path, "--profile", "nope"))
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 3 || names[0] != "default" || names[1] != "ops" || names[2] != "stage" || active != "nope" {
		t.Errorf("names=%v active=%s", names, active)
	}
	if byName["default"].Host != "https://legacy.example.com" {
		t.Errorf("default = %+v", byName["default"])
	}

	names, _, _, _ = Profiles(flagSet(t, "--config", writeConfig(t, "")))
	if len(names) != 0 {
		t.Errorf("빈 설정의 프로필 = %v", names)
	}
}

func TestSaveProfile(t *testing.T) {
	path := writeConfig(t, legacy+"output:\n  format: json\n")

	if err := SaveProfile(path, "ops", "https://ops.example.com", "OPS"); err != nil {
		t.Fatal(err)
	}
	if err := SaveProfile(path, DefaultProfile, "https://new.example.com", "NEW"); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(flagSet(t, "--config", path, "--profile", "ops"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.Host != "https://ops.example.com" || cfg.Default.Token != "OPS" || cfg.Output.Format != "json" {
		t.Errorf("ops = %+v output=%s", cfg.Default, cfg.Output.Format)
	}
	cfg, _ = Load(flagSet(t, "--config", path))
	if cfg.Default.Host != "https://new.example.com" || cfg.Default.Token != "NEW" || cfg.Default.Timeout != 10 {
		t.Errorf("default = %+v", cfg.Default)
	}
	if _, ok := cfg.Profiles[DefaultProfile]; ok {
		t.Error("default는 profiles.default가 아니라 default 섹션에 저장돼야 한다")
	}
}
