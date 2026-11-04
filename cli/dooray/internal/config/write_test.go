// @author Seok Kyun. Choi.
// @since 2026-11-04
package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTmp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if content != "" {
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func loadFile(t *testing.T, path string, profile string) *Config {
	t.Helper()
	for _, k := range []string{"DOORAY_CLI_PROFILE", "DOORAY_CLI_HOST", "DOORAY_CLI_TOKEN"} {
		t.Setenv(k, "")
	}
	flags := newTestFlags()
	_ = flags.Set("config", path)
	if profile != "" {
		_ = flags.Set("profile", profile)
	}
	cfg, err := Load(flags)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestSaveProfile_NewFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "config.yaml")
	res, err := SaveProfile(p, SaveInput{Profile: "work", Token: "tA:w", AdminToken: "adm"})
	if err != nil {
		t.Fatal(err)
	}
	if res.AdminTenant != "tA" {
		t.Errorf("res = %+v", res)
	}
	st, _ := os.Stat(p)
	if st.Mode().Perm() != 0o600 {
		t.Errorf("권한 = %v", st.Mode().Perm())
	}
	cfg := loadFile(t, p, "")
	if cfg.Active != "work" || cfg.Dooray.Host != DefaultAPIHost || cfg.Dooray.AdminToken != "adm" {
		t.Errorf("저장 결과 해석 실패: %q %+v", cfg.Active, cfg.Dooray.Host)
	}
}

func TestSaveProfile_PreservesOthers(t *testing.T) {
	p := writeTmp(t, `# 내 설정
default:
  profile: work
profiles:
  work:
    host: https://api.dooray.com
    token: "tA:w"   # 업무
  other:
    host: https://o.example.com
    token: "tB:o"
admins:
  tB:
    adminToken: admin-B
output:
  format: json
cache:
  ttl_minutes: 5
`)
	if _, err := SaveProfile(p, SaveInput{Profile: "bot", Token: "tA:b", AdminToken: "admin-A"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	for _, want := range []string{"# 내 설정", "# 업무", "format: json", "ttl_minutes: 5", "admin-B", "profile: work"} {
		if !strings.Contains(s, want) {
			t.Errorf("%q 가 사라짐:\n%s", want, s)
		}
	}
	cfg := loadFile(t, p, "bot")
	if cfg.Dooray.AdminToken != "admin-A" {
		t.Error("bot Admin 미해석")
	}
	if cfg = loadFile(t, p, "work"); cfg.Dooray.AdminToken != "admin-A" {
		t.Error("같은 회사 work가 Admin을 함께 쓰지 못함")
	}
	if cfg = loadFile(t, p, "other"); cfg.Dooray.AdminToken != "admin-B" {
		t.Error("다른 회사 Admin이 바뀜")
	}
}

func TestSaveProfile_EmptyAdminKeepsAdminsAndTokenKept(t *testing.T) {
	p := writeTmp(t, "profiles:\n  w:\n    host: h\n    token: \"tA:w\"\nadmins:\n  tA:\n    adminToken: keep\n")
	// 토큰·Admin 모두 비어도 기존 token을 둔다(host만 갱신).
	if _, err := SaveProfile(p, SaveInput{Profile: "w", Host: "https://new.example.com"}); err != nil {
		t.Fatal(err)
	}
	cfg := loadFile(t, p, "w")
	if cfg.Dooray.Host != "https://new.example.com" || cfg.Dooray.Token != "tA:w" || cfg.Dooray.AdminToken != "keep" {
		t.Errorf("기존 값이 지워짐: host=%q tokenOK=%v adminKept=%v", cfg.Dooray.Host, cfg.Dooray.Token == "tA:w", cfg.Dooray.AdminToken == "keep")
	}
}

func TestSaveProfile_AdminFormats(t *testing.T) {
	// Admin 토큰에 접두사가 없으면 API 토큰의 회사로 저장한다.
	p := writeTmp(t, "")
	if _, err := SaveProfile(p, SaveInput{Profile: "a", Token: "tA:x", AdminToken: "plain"}); err != nil {
		t.Fatal(err)
	}
	if loadFile(t, p, "a").Dooray.AdminToken != "plain" {
		t.Error("접두사 없는 Admin 토큰 저장 실패")
	}
	// API 토큰에 회사가 없고 Admin이 접두사를 가지면 Admin의 회사를 쓴다.
	p = writeTmp(t, "")
	res, err := SaveProfile(p, SaveInput{Profile: "a", Token: "noprefix", AdminToken: "tZ:adm"})
	if err != nil || res.AdminTenant != "tZ" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	// 둘 다 회사가 없으면 오류.
	p = writeTmp(t, "")
	if _, err := SaveProfile(p, SaveInput{Profile: "a", Token: "noprefix", AdminToken: "plain"}); err == nil {
		t.Error("회사를 알 수 없는데 오류가 없음")
	}
	if _, err := os.Stat(p); err == nil {
		t.Error("오류인데 파일이 만들어짐")
	}
}

func TestSaveProfile_TenantMismatch(t *testing.T) {
	p := writeTmp(t, "")
	_, err := SaveProfile(p, SaveInput{Profile: "a", Token: "tA:SECRET-API", AdminToken: "tB:SECRET-ADMIN"})
	if err == nil {
		t.Fatal("불일치인데 오류가 없음")
	}
	if strings.Contains(err.Error(), "SECRET") {
		t.Errorf("오류에 토큰 값이 있음: %v", err)
	}
	if _, serr := os.Stat(p); serr == nil {
		t.Error("오류인데 파일이 만들어짐")
	}
}

func TestSaveProfile_TokenRequired(t *testing.T) {
	p := writeTmp(t, "")
	if _, err := SaveProfile(p, SaveInput{Profile: "a"}); !errors.Is(err, ErrTokenRequired) {
		t.Errorf("err = %v", err)
	}
}

func TestSaveProfile_MigratesLegacyFile(t *testing.T) {
	orig := `dooray:
  host: https://api.dooray.com
  token: "tA:legacy"
  web: https://x.dooray.com
  adminToken: legacy-admin
  adminHost: https://admin.example.com
  registry: /tmp/reg.json
output:
  format: json
`
	p := writeTmp(t, orig)
	res, err := SaveProfile(p, SaveInput{Profile: "bot", Token: "tA:bot"})
	if err != nil {
		t.Fatal(err)
	}
	if res.MigratedTo == "" {
		t.Fatal("이관 백업 경로가 없음")
	}
	if b, _ := os.ReadFile(res.MigratedTo); string(b) != orig {
		t.Error("백업이 원본과 다름")
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	if strings.Contains(s, "legacy-admin\n  adminHost") || !strings.Contains(s, "registry: /tmp/reg.json") || !strings.Contains(s, "format: json") {
		t.Errorf("이관 결과:\n%s", s)
	}
	// 이전에 선택되던 default 계정이 계속 기본이고, Admin은 회사 Admin이 된다.
	cfg := loadFile(t, p, "")
	if cfg.Active != "default" || cfg.Dooray.Token != "tA:legacy" || cfg.Dooray.Web != "https://x.dooray.com" ||
		cfg.Dooray.AdminToken != "legacy-admin" || cfg.Dooray.AdminHost != "https://admin.example.com" {
		t.Errorf("이관 뒤 default 해석 실패: %q", cfg.Active)
	}
	if cfg = loadFile(t, p, "bot"); cfg.Dooray.AdminToken != "legacy-admin" {
		t.Error("새 계정이 같은 회사 Admin을 못 씀")
	}
	if cfg.Dooray.Registry != "/tmp/reg.json" {
		t.Error("dooray.registry가 사라짐")
	}
}

func TestSaveProfile_NewAdminRemovesOldAccountAdmin(t *testing.T) {
	p := writeTmp(t, "profiles:\n  w:\n    host: h\n    token: \"tA:w\"\n    adminToken: old\n    adminHost: https://old\n")
	if _, err := SaveProfile(p, SaveInput{Profile: "w", AdminToken: "new"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if strings.Contains(string(b), "old") {
		t.Errorf("계정에 옛 Admin이 남음:\n%s", b)
	}
	if loadFile(t, p, "w").Dooray.AdminToken != "new" {
		t.Error("새 Admin 미해석")
	}
}
