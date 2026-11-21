package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_ConfigDataEnv(t *testing.T) {
	t.Setenv("SLACK_CLI_PROFILE", "")
	t.Setenv("SLACK_CLI_BOT_TOKEN", "")
	t.Setenv(ConfigDataEnv, "default:\n  bot_token: xoxb-env\n")
	flags := newTestFlags()
	_ = flags.Set("config", filepath.Join(t.TempDir(), "missing.yaml"))
	cfg, err := Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Default.BotToken != "xoxb-env" {
		t.Errorf("BotToken = %q", cfg.Default.BotToken)
	}
	t.Setenv("SLACK_CLI_BOT_TOKEN", "xoxb-override")
	flags = newTestFlags()
	cfg, err = Load(flags)
	if err != nil || cfg.Default.BotToken != "xoxb-override" {
		t.Fatalf("override: %v %+v", err, cfg.Default)
	}
}

func TestLoad_ConfigDataEnvParseErrorHidesValue(t *testing.T) {
	t.Setenv(ConfigDataEnv, "default: [secret-xyz\n  : :")
	_, err := Load(newTestFlags())
	if err == nil || !strings.Contains(err.Error(), ConfigDataEnv) || strings.Contains(err.Error(), "secret-xyz") {
		t.Errorf("err = %v", err)
	}
}
