// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정
// 파일(--config 포함)을 읽지 않고 이 값을 쓰며, 설정을 파일로 저장하는 길은
// configsrc.CheckWritable(ConfigDataEnv)로 막는다.
const ConfigDataEnv = "GA4_CLI_CONFIG_DATA"

// DefaultPath returns the default config file path, ~/.ga4-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".ga4-cli", "config.yaml"), nil
}

// ProfileError reports a selected profile that is not defined in the config
// file. cliutil maps it to invalid_argument.
type ProfileError struct {
	Name      string
	Available []string
}

func (e *ProfileError) Error() string {
	return fmt.Sprintf("프로필 %q이(가) 설정 파일에 없습니다 (등록된 프로필: %v)", e.Name, e.Available)
}

// Load resolves the configuration by merging, in priority order,
// CLI flags, GA4_CLI_* environment variables, and the YAML config file.
//
// The connection profile is chosen by --profile, GA4_CLI_PROFILE,
// default.profile, then "default". --credentials-file/--property and
// GA4_CLI_CREDENTIALS_FILE/GA4_CLI_PROPERTY override the selected profile's
// values.
func Load(flags *pflag.FlagSet) (*Config, error) {
	return loadProfile(flags, false)
}

// LoadLogin is Load for the auth commands: a profile name that is not in the
// config is accepted, because logging in is how a profile comes to be.
func LoadLogin(flags *pflag.FlagSet) (*Config, error) {
	return loadProfile(flags, true)
}

func loadProfile(flags *pflag.FlagSet, anyName bool) (*Config, error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, err
	}

	if err := selectProfile(cfg, flags, anyName); err != nil {
		return nil, err
	}

	applyOutputFlags(cfg, flags)
	applyAgentFlag(cfg, flags)

	return cfg, nil
}

// LoadSettings resolves the output and agent settings like Load, without
// selecting a connection profile — it does not fail on an unknown
// --profile. Connection fields hold the raw default.* values.
func LoadSettings(flags *pflag.FlagSet) (*Config, error) {
	cfg, err := readFile(flags)
	if err != nil {
		return nil, err
	}
	applyOutputFlags(cfg, flags)
	applyAgentFlag(cfg, flags)
	return cfg, nil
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
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("설정을 해석할 수 없습니다: %w", err)
	}
	return cfg, nil
}

// Profiles returns the profiles defined in the config file in name order,
// plus the name of the one that would be selected. A file without a
// profiles entry for "default" but with default.credentials_file or
// default.default_property yields the profile "default" from those. It does
// not fail on an unknown --profile.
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
	if _, ok := byName[DefaultProfile]; !ok && (cfg.Default.CredentialsFile != "" || cfg.Default.Property != "" || cfg.Default.RefreshToken != "") {
		byName[DefaultProfile] = Profile{CredentialsFile: cfg.Default.CredentialsFile, Property: cfg.Default.Property,
			RefreshToken: cfg.Default.RefreshToken, BuiltinClient: cfg.Default.BuiltinClient}
	}
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, byName, ActiveName(cfg, flags), nil
}

// ActiveName returns the profile selected by --profile, GA4_CLI_PROFILE,
// default.profile, then "default".
func ActiveName(cfg *Config, flags *pflag.FlagSet) string {
	if flags != nil {
		if p, _ := flags.GetString("profile"); p != "" {
			return p
		}
	}
	if p := os.Getenv("GA4_CLI_PROFILE"); p != "" {
		return p
	}
	if cfg.Default.Profile != "" {
		return cfg.Default.Profile
	}
	return DefaultProfile
}

// selectProfile fills cfg.Active and the connection fields of cfg.Default
// from the selected profile, then applies the env and flag overrides.
// Without a profiles entry for "default", the default.* values are used
// unchanged.
func selectProfile(cfg *Config, flags *pflag.FlagSet, anyName bool) error {
	cfg.Active = ActiveName(cfg, flags)
	if !profileName.MatchString(cfg.Active) {
		// The name becomes a token file name.
		return &ProfileError{Name: cfg.Active, Available: []string{DefaultProfile}}
	}

	if p := cfg.Profiles[cfg.Active]; p != nil {
		cfg.Default.CredentialsFile, cfg.Default.Property = p.CredentialsFile, p.Property
		cfg.Default.RefreshToken, cfg.Default.BuiltinClient = p.RefreshToken, p.BuiltinClient
	} else if cfg.Active != DefaultProfile && (anyName || os.Getenv("GA4_CLI_REFRESH_TOKEN") != "" || hasToken(cfg.Active)) {
		// A login without a profiles entry: nothing is inherited.
		cfg.Default.CredentialsFile, cfg.Default.Property = "", ""
		cfg.Default.RefreshToken, cfg.Default.BuiltinClient = "", false
	} else if cfg.Active != DefaultProfile {
		// "default" is always selectable: it falls back to default.*.
		names := []string{DefaultProfile}
		for n := range cfg.Profiles {
			if n != DefaultProfile {
				names = append(names, n)
			}
		}
		sort.Strings(names)
		return &ProfileError{Name: cfg.Active, Available: names}
	}

	if c := os.Getenv("GA4_CLI_CREDENTIALS_FILE"); c != "" {
		cfg.Default.CredentialsFile = c
	}
	if t := os.Getenv("GA4_CLI_REFRESH_TOKEN"); t != "" {
		cfg.Default.RefreshToken = t
	}
	if b, err := strconv.ParseBool(os.Getenv("GA4_CLI_BUILTIN_CLIENT")); err == nil {
		cfg.Default.BuiltinClient = b
	}
	if p := os.Getenv("GA4_CLI_PROPERTY"); p != "" {
		cfg.Default.Property = p
	}
	if flags != nil {
		if c, _ := flags.GetString("credentials-file"); c != "" {
			cfg.Default.CredentialsFile = c
		}
		if p, _ := flags.GetString("property"); p != "" {
			cfg.Default.Property = p
		}
	}
	return nil
}

var profileName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// TokenPath is the login token file of a profile: token.json for "default",
// token-<name>.json otherwise, next to the default config file.
func TokenPath(profile string) (string, error) {
	path, err := DefaultPath()
	if err != nil {
		return "", err
	}
	name := "token.json"
	if profile != DefaultProfile {
		name = "token-" + profile + ".json"
	}
	return filepath.Join(filepath.Dir(path), name), nil
}

func hasToken(profile string) bool {
	path, err := TokenPath(profile)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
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

// bindEnv wires the GA4_CLI_* environment variables to their config.yaml
// key. GA4_CLI_CREDENTIALS_FILE/GA4_CLI_PROPERTY are not bound: they
// override the selected profile in selectProfile.
func bindEnv(v *viper.Viper) {
	envMap := map[string]string{
		"default.profile": "GA4_CLI_PROFILE",
		"output.format":   "GA4_CLI_OUTPUT",
		"agent.enabled":   "GA4_CLI_AGENT_MODE",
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
