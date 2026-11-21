// @author Seok Kyun. Choi.
// @since 2026-08-23
package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	mapstructure "github.com/go-viper/mapstructure/v2"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정
// 파일(--config 포함)을 읽지 않고 이 값을 쓰며, 설정을 파일로 저장하는 길은
// configsrc.CheckWritable(ConfigDataEnv)로 막는다.
const ConfigDataEnv = "KAFKA_CLI_CONFIG_DATA"

// DefaultPath returns the default config file path, ~/.kafka-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".kafka-cli", "config.yaml"), nil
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
	// StringToSliceHookFunc lets a bootstrap_servers written as a plain
	// comma-separated string decode into []string the same way a YAML list
	// does natively.
	hook := mapstructure.ComposeDecodeHookFunc(mapstructure.StringToSliceHookFunc(","))
	if err := v.Unmarshal(cfg, viper.DecodeHook(hook)); err != nil {
		return nil, fmt.Errorf("설정을 해석할 수 없습니다: %w", err)
	}
	return cfg, nil
}

// Load resolves the configuration by merging, in priority order,
// CLI flags, KAFKA_CLI_* environment variables, and the YAML config file.
//
// The connection profile is chosen by --profile, KAFKA_CLI_PROFILE,
// default.profile, then "default". --bootstrap-servers/--client-id and
// KAFKA_CLI_BOOTSTRAP_SERVERS/KAFKA_CLI_CLIENT_ID override the selected
// profile's values.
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

	return cfg, nil
}

// LoadSettings resolves only the profile-independent settings (output,
// agent) — what is needed to report an error, or to run a command that does
// not connect, even when the selected profile does not exist. The
// connection fields are left as read from default.*.
func LoadSettings(flags *pflag.FlagSet) (*Config, error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, err
	}
	applyOutputFlags(cfg, flags)
	applyAgentFlag(cfg, flags)
	return cfg, nil
}

// Profiles returns the profiles defined in the config file in name order,
// plus the name of the one that would be selected. A file without profiles
// yields the single profile "default" (when default.* has a connection
// value). It does not fail on an unknown --profile.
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
	d := cfg.Default
	if _, ok := byName[DefaultProfile]; !ok && (len(d.BootstrapServers) > 0 || d.ClientID != "") {
		byName[DefaultProfile] = Profile{BootstrapServers: d.BootstrapServers, ClientID: d.ClientID}
	}
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, byName, activeName(cfg, flags), nil
}

func activeName(cfg *Config, flags *pflag.FlagSet) string {
	if flags != nil {
		if p, _ := flags.GetString("profile"); p != "" {
			return p
		}
	}
	if cfg.Default.Profile != "" {
		return cfg.Default.Profile
	}
	return DefaultProfile
}

// selectProfile fills cfg.Active and the connection fields of cfg.Default
// from the selected profile, then applies the KAFKA_CLI_BOOTSTRAP_SERVERS/
// KAFKA_CLI_CLIENT_ID env and --bootstrap-servers/--client-id flag
// overrides. Without a profiles entry for "default", the default.* values
// are used unchanged.
func selectProfile(cfg *Config, flags *pflag.FlagSet) error {
	cfg.Active = activeName(cfg, flags)

	if p := cfg.Profiles[cfg.Active]; p != nil {
		cfg.Default.BootstrapServers, cfg.Default.ClientID = p.BootstrapServers, p.ClientID
	} else if cfg.Active != DefaultProfile {
		names := make([]string, 0, len(cfg.Profiles)+1)
		for n := range cfg.Profiles {
			names = append(names, n)
		}
		if _, ok := cfg.Profiles[DefaultProfile]; !ok && (len(cfg.Default.BootstrapServers) > 0 || cfg.Default.ClientID != "") {
			names = append(names, DefaultProfile)
		}
		sort.Strings(names)
		return &ProfileError{Name: cfg.Active, Available: names}
	}

	if s := splitServers(os.Getenv("KAFKA_CLI_BOOTSTRAP_SERVERS")); len(s) > 0 {
		cfg.Default.BootstrapServers = s
	}
	if c := os.Getenv("KAFKA_CLI_CLIENT_ID"); c != "" {
		cfg.Default.ClientID = c
	}
	if flags != nil {
		// --bootstrap-servers is read with GetStringSlice rather than bound
		// through viper: a pflag.StringSlice's String() renders as "[a,b]".
		if s, _ := flags.GetStringSlice("bootstrap-servers"); len(s) > 0 {
			cfg.Default.BootstrapServers = s
		}
		if c, _ := flags.GetString("client-id"); c != "" {
			cfg.Default.ClientID = c
		}
	}
	return nil
}

// splitServers splits a comma-separated server list, dropping blanks.
func splitServers(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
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
// docs/design.md to their config.yaml key. KAFKA_CLI_BOOTSTRAP_SERVERS/
// CLIENT_ID are not bound: they override the selected profile in
// selectProfile.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"default.profile": "KAFKA_CLI_PROFILE",
		"output.format":   "KAFKA_CLI_OUTPUT",
		"agent.enabled":   "KAFKA_CLI_AGENT_MODE",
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
