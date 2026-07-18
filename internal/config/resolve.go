// @author Seok Kyun. Choi.
// @since 2026-07-19
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// DefaultPath returns the default config file path, ~/.grafana-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".grafana-cli", "config.yaml"), nil
}

// Load resolves the configuration by merging, in priority order,
// CLI flags, GRAFANA_CLI_* environment variables, and the YAML config file.
func Load(flags *pflag.FlagSet) (*Config, error) {
	path, err := ResolvePath(flags)
	if err != nil {
		return nil, err
	}

	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	if _, err := os.Stat(path); err == nil {
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
		}
	}

	bindEnv(v)
	bindFlags(v, flags)

	cfg := defaultConfig()
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("설정을 해석할 수 없습니다: %w", err)
	}

	applyOutputFlags(cfg, flags)
	applyAgentFlag(cfg, flags)

	return cfg, nil
}

// ResolvePath returns the config file path to use: the --config flag value
// when set, otherwise DefaultPath(). Load uses this, and cli/config's
// `config init` reuses it so both resolve the same file.
func ResolvePath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if path, _ := flags.GetString("config"); path != "" {
			return path, nil
		}
	}
	return DefaultPath()
}

// bindEnv wires the GRAFANA_CLI_* environment variables documented in
// docs/design.md to their config.yaml key.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"default.host":  "GRAFANA_CLI_HOST",
		"default.token": "GRAFANA_CLI_TOKEN",
		"output.format": "GRAFANA_CLI_OUTPUT",
		"agent.enabled": "GRAFANA_CLI_AGENT_MODE",
	}
	for key, env := range envMap {
		_ = v.BindEnv(key, env)
	}
}

func bindFlags(v *viper.Viper, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	_ = v.BindPFlag("default.host", flags.Lookup("host"))
	_ = v.BindPFlag("default.token", flags.Lookup("token"))
}

// applyOutputFlags applies --json/--yaml, which have no 1:1 config key and
// so cannot be bound through viper.BindPFlag.
func applyOutputFlags(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if json, _ := flags.GetBool("json"); json {
		cfg.Output.Format = "json"
	}
	if yaml, _ := flags.GetBool("yaml"); yaml {
		cfg.Output.Format = "yaml"
	}
}

// applyAgentFlag applies --agent. Once agent mode is enabled,
// cliutil.WriteResult/PrintAgentError always emit JSON regardless of
// cfg.Output.Format, so no forcing happens here.
func applyAgentFlag(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if agent, _ := flags.GetBool("agent"); agent {
		cfg.Agent.Enabled = true
	}
}
