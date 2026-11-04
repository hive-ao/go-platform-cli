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
	infos, active, err := Profiles(flags)
	if err != nil {
		t.Fatal(err)
	}
	// dooray.* 가 있으면 profiles에 default가 없어도 default 프로필로 나온다.
	if len(infos) != 3 || infos[0].Name != "default" || infos[1].Name != "home" || active != "work" {
		t.Errorf("infos=%v active=%q", infos, active)
	}
	if infos[0].Host != "https://api.dooray.com" || !infos[0].Admin {
		t.Errorf("infos[0] = %+v", infos[0])
	}
}

const tenantYAML = `default:
  profile: bot
profiles:
  work:
    host: https://api.dooray.com
    token: "tenantA:tokenW"
  bot:
    host: https://api.dooray.com
    token: "tenantA:tokenB"
  other:
    host: https://api.dooray.com
    token: "tenantB:tokenO"
  old:
    host: https://api.dooray.com
    token: "tenantC:tokenC"
    adminToken: own-admin
    adminHost: https://own-admin.example.com
admins:
  tenantA:
    adminToken: admin-A
    adminHost: https://admin.a.example.com
`

func TestLoad_TenantAdminSharedBySameTenantProfiles(t *testing.T) {
	for _, p := range []string{"work", "bot"} {
		cfg, err := loadWith(t, tenantYAML, map[string]string{"profile": p})
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Dooray.AdminToken != "admin-A" || cfg.Dooray.AdminHost != "https://admin.a.example.com" {
			t.Errorf("%s: Admin 해석 실패 (token 있음=%v host=%q)", p, cfg.Dooray.AdminToken != "", cfg.Dooray.AdminHost)
		}
	}
	cfg, err := loadWith(t, tenantYAML, map[string]string{"profile": "other"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dooray.AdminToken != "" {
		t.Error("다른 회사 계정이 Admin을 물려받음")
	}
}

func TestLoad_AccountAdminTokenStillWorksAndTenantWins(t *testing.T) {
	cfg, err := loadWith(t, tenantYAML, map[string]string{"profile": "old"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dooray.AdminToken != "own-admin" || cfg.Dooray.AdminHost != "https://own-admin.example.com" {
		t.Error("v0.4.x 계정별 adminToken이 해석되지 않음")
	}
	// admins.<테넌트>가 계정의 옛 adminToken보다 우선한다.
	y := tenantYAML + "  tenantC:\n    adminToken: admin-C\n"
	cfg, err = loadWith(t, y, map[string]string{"profile": "old"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dooray.AdminToken != "admin-C" {
		t.Error("admins가 계정별 adminToken보다 우선하지 않음")
	}
}

func TestLoad_TenantFollowsOverriddenToken(t *testing.T) {
	cfg, err := loadWith(t, tenantYAML, map[string]string{"profile": "work", "token": "tenantB:zzz"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dooray.AdminToken != "" {
		t.Error("--token으로 다른 회사 토큰을 쓰는데 이전 회사 Admin이 남음")
	}
}

func TestLoad_AdminKeysCaseInsensitiveTenant(t *testing.T) {
	cfg, err := loadWith(t, "profiles:\n  a:\n    host: h\n    token: \"AbC:t\"\nadmins:\n  AbC:\n    adminToken: adm\n", map[string]string{"profile": "a"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dooray.AdminToken != "adm" {
		t.Error("대소문자가 섞인 테넌트 키를 못 찾음")
	}
}

func TestLoad_DefaultProfileKeyPrecedence(t *testing.T) {
	y := "default:\n  profile: home\n" + profilesYAML
	cfg, err := loadWith(t, y, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != "home" {
		t.Errorf("default.profile이 dooray.profile보다 우선하지 않음: %q", cfg.Active)
	}
	// 옛 키만 있으면 그대로 읽힌다.
	if cfg, err = loadWith(t, profilesYAML, nil); err != nil || cfg.Active != "work" {
		t.Errorf("dooray.profile 호환 실패: %v %v", cfg, err)
	}
}

func TestProfiles_TenantAndAdmin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	_ = os.WriteFile(path, []byte(tenantYAML), 0o600)
	flags := newTestFlags()
	_ = flags.Set("config", path)
	infos, active, err := Profiles(flags)
	if err != nil || active != "bot" {
		t.Fatalf("active=%q err=%v", active, err)
	}
	got := map[string]ProfileInfo{}
	for _, i := range infos {
		got[i.Name] = i
	}
	if g := got["work"]; g.Tenant != "tenantA" || !g.Admin {
		t.Errorf("work = %+v", g)
	}
	if g := got["other"]; g.Tenant != "tenantB" || g.Admin {
		t.Errorf("other = %+v", g)
	}
	if g := got["old"]; !g.Admin || g.Tenant != "tenantC" {
		t.Errorf("old = %+v", g)
	}
	if !got["bot"].Default {
		t.Error("bot이 기본으로 표시되지 않음")
	}
}
