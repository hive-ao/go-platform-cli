package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	t.Setenv("KAFKA_CLI_PROFILE", "")
	t.Setenv(ConfigDataEnv, "default:\n  bootstrap_servers:\n    - \"env:9092\"\n  client_id: env-client\n")
	flags := newTestFlags()
	_ = flags.Set("config", filepath.Join(t.TempDir(), "missing.yaml"))
	cfg, err := Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.Default.BootstrapServers) != 1 || cfg.Default.BootstrapServers[0] != "env:9092" || cfg.Default.ClientID != "env-client" {
		t.Errorf("Default = %+v", cfg.Default)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv(ConfigDataEnv, "default: [secret-xyz\n  : :")
	_, err := Load(newTestFlags())
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
