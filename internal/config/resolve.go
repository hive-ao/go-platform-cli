// @author Seok Kyun. Choi.
// @since 2026-07-03
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// DefaultPath returns the default config file path, ~/.config/dooray-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".config", "dooray-cli", "config.yaml"), nil
}

// Load resolves the configuration by merging, in priority order,
// CLI flags, DOORAY_CLI_* environment variables, and the YAML config file.
func Load(flags *pflag.FlagSet) (*Config, error) {
	path, err := configPath(flags)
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

	if cfg.Dooray.Host == "" {
		return nil, fmt.Errorf("dooray.host는 필수입니다 (config.yaml 또는 --host)")
	}
	if cfg.Dooray.Token == "" {
		return nil, fmt.Errorf("dooray.token은 필수입니다 (config.yaml 또는 --token)")
	}

	return cfg, nil
}

func configPath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if path, _ := flags.GetString("config"); path != "" {
			return path, nil
		}
	}
	return DefaultPath()
}

// bindEnv wires the DOORAY_CLI_* environment variables to their
// config.yaml key.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"dooray.host":   "DOORAY_CLI_HOST",
		"dooray.token":  "DOORAY_CLI_TOKEN",
		"output.format": "DOORAY_CLI_OUTPUT",
		"agent.enabled": "DOORAY_CLI_AGENT_MODE",
	}
	for key, env := range envMap {
		_ = v.BindEnv(key, env)
	}
}

func bindFlags(v *viper.Viper, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	_ = v.BindPFlag("dooray.host", flags.Lookup("host"))
	_ = v.BindPFlag("dooray.token", flags.Lookup("token"))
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

// applyAgentFlag applies --agent.
func applyAgentFlag(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if agent, _ := flags.GetBool("agent"); agent {
		cfg.Agent.Enabled = true
	}
}
