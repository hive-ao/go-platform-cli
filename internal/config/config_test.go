// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/spf13/pflag"
)

func newTestFlags() *pflag.FlagSet {
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("profile", "", "")
	fs.StringSlice("bootstrap-servers", nil, "")
	fs.String("client-id", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	return fs
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	for _, k := range []string{"KAFKA_CLI_PROFILE", "KAFKA_CLI_BOOTSTRAP_SERVERS", "KAFKA_CLI_CLIENT_ID", "KAFKA_CLI_OUTPUT", "KAFKA_CLI_AGENT_MODE"} {
		t.Setenv(k, "")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func loadWith(t *testing.T, content string, set map[string]string) (*Config, error) {
	t.Helper()
	flags := newTestFlags()
	_ = flags.Set("config", writeConfig(t, content))
	for k, v := range set {
		_ = flags.Set(k, v)
	}
	return Load(flags)
}

const legacyYAML = `default:
  bootstrap_servers:
    - "legacy:9092"
  client_id: legacy-client
  timeout: 15
`

const profilesYAML = `default:
  profile: dev
  bootstrap_servers:
    - "legacy:9092"
  client_id: legacy-client
  timeout: 15
profiles:
  dev:
    bootstrap_servers:
      - "dev-1:9092"
      - "dev-2:9092"
    client_id: dev-client
  prod:
    bootstrap_servers: "prod-1:9092,prod-2:9092"
`

func TestLoad_LegacyFileIsDefaultProfile(t *testing.T) {
	cfg, err := loadWith(t, legacyYAML, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != DefaultProfile {
		t.Errorf("Active = %q, want %q", cfg.Active, DefaultProfile)
	}
	if !reflect.DeepEqual(cfg.Default.BootstrapServers, []string{"legacy:9092"}) || cfg.Default.ClientID != "legacy-client" || cfg.Default.Timeout != 15 {
		t.Errorf("Default = %+v", cfg.Default)
	}
}

func TestLoad_SelectionOrder(t *testing.T) {
	t.Run("default.profile", func(t *testing.T) {
		cfg, err := loadWith(t, profilesYAML, nil)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Active != "dev" || !reflect.DeepEqual(cfg.Default.BootstrapServers, []string{"dev-1:9092", "dev-2:9092"}) || cfg.Default.ClientID != "dev-client" {
			t.Errorf("Active=%q Default=%+v", cfg.Active, cfg.Default)
		}
		if cfg.Default.Timeout != 15 {
			t.Errorf("Timeout = %d, want 15 (global)", cfg.Default.Timeout)
		}
	})
	t.Run("env beats default.profile", func(t *testing.T) {
		flags := newTestFlags()
		_ = flags.Set("config", writeConfig(t, profilesYAML))
		t.Setenv("KAFKA_CLI_PROFILE", "prod")
		cfg, err := Load(flags)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Active != "prod" {
			t.Errorf("Active = %q, want prod", cfg.Active)
		}
	})
	t.Run("flag beats env", func(t *testing.T) {
		flags := newTestFlags()
		_ = flags.Set("config", writeConfig(t, profilesYAML))
		t.Setenv("KAFKA_CLI_PROFILE", "prod")
		_ = flags.Set("profile", "dev")
		cfg, err := Load(flags)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Active != "dev" {
			t.Errorf("Active = %q, want dev", cfg.Active)
		}
	})
	t.Run("explicit default uses default.*", func(t *testing.T) {
		cfg, err := loadWith(t, profilesYAML, map[string]string{"profile": "default"})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(cfg.Default.BootstrapServers, []string{"legacy:9092"}) {
			t.Errorf("BootstrapServers = %v", cfg.Default.BootstrapServers)
		}
	})
}

func TestLoad_ProfileDoesNotInheritDefault(t *testing.T) {
	cfg, err := loadWith(t, profilesYAML, map[string]string{"profile": "prod"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.Default.BootstrapServers, []string{"prod-1:9092", "prod-2:9092"}) {
		t.Errorf("BootstrapServers = %v", cfg.Default.BootstrapServers)
	}
	if cfg.Default.ClientID != "" {
		t.Errorf("ClientID = %q, want empty (not inherited from default.client_id)", cfg.Default.ClientID)
	}
}

func TestLoad_OverridesApplyToSelectedProfile(t *testing.T) {
	flags := newTestFlags()
	_ = flags.Set("config", writeConfig(t, profilesYAML))
	t.Setenv("KAFKA_CLI_BOOTSTRAP_SERVERS", "env-1:9092, env-2:9092")
	t.Setenv("KAFKA_CLI_CLIENT_ID", "env-client")
	cfg, err := Load(flags)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.Default.BootstrapServers, []string{"env-1:9092", "env-2:9092"}) || cfg.Default.ClientID != "env-client" {
		t.Errorf("env override: Default = %+v", cfg.Default)
	}

	_ = flags.Set("bootstrap-servers", "flag:9092")
	_ = flags.Set("client-id", "flag-client")
	cfg, err = Load(flags)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.Default.BootstrapServers, []string{"flag:9092"}) || cfg.Default.ClientID != "flag-client" {
		t.Errorf("flag override: Default = %+v", cfg.Default)
	}
}

func TestLoad_UnknownProfile(t *testing.T) {
	_, err := loadWith(t, profilesYAML, map[string]string{"profile": "staging"})
	var pe *ProfileError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want *ProfileError", err)
	}
	if pe.Name != "staging" || !reflect.DeepEqual(pe.Available, []string{"default", "dev", "prod"}) {
		t.Errorf("ProfileError = %+v", pe)
	}

	if _, err := loadWith(t, legacyYAML, map[string]string{"profile": "dev"}); !errors.As(err, &pe) {
		t.Errorf("legacy file + --profile dev: err = %v, want *ProfileError", err)
	}
}

func TestLoadSettings_IgnoresUnknownProfile(t *testing.T) {
	flags := newTestFlags()
	_ = flags.Set("config", writeConfig(t, profilesYAML+"agent:\n  enabled: true\n"))
	_ = flags.Set("profile", "staging")
	cfg, err := LoadSettings(flags)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Agent.Enabled {
		t.Error("Agent.Enabled = false, want true")
	}
}

func TestProfiles(t *testing.T) {
	flags := newTestFlags()
	_ = flags.Set("config", writeConfig(t, profilesYAML))
	names, byName, active, err := Profiles(flags)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(names, []string{"default", "dev", "prod"}) || active != "dev" {
		t.Errorf("names=%v active=%q", names, active)
	}
	if !reflect.DeepEqual(byName["default"].BootstrapServers, []string{"legacy:9092"}) {
		t.Errorf("default = %+v", byName["default"])
	}

	flags = newTestFlags()
	_ = flags.Set("config", writeConfig(t, legacyYAML))
	names, _, active, err = Profiles(flags)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(names, []string{"default"}) || active != "default" {
		t.Errorf("legacy: names=%v active=%q", names, active)
	}
}
