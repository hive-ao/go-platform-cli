// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정
// 파일(--config 포함)을 읽지 않고 이 값을 쓰며, 설정을 파일로 저장하는 길은
// configsrc.CheckWritable(ConfigDataEnv)로 막는다.
const ConfigDataEnv = "YOUTUBE_CLI_CONFIG_DATA"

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

	// Read before env and flags are bound: these are the file's own values.
	// The raw map also keeps entries that have no keys.
	fileProfile := strings.ToLower(strings.TrimSpace(v.GetString("default.profile")))
	var entries []string
	for name := range v.GetStringMap("profiles") {
		entries = append(entries, name)
	}

	bindEnv(v)
	bindFlags(v, flags)

	cfg := defaultConfig()
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("설정을 해석할 수 없습니다: %w", err)
	}

	applyProfile(cfg, fileProfile, entries)
	applyClientOverrides(cfg, flags)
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
		"default.client_id":          "YOUTUBE_CLI_CLIENT_ID",
		"default.client_secret":      "YOUTUBE_CLI_CLIENT_SECRET",
		"default.refresh_token":      "YOUTUBE_CLI_REFRESH_TOKEN",
		"default.builtin_client":     "YOUTUBE_CLI_BUILTIN_CLIENT",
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
