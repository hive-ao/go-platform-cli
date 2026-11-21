// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정
// 파일(--config 포함)을 읽지 않고 이 값을 쓰며, 설정을 파일로 저장하는 길은
// configsrc.CheckWritable(ConfigDataEnv)로 막는다.
const ConfigDataEnv = "CLOUDFLARE_CLI_CONFIG_DATA"

// DefaultPath returns the default config file path, ~/.cloudflare-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".cloudflare-cli", "config.yaml"), nil
}

// Load resolves the configuration by merging, in priority order, CLI flags,
// CLOUDFLARE_CLI_* environment variables, and the YAML config file.
func Load(flags *pflag.FlagSet) (*Config, error) {
	path, err := ResolvePath(flags)
	if err != nil {
		return nil, err
	}

	v := viper.New()
	v.SetConfigType("yaml")

	data, fromEnv, err := configsrc.Read(ConfigDataEnv, path)
	if err != nil {
		return nil, err
	}
	if data != nil {
		if err := v.ReadConfig(bytes.NewReader(data)); err != nil {
			if fromEnv {
				// 값에는 토큰이 들어 있어 원인 오류(내용 일부를 담을 수 있다)를 붙이지 않는다.
				return nil, fmt.Errorf("%s의 YAML을 해석할 수 없습니다", ConfigDataEnv)
			}
			return nil, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
		}
	}

	bindEnv(v)

	cfg := defaultConfig()
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("설정을 해석할 수 없습니다: %w", err)
	}

	cfg.Active = cfg.Default.Profile
	if cfg.Active == "" {
		cfg.Active = DefaultProfile
	}
	if flags != nil {
		if p, _ := flags.GetString("profile"); p != "" {
			cfg.Active = p
		}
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

// bindEnv wires the CLOUDFLARE_CLI_* environment variables to their config.yaml key.
// The API token and account ID variables are applied to the active profile by
// Config.ActiveProfile.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"default.profile": "CLOUDFLARE_CLI_PROFILE",
		"output.format":   "CLOUDFLARE_CLI_OUTPUT",
		"agent.enabled":   "CLOUDFLARE_CLI_AGENT_MODE",
	}
	for key, env := range envMap {
		_ = v.BindEnv(key, env)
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
