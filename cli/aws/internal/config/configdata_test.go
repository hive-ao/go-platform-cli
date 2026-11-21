package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	t.Setenv(ConfigDataEnv, "default:\n  profile: b\nprofiles:\n  b:\n    access_key_id: AKIAENV\n    secret_access_key: secret-env\n    region: us-east-1\n")
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	p := cfg.Profiles["b"]
	if cfg.Default.Profile != "b" || p == nil || p.AccessKeyID != "AKIAENV" || p.Region != "us-east-1" {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv(ConfigDataEnv, "profiles: [secret-xyz\n  : :")
	_, err := Load("")
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
