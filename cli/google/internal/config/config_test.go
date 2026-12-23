package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/pkg/google"
)

func flags() *pflag.FlagSet {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("client-secret-file", "", "")
	fs.String("profile", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	return fs
}

func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("GOOGLE_CLI_HOME", dir)
	for _, k := range []string{"GOOGLE_CLI_CLIENT_ID", "GOOGLE_CLI_CLIENT_SECRET", "GOOGLE_CLI_CLIENT_SECRET_FILE", "GOOGLE_CLI_REFRESH_TOKEN",
		"GOOGLE_CLI_PROFILE", "GOOGLE_CLI_OUTPUT", "GOOGLE_CLI_AGENT_MODE", "GOOGLE_CLI_CONFIG_DATA", "GOOGLE_CLI_TIMEOUT"} {
		t.Setenv(k, "")
	}
	return dir
}

func TestPriorityFlagsOverEnvOverFile(t *testing.T) {
	dir := isolate(t)
	os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("default:\n  client_id: file\n  profile: filep\n  timeout: 99\noutput:\n  format: yaml\n"), 0o600)
	cfg, err := Load(flags())
	if err != nil || cfg.Default.ClientID != "file" || cfg.Default.Timeout != 99 || cfg.Output.Format != "yaml" {
		t.Fatalf("file: %v %+v", err, cfg)
	}
	t.Setenv("GOOGLE_CLI_CLIENT_ID", "env")
	t.Setenv("GOOGLE_CLI_PROFILE", "envp")
	fs := flags()
	fs.Parse([]string{"--profile", "flagp", "--json"})
	cfg, _ = Load(fs)
	if cfg.Default.ClientID != "env" || cfg.Default.Profile != "flagp" || cfg.Output.Format != "json" {
		t.Fatalf("priority: %+v", cfg)
	}
}

func TestProfileValidationAndTokenPath(t *testing.T) {
	dir := isolate(t)
	cfg, _ := Load(flags())
	if p, _ := cfg.TokenPath(); p != filepath.Join(dir, "token.json") {
		t.Fatalf("default: %s", p)
	}
	cfg.Default.Profile = "work"
	if p, _ := cfg.TokenPath(); p != filepath.Join(dir, "token-work.json") {
		t.Fatalf("work: %s", p)
	}
	for _, bad := range []string{"../x", "a b", "a/b"} {
		cfg.Default.Profile = bad
		if _, err := cfg.ResolveProfile(); err == nil {
			t.Errorf("%q는 거부해야 한다(토큰 파일 경로 탈출)", bad)
		}
	}
}

func TestOAuthClientFromFileAndPrecedence(t *testing.T) {
	dir := isolate(t)
	cfg, _ := Load(flags())
	if cl, err := cfg.OAuthClient(); err != nil || cl.Source != SourceBuiltin {
		t.Fatalf("없으면 하이브 클라우드 로그인: %v %+v", err, cl)
	}
	os.WriteFile(filepath.Join(dir, "client_secret.json"), []byte(`{"installed":{"client_id":"fid","client_secret":"fsec"}}`), 0o600)
	cl, err := cfg.OAuthClient()
	if err != nil || cl.ID != "fid" || cl.Secret != "fsec" {
		t.Fatalf("file: %v %+v", err, cl)
	}
	cfg.Default.ClientID, cfg.Default.ClientSecret = "cid", "csec"
	if cl, _ := cfg.OAuthClient(); cl.ID != "cid" || cl.Source != "config" {
		t.Fatalf("client_id가 파일보다 앞서야 한다: %+v", cl)
	}
	os.WriteFile(filepath.Join(dir, "client_secret.json"), []byte(`not json`), 0o600)
	cfg.Default.ClientID = ""
	if _, err := cfg.OAuthClient(); err == nil {
		t.Fatal("깨진 클라이언트 파일은 오류")
	}
}

func TestScopeProfile(t *testing.T) {
	isolate(t)
	cfg, _ := Load(flags())
	p, err := cfg.ScopeProfile(nil)
	if err != nil || len(p) != 5 || p[google.SvcGmail] != google.LevelWrite {
		t.Fatalf("default: %v %v", err, p)
	}
	cfg.Default.Scopes = map[string]string{"gmail": "readonly"}
	if p, _ := cfg.ScopeProfile(nil); len(p) != 1 || p[google.SvcGmail] != google.LevelReadonly {
		t.Fatalf("config scopes: %v", p)
	}
	p, err = cfg.ScopeProfile([]string{"drive:file", "gmail"})
	if err != nil || len(p) != 2 || p[google.SvcDrive] != google.LevelFile || p[google.SvcGmail] != google.LevelReadonly {
		t.Fatalf("--services(수준 생략은 설정값을 따른다): %v %v", err, p)
	}
	if _, err := cfg.ScopeProfile([]string{"photos"}); err == nil {
		t.Fatal("알 수 없는 서비스")
	}
	cfg.Default.Scopes = map[string]string{"keep": "bogus"}
	if _, err := cfg.ScopeProfile(nil); err == nil {
		t.Fatal("알 수 없는 수준")
	}
}
