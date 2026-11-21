package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	t.Setenv(ConfigDataEnv, "profiles:\n  work:\n    api_token: tok-env\n    account_id: acct-env\ndefault:\n  profile: work\n")
	cfg, err := Load(flagsFor(filepath.Join(t.TempDir(), "missing.yaml"), ""))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	p, err := cfg.ActiveProfile(noEnv)
	if err != nil || p.APIToken != "tok-env" || p.AccountID != "acct-env" {
		t.Fatalf("profile = %+v, %v", p, err)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv(ConfigDataEnv, "profiles: [secret-xyz\n  : :")
	_, err := Load(flagsFor("", ""))
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
