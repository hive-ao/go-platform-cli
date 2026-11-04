// @author Seok Kyun. Choi.
// @since 2026-07-03
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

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

// ProfileError reports a selected profile that is not defined in the config
// file. cliutil maps it to the input-error exit code.
type ProfileError struct {
	Name      string
	Available []string
}

func (e *ProfileError) Error() string {
	return fmt.Sprintf("프로필 %q이(가) 설정 파일에 없습니다 (등록된 프로필: %v)", e.Name, e.Available)
}

// readFile reads the YAML config file (a missing file yields defaults) and
// binds the non-connection environment variables.
func readFile(flags *pflag.FlagSet) (*Config, error) {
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

	cfg := defaultConfig()
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("설정을 해석할 수 없습니다: %w", err)
	}
	return cfg, nil
}

// Load resolves the configuration by merging, in priority order,
// CLI flags, DOORAY_CLI_* environment variables, and the YAML config file.
//
// The connection profile is chosen by --profile, DOORAY_CLI_PROFILE,
// dooray.profile, then "default". --host/--token and DOORAY_CLI_HOST/
// DOORAY_CLI_TOKEN override the selected profile's host/token.
func Load(flags *pflag.FlagSet) (*Config, error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, err
	}

	if err := selectProfile(cfg, flags); err != nil {
		return nil, err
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

// Profiles returns the profiles defined in the config file in name order,
// plus the name of the one that would be selected. A file without profiles
// yields the single profile "default". It does not fail on an unknown
// --profile.
func Profiles(flags *pflag.FlagSet) (names []string, byName map[string]Profile, active string, err error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, nil, "", err
	}
	byName = map[string]Profile{}
	for n, p := range cfg.Profiles {
		if p != nil {
			byName[n] = *p
		}
	}
	if _, ok := byName[DefaultProfile]; !ok && (cfg.Dooray.Host != "" || cfg.Dooray.Token != "") {
		byName[DefaultProfile] = legacyProfile(cfg)
	}
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, byName, activeName(cfg, flags), nil
}

func legacyProfile(cfg *Config) Profile {
	d := cfg.Dooray
	return Profile{Host: d.Host, Token: d.Token, Web: d.Web, AdminHost: d.AdminHost, AdminToken: d.AdminToken, FileHost: d.FileHost}
}

func activeName(cfg *Config, flags *pflag.FlagSet) string {
	if flags != nil {
		if p, _ := flags.GetString("profile"); p != "" {
			return p
		}
	}
	if p := os.Getenv("DOORAY_CLI_PROFILE"); p != "" {
		return p
	}
	if cfg.Dooray.Profile != "" {
		return cfg.Dooray.Profile
	}
	return DefaultProfile
}

// selectProfile fills cfg.Active and the connection fields of cfg.Dooray
// from the selected profile, then applies the DOORAY_CLI_HOST/TOKEN env and
// --host/--token flag overrides. Without a profiles entry for "default",
// the dooray.* values are used unchanged.
func selectProfile(cfg *Config, flags *pflag.FlagSet) error {
	cfg.Active = activeName(cfg, flags)

	if p := cfg.Profiles[cfg.Active]; p != nil {
		d := &cfg.Dooray
		d.Host, d.Token, d.Web = p.Host, p.Token, p.Web
		d.AdminHost, d.AdminToken, d.FileHost = p.AdminHost, p.AdminToken, p.FileHost
	} else if cfg.Active != DefaultProfile {
		names := make([]string, 0, len(cfg.Profiles))
		for n := range cfg.Profiles {
			names = append(names, n)
		}
		sort.Strings(names)
		return &ProfileError{Name: cfg.Active, Available: names}
	}

	if h := os.Getenv("DOORAY_CLI_HOST"); h != "" {
		cfg.Dooray.Host = h
	}
	if t := os.Getenv("DOORAY_CLI_TOKEN"); t != "" {
		cfg.Dooray.Token = t
	}
	if flags != nil {
		if h, _ := flags.GetString("host"); h != "" {
			cfg.Dooray.Host = h
		}
		if t, _ := flags.GetString("token"); t != "" {
			cfg.Dooray.Token = t
		}
	}
	return nil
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
// config.yaml key. DOORAY_CLI_HOST/TOKEN are not bound: they override the
// selected profile in selectProfile.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"dooray.profile": "DOORAY_CLI_PROFILE",
		"output.format":  "DOORAY_CLI_OUTPUT",
		"agent.enabled":  "DOORAY_CLI_AGENT_MODE",
	}
	for key, env := range envMap {
		_ = v.BindEnv(key, env)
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

// applyAgentFlag applies --agent.
func applyAgentFlag(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if agent, _ := flags.GetBool("agent"); agent {
		cfg.Agent.Enabled = true
	}
}
