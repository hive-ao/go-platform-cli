// @author Seok Kyun. Choi.
// @since 2026-07-02
package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func newTestFlags(t *testing.T) *pflag.FlagSet {
	t.Helper()
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("profile", "", "")
	fs.String("host", "", "")
	fs.String("token", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	return fs
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("설정 파일 작성 실패: %v", err)
	}
	return path
}

func TestLoad_Defaults(t *testing.T) {
	flags := newTestFlags(t)
	_ = flags.Set("config", filepath.Join(t.TempDir(), "missing.yaml"))

	cfg, err := Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Output.Format != "human" {
		t.Errorf("Output.Format = %q, want %q", cfg.Output.Format, "human")
	}
	if cfg.Default.Timeout != 30 {
		t.Errorf("Default.Timeout = %d, want 30", cfg.Default.Timeout)
	}
}

func TestLoad_HostPriority(t *testing.T) {
	fileHost := "https://from-file.example.com"
	envHost := "https://from-env.example.com"
	flagHost := "https://from-flag.example.com"

	tests := []struct {
		name     string
		setEnv   bool
		setFlag  bool
		wantHost string
	}{
		{name: "파일 값만 있으면 파일 값 사용", wantHost: fileHost},
		{name: "환경변수가 파일 값을 덮어씀", setEnv: true, wantHost: envHost},
		{name: "플래그가 환경변수·파일 값을 모두 덮어씀", setEnv: true, setFlag: true, wantHost: flagHost},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfigFile(t, "default:\n  host: \""+fileHost+"\"\n")

			if tt.setEnv {
				t.Setenv("GITLAB_CLI_HOST", envHost)
			}

			flags := newTestFlags(t)
			_ = flags.Set("config", path)
			if tt.setFlag {
				_ = flags.Set("host", flagHost)
			}

			cfg, err := Load(flags)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.Default.Host != tt.wantHost {
				t.Errorf("Default.Host = %q, want %q", cfg.Default.Host, tt.wantHost)
			}
		})
	}
}

func TestLoad_OutputFormatFlags(t *testing.T) {
	tests := []struct {
		name       string
		flag       string
		wantFormat string
	}{
		{name: "--json이 config의 yaml 설정을 덮어씀", flag: "json", wantFormat: "json"},
		{name: "--yaml이 config의 yaml 설정을 덮어씀", flag: "yaml", wantFormat: "yaml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfigFile(t, "output:\n  format: \"yaml\"\n")

			flags := newTestFlags(t)
			_ = flags.Set("config", path)
			_ = flags.Set(tt.flag, "true")

			cfg, err := Load(flags)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.Output.Format != tt.wantFormat {
				t.Errorf("Output.Format = %q, want %q", cfg.Output.Format, tt.wantFormat)
			}
		})
	}
}

func TestLoad_AgentFlagEnablesAgentMode(t *testing.T) {
	flags := newTestFlags(t)
	_ = flags.Set("config", filepath.Join(t.TempDir(), "missing.yaml"))
	_ = flags.Set("agent", "true")

	cfg, err := Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.Agent.Enabled {
		t.Errorf("Agent.Enabled = false, want true")
	}
}

const profilesYAML = `default:
  profile: work
  timeout: 10
profiles:
  work:
    host: "https://gitlab.work.example.com"
    token: "work-token"
  home:
    host: "https://gitlab.home.example.com"
    token: "home-token"
`

func loadWith(t *testing.T, content string, set map[string]string) (*Config, error) {
	t.Helper()
	flags := newTestFlags(t)
	_ = flags.Set("config", writeConfigFile(t, content))
	for k, v := range set {
		_ = flags.Set(k, v)
	}
	return Load(flags)
}

func TestLoad_ProfileSelectionOrder(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		flag     string
		wantName string
		wantHost string
	}{
		{name: "default.profile", wantName: "work", wantHost: "https://gitlab.work.example.com"},
		{name: "환경변수가 default.profile을 덮음", env: "home", wantName: "home", wantHost: "https://gitlab.home.example.com"},
		{name: "플래그가 환경변수를 덮음", env: "home", flag: "work", wantName: "work", wantHost: "https://gitlab.work.example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GITLAB_CLI_PROFILE", tt.env)
			set := map[string]string{}
			if tt.flag != "" {
				set["profile"] = tt.flag
			}
			cfg, err := loadWith(t, profilesYAML, set)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.Active != tt.wantName || cfg.Default.Host != tt.wantHost {
				t.Errorf("Active=%q Host=%q, want %q %q", cfg.Active, cfg.Default.Host, tt.wantName, tt.wantHost)
			}
			if cfg.Default.Timeout != 10 {
				t.Errorf("Timeout = %d, want 10", cfg.Default.Timeout)
			}
		})
	}
}

func TestLoad_HostTokenOverrideSelectedProfile(t *testing.T) {
	t.Setenv("GITLAB_CLI_HOST", "https://env.example.com")
	t.Setenv("GITLAB_CLI_TOKEN", "env-token")

	cfg, err := loadWith(t, profilesYAML, nil)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Default.Host != "https://env.example.com" || cfg.Default.Token != "env-token" {
		t.Errorf("env가 프로필 값을 덮지 못함: %q %q", cfg.Default.Host, cfg.Default.Token)
	}

	cfg, err = loadWith(t, profilesYAML, map[string]string{"host": "https://flag.example.com", "token": "flag-token"})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Default.Host != "https://flag.example.com" || cfg.Default.Token != "flag-token" {
		t.Errorf("플래그가 env를 덮지 못함: %q %q", cfg.Default.Host, cfg.Default.Token)
	}
}

func TestLoad_LegacyFileIsProfileDefault(t *testing.T) {
	cfg, err := loadWith(t, "default:\n  host: \"https://legacy.example.com\"\n  token: \"legacy\"\n", nil)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Active != DefaultProfile || cfg.Default.Host != "https://legacy.example.com" || cfg.Default.Token != "legacy" {
		t.Errorf("legacy 파일 해석 실패: Active=%q Host=%q Token=%q", cfg.Active, cfg.Default.Host, cfg.Default.Token)
	}
}

func TestLoad_UnknownProfile(t *testing.T) {
	_, err := loadWith(t, profilesYAML, map[string]string{"profile": "nope"})
	var pe *ProfileError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want *ProfileError", err)
	}
	if pe.Name != "nope" || len(pe.Available) != 2 {
		t.Errorf("ProfileError = %+v", pe)
	}

	// 설정 파일이 없어도 "default"가 아닌 이름은 오류다.
	if _, err := loadWith(t, "", map[string]string{"profile": "nope"}); !errors.As(err, &pe) {
		t.Errorf("빈 파일에서 err = %v, want *ProfileError", err)
	}
}

func TestProfiles(t *testing.T) {
	flags := newTestFlags(t)
	_ = flags.Set("config", writeConfigFile(t, profilesYAML))
	names, byName, active, err := Profiles(flags)
	if err != nil {
		t.Fatalf("Profiles() error = %v", err)
	}
	if len(names) != 2 || names[0] != "home" || names[1] != "work" || active != "work" {
		t.Errorf("names=%v active=%q", names, active)
	}
	if byName["work"].Host != "https://gitlab.work.example.com" {
		t.Errorf("byName = %+v", byName)
	}

	flags = newTestFlags(t)
	_ = flags.Set("config", writeConfigFile(t, "default:\n  host: \"https://legacy.example.com\"\n"))
	names, _, active, _ = Profiles(flags)
	if len(names) != 1 || names[0] != "default" || active != "default" {
		t.Errorf("legacy: names=%v active=%q", names, active)
	}
}

func TestLoad_ConfigDataEnv(t *testing.T) {
	// 파일은 틀린 값, env는 맞는 값 — env가 이기고 --config 파일은 읽지 않는다.
	flags := newTestFlags(t)
	_ = flags.Set("config", writeConfigFile(t, "profiles:\n  a:\n    token: file-token\ndefault:\n  profile: a\n"))
	t.Setenv(ConfigDataEnv, "profiles:\n  a:\n    token: file-a\n  b:\n    token: env-b\ndefault:\n  profile: a\n")

	cfg, err := Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Default.Token != "file-a" {
		t.Errorf("Token = %q, want env 의 a", cfg.Default.Token)
	}

	// 프로필 선택(env)과 토큰 env 덮기는 파일일 때와 같다.
	t.Setenv("GITLAB_CLI_PROFILE", "b")
	cfg, err = Load(newTestFlags(t))
	if err != nil || cfg.Default.Token != "env-b" {
		t.Fatalf("profile b: %v %q", err, cfg.Default.Token)
	}
	t.Setenv("GITLAB_CLI_TOKEN", "override")
	cfg, err = Load(newTestFlags(t))
	if err != nil || cfg.Default.Token != "override" {
		t.Fatalf("override: %v %q", err, cfg.Default.Token)
	}
}

func TestLoad_ConfigDataEnvEmptyIsAbsent(t *testing.T) {
	t.Setenv(ConfigDataEnv, "")
	flags := newTestFlags(t)
	_ = flags.Set("config", filepath.Join(t.TempDir(), "missing.yaml"))
	if _, err := Load(flags); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv(ConfigDataEnv, "profiles: [secret-xyz\n  : :")
	_, err := Load(newTestFlags(t))
	if err == nil {
		t.Fatal("파싱 오류가 나야 한다")
	}
	if !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
