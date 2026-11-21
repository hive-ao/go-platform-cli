package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	cfg0 := flagSet(t, "--config", filepath.Join(t.TempDir(), "missing.yaml"))
	t.Setenv(ConfigDataEnv, "default:\n  host: https://env.example.com\n  token: ENV\n")
	cfg, err := LoadRequired(cfg0)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Default.Host != "https://env.example.com" || cfg.Default.Token != "ENV" {
		t.Errorf("Default = %+v", cfg.Default)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv(ConfigDataEnv, "default: [secret-xyz\n  : :")
	_, err := Load(flagSet(t))
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
