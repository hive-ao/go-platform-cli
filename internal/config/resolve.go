// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// DefaultPath returns the default config file path, <state dir>/config.yaml.
func DefaultPath() (string, error) {
	dir, err := StateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

// Load resolves the configuration by merging, in priority order,
// CLI flags, YOUTUBE_CLI_* environment variables, and the YAML config file.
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
// when set, otherwise DefaultPath().
func ResolvePath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if path, _ := flags.GetString("config"); path != "" {
			return path, nil
		}
	}
	return DefaultPath()
}

// bindEnv wires the YOUTUBE_CLI_* environment variables to their config.yaml key.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"default.client_secret_file": "YOUTUBE_CLI_CLIENT_SECRET_FILE",
		"default.profile":            "YOUTUBE_CLI_PROFILE",
		"output.format":              "YOUTUBE_CLI_OUTPUT",
		"agent.enabled":              "YOUTUBE_CLI_AGENT_MODE",
	}
	for key, env := range envMap {
		_ = v.BindEnv(key, env)
	}
}

func bindFlags(v *viper.Viper, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if f := flags.Lookup("client-secret-file"); f != nil {
		_ = v.BindPFlag("default.client_secret_file", f)
	}
	if f := flags.Lookup("profile"); f != nil {
		_ = v.BindPFlag("default.profile", f)
	}
}

// applyOutputFlags applies --json/--yaml, which have no 1:1 config key.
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
