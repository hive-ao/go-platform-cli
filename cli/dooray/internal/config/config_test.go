// @author Seok Kyun. Choi.
// @since 2026-10-14
package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func newTestFlags() *pflag.FlagSet {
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

func loadWith(t *testing.T, content string, set map[string]string) (*Config, error) {
	t.Helper()
	for _, k := range []string{"DOORAY_CLI_PROFILE", "DOORAY_CLI_HOST", "DOORAY_CLI_TOKEN"} {
		t.Setenv(k, "")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	flags := newTestFlags()
	_ = flags.Set("config", path)
	for k, v := range set {
		_ = flags.Set(k, v)
	}
	return Load(flags)
}

const legacyYAML = `dooray:
  host: https://api.dooray.com
  token: legacy-token
  web: https://x.dooray.com
  adminHost: https://admin.example.com
  adminToken: legacy-admin
  fileHost: https://file.example.com
`

const profilesYAML = legacyYAML + `  profile: work
profiles:
  work:
    host: https://api.work.example.com
    token: work-token
  home:
    host: https://api.home.example.com
    token: home-token
    web: https://home.dooray.com
`

func TestLoad_LegacyFileIsProfileDefault(t *testing.T) {
	cfg, err := loadWith(t, legacyYAML, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := cfg.Dooray
	if cfg.Active != DefaultProfile || d.Host != "https://api.dooray.com" || d.Token != "legacy-token" ||
		d.Web != "https://x.dooray.com" || d.AdminHost != "https://admin.example.com" ||
		d.AdminToken != "legacy-admin" || d.FileHost != "https://file.example.com" {
		t.Errorf("legacy 파일 해석이 달라짐: Active=%q %+v", cfg.Active, d)
	}
}

func TestLoad_ProfileSelectionOrder(t *testing.T) {
	tests := []struct {
		name, env, flag, wantName, wantHost string
	}{
		{name: "dooray.profile", wantName: "work", wantHost: "https://api.work.example.com"},
		{name: "환경변수가 dooray.profile을 덮음", env: "home", wantName: "home", wantHost: "https://api.home.example.com"},
		{name: "플래그가 환경변수를 덮음", env: "home", flag: "work", wantName: "work", wantHost: "https://api.work.example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := map[string]string{}
			if tt.flag != "" {
				set["profile"] = tt.flag
			}
			// loadWith clears env; set after by wrapping.
			t.Setenv("DOORAY_CLI_PROFILE", tt.env)
			cfg, err := loadWithEnvKept(t, profilesYAML, set)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Active != tt.wantName || cfg.Dooray.Host != tt.wantHost {
				t.Errorf("Active=%q Host=%q", cfg.Active, cfg.Dooray.Host)
			}
		})
	}
}

func loadWithEnvKept(t *testing.T, content string, set map[string]string) (*Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	flags := newTestFlags()
	_ = flags.Set("config", path)
	for k, v := range set {
		_ = flags.Set(k, v)
	}
	return Load(flags)
}

func TestLoad_ProfileDoesNotInheritDefaultFields(t *testing.T) {
	cfg, err := loadWith(t, profilesYAML, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := cfg.Dooray
	if d.Web != "" || d.AdminToken != "" || d.AdminHost != "" || d.FileHost != "" {
		t.Errorf("프로필이 dooray.* 값을 물려받음: %+v", d)
	}
}

func TestLoad_HostTokenOverrideSelectedProfile(t *testing.T) {
	t.Setenv("DOORAY_CLI_HOST", "https://env.example.com")
	t.Setenv("DOORAY_CLI_TOKEN", "env-token")
	cfg, err := loadWithEnvKept(t, profilesYAML, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dooray.Host != "https://env.example.com" || cfg.Dooray.Token != "env-token" {
		t.Errorf("env가 프로필 값을 덮지 못함: %+v", cfg.Dooray)
	}
	cfg, err = loadWithEnvKept(t, profilesYAML, map[string]string{"host": "https://flag.example.com", "token": "flag-token"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dooray.Host != "https://flag.example.com" || cfg.Dooray.Token != "flag-token" {
		t.Errorf("플래그가 env를 덮지 못함: %+v", cfg.Dooray)
	}
}

func TestLoad_UnknownProfile(t *testing.T) {
	_, err := loadWith(t, profilesYAML, map[string]string{"profile": "nope"})
	var pe *ProfileError
	if !errors.As(err, &pe) || pe.Name != "nope" || len(pe.Available) != 2 {
		t.Fatalf("err = %v", err)
	}
	if _, err := loadWith(t, "", map[string]string{"profile": "nope"}); !errors.As(err, &pe) {
		t.Errorf("빈 파일에서 err = %v, want *ProfileError", err)
	}
}

func TestProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	_ = os.WriteFile(path, []byte(profilesYAML), 0o600)
	flags := newTestFlags()
	_ = flags.Set("config", path)
	names, byName, active, err := Profiles(flags)
	if err != nil {
		t.Fatal(err)
	}
	// dooray.* 가 있으면 profiles에 default가 없어도 default 프로필로 나온다.
	if len(names) != 3 || names[0] != "default" || names[1] != "home" || active != "work" {
		t.Errorf("names=%v active=%q", names, active)
	}
	if byName["default"].Host != "https://api.dooray.com" {
		t.Errorf("byName = %+v", byName)
	}
}
