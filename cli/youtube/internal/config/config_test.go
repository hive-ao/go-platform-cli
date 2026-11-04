// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func flagSet() *pflag.FlagSet {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("client-secret-file", "", "")
	fs.String("profile", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	return fs
}

func TestLoadPriorityAndPaths(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("YOUTUBE_CLI_HOME", dir)
	if err := SaveDefault(filepath.Join(dir, "config.yaml"), "/file/secret.json", "fromfile"); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(flagSet())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.ClientSecretFile != "/file/secret.json" || cfg.Default.Profile != "fromfile" || cfg.Default.Timeout != 30 {
		t.Fatalf("file values: %+v", cfg.Default)
	}

	t.Setenv("YOUTUBE_CLI_PROFILE", "fromenv")
	cfg, _ = Load(flagSet())
	if cfg.Default.Profile != "fromenv" {
		t.Fatalf("env should beat file: %q", cfg.Default.Profile)
	}

	fs := flagSet()
	_ = fs.Parse([]string{"--profile", "fromflag", "--agent"})
	cfg, _ = Load(fs)
	if cfg.Default.Profile != "fromflag" || !cfg.Agent.Enabled {
		t.Fatalf("flag should win: %+v %+v", cfg.Default, cfg.Agent)
	}
	tp, _ := cfg.TokenPath()
	if tp != filepath.Join(dir, "token-fromflag.json") {
		t.Fatalf("token path = %s", tp)
	}
}

func TestDefaultsAndValidation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("YOUTUBE_CLI_HOME", dir)
	cfg, err := Load(flagSet())
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := cfg.TokenPath(); p != filepath.Join(dir, "token.json") {
		t.Fatalf("default token path = %s", p)
	}
	if p, _ := cfg.ClientSecretPath(); p != filepath.Join(dir, "client_secret.json") {
		t.Fatalf("default secret path = %s", p)
	}
	cfg.Default.Profile = "../evil"
	if _, err := cfg.ResolveProfile(); err == nil {
		t.Fatal("path-like profile must be rejected")
	}
}

func TestSaveDefaultPreservesOtherKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("output:\n  format: json\ndefault:\n  timeout: 99\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SaveDefault(path, "/x.json", ""); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YOUTUBE_CLI_HOME", t.TempDir())
	fs := flagSet()
	_ = fs.Parse([]string{"--config", path})
	cfg, _ := Load(fs)
	if cfg.Output.Format != "json" || cfg.Default.Timeout != 99 || cfg.Default.ClientSecretFile != "/x.json" {
		t.Fatalf("merge lost keys: %+v %+v", cfg.Default, cfg.Output)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Fatalf("config perm = %v", st.Mode().Perm())
	}
}
