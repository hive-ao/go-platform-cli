package config

import (
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	t.Setenv("YOUTUBE_CLI_HOME", t.TempDir())
	t.Setenv("YOUTUBE_CLI_PROFILE", "")
	t.Setenv(ConfigDataEnv, "default:\n  client_secret_file: /env/secret.json\n  profile: fromenvdata\n")
	cfg, err := Load(flagSet())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Default.ClientSecretFile != "/env/secret.json" || cfg.Default.Profile != "fromenvdata" {
		t.Errorf("Default = %+v", cfg.Default)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv("YOUTUBE_CLI_HOME", t.TempDir())
	t.Setenv(ConfigDataEnv, "default: [secret-xyz\n  : :")
	_, err := Load(flagSet())
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
