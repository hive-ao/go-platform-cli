// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, n := range []string{"WEATHER_CLI_CONFIG_DATA", "WEATHER_CLI_APIKEY", "WEATHER_CLI_LOCATION_LATITUDE", "WEATHER_CLI_LOCATION_LONGITUDE",
		"WEATHER_CLI_LOCATION_NAME", "WEATHER_CLI_LANGUAGE", "WEATHER_CLI_TIMEOUT", "WEATHER_CLI_AGENT_MODE", "WEATHER_CLI_OUTPUT", "WEATHER_CLI_BASE_URL"} {
		t.Setenv(n, "")
	}
}

func TestDefaultsWithoutFile(t *testing.T) {
	clearEnv(t)
	t.Setenv("HOME", t.TempDir())
	cfg, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "" || cfg.KeySource != SourceNone || cfg.Timeout != 30 || cfg.Language != "ko" || cfg.Output.Format != "human" || cfg.Location.Set() {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestFileThenEnvPrecedence(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "c.yaml")
	yml := "apikey: file-key\nlanguage: en\ntemperature_unit: fahrenheit\nlocation:\n  name: home\n  latitude: 37.5\n  longitude: 127.5\n"
	if err := os.WriteFile(path, []byte(yml), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "file-key" || cfg.KeySource != SourceFile || cfg.Language != "en" || cfg.TemperatureUnit != "fahrenheit" || !cfg.Location.Set() || *cfg.Location.Latitude != 37.5 {
		t.Errorf("cfg = %+v", cfg)
	}
	t.Setenv("WEATHER_CLI_APIKEY", "env-key")
	t.Setenv("WEATHER_CLI_LOCATION_LATITUDE", "10.5")
	t.Setenv("WEATHER_CLI_LANGUAGE", "ja")
	cfg, err = loadPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "env-key" || cfg.KeySource != SourceEnv || *cfg.Location.Latitude != 10.5 || cfg.Language != "ja" {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestConfigDataEnvReplacesFile(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(path, []byte("apikey: file-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WEATHER_CLI_CONFIG_DATA", "apikey: data-key\n")
	cfg, err := loadPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "data-key" || cfg.KeySource != SourceConfigData {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestBrokenConfigDataDoesNotEchoContent(t *testing.T) {
	clearEnv(t)
	t.Setenv("WEATHER_CLI_CONFIG_DATA", "apikey: [secret-value\n")
	_, err := loadPath(filepath.Join(t.TempDir(), "none.yaml"))
	if err == nil || strings.Contains(err.Error(), "secret-value") {
		t.Errorf("err = %v", err)
	}
}

// loadPath는 --config 플래그로 path를 준 것처럼 Load한다.
func loadPath(path string) (*Config, error) {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.String("config", path, "")
	return Load(fs)
}
