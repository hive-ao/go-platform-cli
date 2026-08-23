// @author Seok Kyun. Choi.
// @since 2026-08-23
package config

import (
	"fmt"
	"os"
	"path/filepath"

	mapstructure "github.com/go-viper/mapstructure/v2"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// DefaultPath returns the default config file path, ~/.kafka-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".kafka-cli", "config.yaml"), nil
}

// Load resolves the configuration by merging, in priority order,
// CLI flags, KAFKA_CLI_* environment variables, and the YAML config file.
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
	// StringToSliceHookFunc lets KAFKA_CLI_BOOTSTRAP_SERVERS (a plain
	// comma-separated env var string) decode into []string the same way a
	// YAML list already does natively.
	hook := mapstructure.ComposeDecodeHookFunc(mapstructure.StringToSliceHookFunc(","))
	if err := v.Unmarshal(cfg, viper.DecodeHook(hook)); err != nil {
		return nil, fmt.Errorf("설정을 해석할 수 없습니다: %w", err)
	}

	applyOutputFlags(cfg, flags)
	applyAgentFlag(cfg, flags)
	applyBootstrapServersFlag(cfg, flags)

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

// bindEnv wires the KAFKA_CLI_* environment variables documented in
// docs/design.md to their config.yaml key.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"default.bootstrap_servers": "KAFKA_CLI_BOOTSTRAP_SERVERS",
		"default.client_id":         "KAFKA_CLI_CLIENT_ID",
		"output.format":             "KAFKA_CLI_OUTPUT",
		"agent.enabled":             "KAFKA_CLI_AGENT_MODE",
	}
	for key, env := range envMap {
		_ = v.BindEnv(key, env)
	}
}

func bindFlags(v *viper.Viper, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if f := flags.Lookup("client-id"); f != nil {
		_ = v.BindPFlag("default.client_id", f)
	}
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

// applyBootstrapServersFlag applies --bootstrap-servers. It is not bound
// through viper.BindPFlag: a pflag.StringSlice's String() renders as
// "[a,b]" (brackets included), which would break the comma-split decode
// hook used for the env var — so the override is applied directly instead.
func applyBootstrapServersFlag(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if servers, _ := flags.GetStringSlice("bootstrap-servers"); len(servers) > 0 {
		cfg.Default.BootstrapServers = servers
	}
}
