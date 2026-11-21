// @author Seok Kyun. Choi.
// @since 2026-07-12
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

func TestLoad_TokenPriority(t *testing.T) {
	fileToken := "ghp_from_file"
	envToken := "ghp_from_env"
	flagToken := "ghp_from_flag"

	tests := []struct {
		name      string
		setEnv    bool
		setFlag   bool
		wantToken string
	}{
		{name: "파일 값만 있으면 파일 값 사용", wantToken: fileToken},
		{name: "환경변수가 파일 값을 덮어씀", setEnv: true, wantToken: envToken},
		{name: "플래그가 환경변수·파일 값을 모두 덮어씀", setEnv: true, setFlag: true, wantToken: flagToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfigFile(t, "default:\n  token: \""+fileToken+"\"\n")

			if tt.setEnv {
				t.Setenv("GITHUB_CLI_TOKEN", envToken)
			}

			flags := newTestFlags(t)
			_ = flags.Set("config", path)
			if tt.setFlag {
				_ = flags.Set("token", flagToken)
			}

			cfg, err := Load(flags)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.Default.Token != tt.wantToken {
				t.Errorf("Default.Token = %q, want %q", cfg.Default.Token, tt.wantToken)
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

const legacyYAML = "default:\n  token: legacy-token\n  timeout: 10\n"

const profilesYAML = "default:\n  token: legacy-token\n  host: https://ghe.legacy.example.com\n  profile: work\n" +
	"profiles:\n  work:\n    token: work-token\n    host: https://ghe.work.example.com\n  home:\n    token: home-token\n"

func loadProfile(t *testing.T, content, profileFlag string) (*Config, error) {
	t.Helper()
	flags := newTestFlags(t)
	flags.String("profile", "", "")
	_ = flags.Set("config", writeConfigFile(t, content))
	if profileFlag != "" {
		_ = flags.Set("profile", profileFlag)
	}
	return Load(flags)
}

func TestLoad_LegacyFileIsProfileDefault(t *testing.T) {
	t.Setenv("GITHUB_CLI_PROFILE", "")
	cfg, err := loadProfile(t, legacyYAML, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != DefaultProfile || cfg.Default.Token != "legacy-token" || cfg.Default.Host != "" || cfg.Default.Timeout != 10 {
		t.Errorf("legacy 파일 해석이 달라짐: Active=%q %+v", cfg.Active, cfg.Default)
	}
}

func TestLoad_ProfileSelectionOrder(t *testing.T) {
	tests := []struct {
		name, env, flag, wantName, wantToken, wantHost string
	}{
		{name: "default.profile", wantName: "work", wantToken: "work-token", wantHost: "https://ghe.work.example.com"},
		{name: "환경변수가 default.profile을 덮음", env: "home", wantName: "home", wantToken: "home-token"},
		{name: "플래그가 환경변수를 덮음", env: "home", flag: "work", wantName: "work", wantToken: "work-token", wantHost: "https://ghe.work.example.com"},
		{name: "default 지정은 default.* 그대로", flag: "default", wantName: "default", wantToken: "legacy-token", wantHost: "https://ghe.legacy.example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GITHUB_CLI_PROFILE", tt.env)
			cfg, err := loadProfile(t, profilesYAML, tt.flag)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Active != tt.wantName || cfg.Default.Token != tt.wantToken || cfg.Default.Host != tt.wantHost {
				t.Errorf("Active=%q %+v", cfg.Active, cfg.Default)
			}
		})
	}
}

// 프로필 home에는 host가 없다 — default.host(GHE)를 물려받으면 다른 계정 호스트로 토큰이 나간다.
func TestLoad_ProfileDoesNotInheritDefaultHost(t *testing.T) {
	t.Setenv("GITHUB_CLI_PROFILE", "")
	cfg, err := loadProfile(t, profilesYAML, "home")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.Host != "" {
		t.Errorf("프로필이 default.host를 물려받음: %q", cfg.Default.Host)
	}
}

func TestLoad_TokenOverridesSelectedProfile(t *testing.T) {
	t.Setenv("GITHUB_CLI_PROFILE", "")
	t.Setenv("GITHUB_CLI_TOKEN", "env-token")
	cfg, err := loadProfile(t, profilesYAML, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.Token != "env-token" || cfg.Default.Host != "https://ghe.work.example.com" {
		t.Errorf("env가 프로필 토큰을 덮지 못함: %+v", cfg.Default)
	}
}

func TestLoad_UnknownProfile(t *testing.T) {
	t.Setenv("GITHUB_CLI_PROFILE", "")
	_, err := loadProfile(t, profilesYAML, "nope")
	var pe *ProfileError
	if !errors.As(err, &pe) || pe.Name != "nope" || len(pe.Available) != 2 {
		t.Fatalf("err = %v", err)
	}
	if _, err := loadProfile(t, legacyYAML, "nope"); !errors.As(err, &pe) {
		t.Errorf("profiles 없는 파일에서 err = %v, want *ProfileError", err)
	}
}

func TestProfiles(t *testing.T) {
	t.Setenv("GITHUB_CLI_PROFILE", "")
	flags := newTestFlags(t)
	flags.String("profile", "", "")
	_ = flags.Set("config", writeConfigFile(t, profilesYAML))
	names, byName, active, err := Profiles(flags)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 3 || names[0] != "default" || names[1] != "home" || active != "work" {
		t.Errorf("names=%v active=%q", names, active)
	}
	if byName["default"].Host != "https://ghe.legacy.example.com" {
		t.Errorf("byName = %+v", byName)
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
	t.Setenv("GITHUB_CLI_PROFILE", "b")
	cfg, err = Load(newTestFlags(t))
	if err != nil || cfg.Default.Token != "env-b" {
		t.Fatalf("profile b: %v %q", err, cfg.Default.Token)
	}
	t.Setenv("GITHUB_CLI_TOKEN", "override")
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
