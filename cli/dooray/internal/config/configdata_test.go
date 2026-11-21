package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	for _, k := range []string{"DOORAY_CLI_PROFILE", "DOORAY_CLI_HOST", "DOORAY_CLI_TOKEN"} {
		t.Setenv(k, "")
	}
	t.Setenv(ConfigDataEnv, "dooray:\n  host: https://api.env.example.com\n  token: env-token\n")
	flags := newTestFlags()
	_ = flags.Set("config", filepath.Join(t.TempDir(), "missing.yaml"))
	cfg, err := Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Dooray.Host != "https://api.env.example.com" || cfg.Dooray.Token != "env-token" {
		t.Errorf("Dooray = %+v", cfg.Dooray)
	}
	t.Setenv("DOORAY_CLI_TOKEN", "override")
	flags = newTestFlags()
	cfg, err = Load(flags)
	if err != nil || cfg.Dooray.Token != "override" {
		t.Fatalf("override: %v %+v", err, cfg.Dooray)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv(ConfigDataEnv, "dooray: [secret-xyz\n  : :")
	_, err := Load(newTestFlags())
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
