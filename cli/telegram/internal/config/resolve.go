// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다. 값이 있으면 설정 파일을 읽지 않고
// 이 값을 쓰며, 설정을 파일로 저장하는 길은 configsrc.CheckWritable(ConfigDataEnv)로 막는다.
const ConfigDataEnv = "TELEGRAM_CLI_CONFIG_DATA"

// DefaultPath는 기본 설정 파일 경로 ~/.telegram-cli/config.yaml이다.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".telegram-cli", "config.yaml"), nil
}

// ProfileError는 고른 프로필이 설정에 없을 때의 오류다. cliutil이 입력 오류(종료 코드 5)로 낸다.
type ProfileError struct {
	Name      string
	Available []string
}

func (e *ProfileError) Error() string {
	return fmt.Sprintf("프로필 %q이(가) 설정에 없습니다 (등록된 프로필: %v)", e.Name, e.Available)
}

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

// Load는 플래그 > TELEGRAM_CLI_* 환경변수 > 설정 순으로 합친다.
//
// 프로필은 --profile, TELEGRAM_CLI_PROFILE, default.profile, "default" 순으로 고른다.
// TELEGRAM_CLI_BOT_TOKEN·_API_ID·_API_HASH·_SESSION과 --bot-token은 고른 프로필의 값을 덮는다.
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

// Profiles는 설정의 프로필을 이름순으로, 고르게 될 프로필 이름과 함께 돌려준다. profiles가 없고
// default.*에 값이 있으면 "default" 하나다. 모르는 --profile이어도 실패하지 않는다.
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
	d := Profile{BotToken: cfg.Default.BotToken, APIID: cfg.Default.APIID, APIHash: cfg.Default.APIHash, Session: cfg.Default.Session}
	if _, ok := byName[DefaultProfile]; !ok && d != (Profile{}) {
		byName[DefaultProfile] = d
	}
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, byName, activeName(cfg, flags), nil
}

// ActiveName은 Load가 고를 프로필 이름이다(모르는 이름이어도 실패하지 않는다). 저장 명령이 쓴다.
func ActiveName(flags *pflag.FlagSet) (string, error) {
	cfg, err := readFile(flags)
	if err != nil {
		return "", err
	}
	return activeName(cfg, flags), nil
}

func activeName(cfg *Config, flags *pflag.FlagSet) string {
	if flags != nil {
		if p, _ := flags.GetString("profile"); p != "" {
			return p
		}
	}
	if p := os.Getenv("TELEGRAM_CLI_PROFILE"); p != "" {
		return p
	}
	if cfg.Default.Profile != "" {
		return cfg.Default.Profile
	}
	return DefaultProfile
}

func selectProfile(cfg *Config, flags *pflag.FlagSet) error {
	cfg.Active = activeName(cfg, flags)

	if p := cfg.Profiles[cfg.Active]; p != nil {
		cfg.Default.BotToken, cfg.Default.APIID, cfg.Default.APIHash, cfg.Default.Session = p.BotToken, p.APIID, p.APIHash, p.Session
	} else if cfg.Active != DefaultProfile {
		names := make([]string, 0, len(cfg.Profiles))
		for n := range cfg.Profiles {
			names = append(names, n)
		}
		sort.Strings(names)
		return &ProfileError{Name: cfg.Active, Available: names}
	}

	if t := os.Getenv("TELEGRAM_CLI_BOT_TOKEN"); t != "" {
		cfg.Default.BotToken = t
	}
	if id := os.Getenv("TELEGRAM_CLI_API_ID"); id != "" {
		n := 0
		if _, err := fmt.Sscanf(id, "%d", &n); err != nil || n <= 0 {
			return fmt.Errorf("TELEGRAM_CLI_API_ID는 양의 정수여야 합니다")
		}
		cfg.Default.APIID = n
	}
	if h := os.Getenv("TELEGRAM_CLI_API_HASH"); h != "" {
		cfg.Default.APIHash = h
	}
	if s := os.Getenv("TELEGRAM_CLI_SESSION"); s != "" {
		cfg.Default.Session = s
	}
	if flags != nil {
		if t, _ := flags.GetString("bot-token"); t != "" {
			cfg.Default.BotToken = t
		}
	}
	return nil
}

// ResolvePath는 쓸 설정 파일 경로다: --config 값, 없으면 DefaultPath().
func ResolvePath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if path, _ := flags.GetString("config"); path != "" {
			return path, nil
		}
	}
	return DefaultPath()
}

// bindEnv는 연결 외 환경변수를 설정 키에 묶는다. 연결 값(TOKEN·API_ID·API_HASH·SESSION)은
// selectProfile에서 고른 프로필 위에 덮는다.
func bindEnv(v *viper.Viper) {
	for key, env := range map[string]string{
		"default.profile":  "TELEGRAM_CLI_PROFILE",
		"default.base_url": "TELEGRAM_CLI_BASE_URL",
		"output.format":    "TELEGRAM_CLI_OUTPUT",
		"agent.enabled":    "TELEGRAM_CLI_AGENT_MODE",
	} {
		_ = v.BindEnv(key, env)
	}
}

func applyOutputFlags(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if j, _ := flags.GetBool("json"); j {
		cfg.Output.Format = "json"
	}
	if y, _ := flags.GetBool("yaml"); y {
		cfg.Output.Format = "yaml"
	}
}

func applyAgentFlag(cfg *Config, flags *pflag.FlagSet) {
	if flags == nil {
		return
	}
	if a, _ := flags.GetBool("agent"); a {
		cfg.Agent.Enabled = true
	}
}
