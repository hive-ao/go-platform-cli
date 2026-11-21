package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	t.Setenv("GA4_CLI_PROPERTY", "")
	t.Setenv("GA4_CLI_PROFILE", "")
	t.Setenv(ConfigDataEnv, "default:\n  credentials_file: /env/key.json\n  default_property: \"777\"\n")
	cfg, err := Load(newFlags("--config", filepath.Join(t.TempDir(), "missing.yaml")))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Default.CredentialsFile != "/env/key.json" || cfg.Default.Property != "777" {
		t.Errorf("Default = %+v", cfg.Default)
	}
	t.Setenv("GA4_CLI_PROPERTY", "888")
	cfg, err = Load(newFlags())
	if err != nil || cfg.Default.Property != "888" {
		t.Fatalf("override: %v %+v", err, cfg.Default)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv(ConfigDataEnv, "default: [secret-xyz\n  : :")
	_, err := Load(newFlags())
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
