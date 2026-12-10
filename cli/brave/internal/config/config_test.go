// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func flags(path string) *pflag.FlagSet {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.String("config", path, "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	return fs
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, n := range []string{ConfigDataEnv, TokenEnv, "BRAVE_CLI_COUNTRY", "BRAVE_CLI_TIMEOUT", "BRAVE_CLI_AGENT_MODE", "BRAVE_CLI_OUTPUT"} {
		t.Setenv(n, "")
	}
}

func TestSaveTokenAndLoad(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	if err := SaveToken(path, "abc"); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("stat = %v, %v", st, err)
	}
	cfg, err := Load(flags(path))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "abc" || cfg.TokenSource != SourceFile || cfg.Timeout != 30 {
		t.Errorf("cfg = %+v", cfg)
	}
	if err := SaveToken(path, ""); err != nil {
		t.Fatal(err)
	}
	cfg, _ = Load(flags(path))
	if cfg.Token != "" || cfg.TokenSource != SourceNone {
		t.Errorf("after clear: %+v", cfg)
	}
}

func TestEnvOverridesFile(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "c.yaml")
	_ = SaveToken(path, "file-token")
	t.Setenv(TokenEnv, "env-token")
	t.Setenv("BRAVE_CLI_COUNTRY", "KR")
	t.Setenv("BRAVE_CLI_TIMEOUT", "5")
	cfg, err := Load(flags(path))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "env-token" || cfg.TokenSource != SourceEnv || cfg.Country != "KR" || cfg.Timeout != 5 {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestConfigData(t *testing.T) {
	clearEnv(t)
	t.Setenv(ConfigDataEnv, "token: data-token\ncountry: US\n")
	path := filepath.Join(t.TempDir(), "never.yaml")
	cfg, err := Load(flags(path))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "data-token" || cfg.TokenSource != SourceConfigData || cfg.Country != "US" {
		t.Errorf("cfg = %+v", cfg)
	}
	if err := SaveToken(path, "x"); !errors.Is(err, configsrc.ErrReadOnly) {
		t.Errorf("SaveToken err = %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("file must not be written")
	}
}

func TestBadConfigDataDoesNotLeak(t *testing.T) {
	clearEnv(t)
	t.Setenv(ConfigDataEnv, "token: [secret-value")
	_, err := Load(flags(filepath.Join(t.TempDir(), "c.yaml")))
	if err == nil || contains(err.Error(), "secret-value") {
		t.Fatalf("err = %v", err)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
