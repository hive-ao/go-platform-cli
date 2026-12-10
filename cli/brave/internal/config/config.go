// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package config는 brave-cli 설정을 읽고 저장한다. 값은 플래그 > 환경변수
// (BRAVE_CLI_*) > 설정 파일(~/.brave-cli/config.yaml) 순으로 합친다. 설정 파일
// 내용 전체를 BRAVE_CLI_CONFIG_DATA로 줄 수도 있다(이때 파일은 읽지도 쓰지도 않는다).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"

	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// ConfigDataEnv는 설정 파일 내용(같은 YAML)을 담는 환경변수다.
const ConfigDataEnv = "BRAVE_CLI_CONFIG_DATA"

// TokenEnv는 구독 토큰을 직접 담는 환경변수다(하이브 키 저장소가 넣어 준다).
const TokenEnv = "BRAVE_CLI_TOKEN"

// Output은 사람용 출력 형식이다.
type Output struct {
	Format string `yaml:"format"`
}

// Agent는 AI 에이전트 모드(항상 JSON)다.
type Agent struct {
	Enabled bool `yaml:"enabled"`
}

// File은 설정 파일의 모양이다.
type File struct {
	// Token은 Brave Search API 구독 토큰이다. 로그에 남기지 않는다.
	Token string `yaml:"token"`
	// Timeout은 요청 제한(초, 기본 30)이다.
	Timeout int `yaml:"timeout"`
	// BaseURL은 API 주소를 바꾼다(프록시·테스트용, 기본 https://api.search.brave.com/res/v1).
	// 토큰이 이 주소로 가므로 믿는 곳만 적는다.
	BaseURL string `yaml:"base_url,omitempty"`
	// Country·SearchLang·UILang·SafeSearch는 검색 기본값이다(플래그가 이긴다).
	Country    string `yaml:"country,omitempty"`
	SearchLang string `yaml:"search_lang,omitempty"`
	UILang     string `yaml:"ui_lang,omitempty"`
	SafeSearch string `yaml:"safesearch,omitempty"`
	Output     Output `yaml:"output"`
	Agent      Agent  `yaml:"agent"`
}

// Token 출처 이름.
const (
	SourceNone       = ""
	SourceEnv        = "env"
	SourceConfigData = "config-data"
	SourceFile       = "file"
)

// Config는 합쳐진 설정이다.
type Config struct {
	File
	// TokenSource는 토큰이 어디서 왔는지다(SourceEnv·SourceConfigData·SourceFile·"").
	TokenSource string
	// Path는 설정 파일 경로다.
	Path string
}

// DefaultPath는 ~/.brave-cli/config.yaml이다.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".brave-cli", "config.yaml"), nil
}

// ResolvePath는 --config 값, 없으면 DefaultPath다.
func ResolvePath(flags *pflag.FlagSet) (string, error) {
	if flags != nil {
		if p, _ := flags.GetString("config"); p != "" {
			return p, nil
		}
	}
	return DefaultPath()
}

func readFile(path string) (*File, bool, error) {
	f := &File{Output: Output{Format: "human"}}
	data, fromEnv, err := configsrc.Read(ConfigDataEnv, path)
	if err != nil {
		return nil, false, err
	}
	if data == nil {
		return f, false, nil
	}
	if err := yaml.Unmarshal(data, f); err != nil {
		if fromEnv {
			// 값에 토큰이 있어 원인 오류(내용 일부를 담을 수 있다)를 붙이지 않는다.
			return nil, true, fmt.Errorf("%s의 YAML을 해석할 수 없습니다", ConfigDataEnv)
		}
		return nil, false, fmt.Errorf("설정을 해석할 수 없습니다 (%s): %w", path, err)
	}
	return f, fromEnv, nil
}

// Load는 설정을 합쳐 돌려준다.
func Load(flags *pflag.FlagSet) (*Config, error) {
	path, err := ResolvePath(flags)
	if err != nil {
		return nil, err
	}
	f, fromData, err := readFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{File: *f, Path: path}
	if cfg.Token != "" {
		cfg.TokenSource = SourceFile
		if fromData {
			cfg.TokenSource = SourceConfigData
		}
	}
	if v := os.Getenv(TokenEnv); v != "" {
		cfg.Token, cfg.TokenSource = v, SourceEnv
	}
	env := func(dst *string, name string) {
		if v := os.Getenv(name); v != "" {
			*dst = v
		}
	}
	env(&cfg.BaseURL, "BRAVE_CLI_BASE_URL")
	env(&cfg.Country, "BRAVE_CLI_COUNTRY")
	env(&cfg.SearchLang, "BRAVE_CLI_SEARCH_LANG")
	env(&cfg.UILang, "BRAVE_CLI_UI_LANG")
	env(&cfg.SafeSearch, "BRAVE_CLI_SAFESEARCH")
	env(&cfg.Output.Format, "BRAVE_CLI_OUTPUT")
	if v := os.Getenv("BRAVE_CLI_TIMEOUT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Timeout = n
		}
	}
	if v := os.Getenv("BRAVE_CLI_AGENT_MODE"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Agent.Enabled = b
		}
	}
	if flags != nil {
		if j, _ := flags.GetBool("json"); j {
			cfg.Output.Format = "json"
		}
		if y, _ := flags.GetBool("yaml"); y {
			cfg.Output.Format = "yaml"
		}
		if a, _ := flags.GetBool("agent"); a {
			cfg.Agent.Enabled = true
		}
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30
	}
	return cfg, nil
}

// SaveToken은 path의 설정 파일에 token을 쓴다. 다른 값은 보존한다(주석은 보존하지
// 않는다). 파일은 토큰이 있으므로 권한 600으로 만든다. token이 ""이면 토큰을 지운다.
func SaveToken(path, token string) error {
	if err := configsrc.CheckWritable(ConfigDataEnv); err != nil {
		return err
	}
	f, _, err := readFile(path)
	if err != nil {
		return err
	}
	f.Token = token
	if f.Timeout <= 0 {
		f.Timeout = 30
	}
	data, err := yaml.Marshal(f)
	if err != nil {
		return fmt.Errorf("설정을 직렬화할 수 없습니다: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("설정 디렉터리를 만들 수 없습니다: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("설정 파일을 저장할 수 없습니다 (%s): %w", path, err)
	}
	return nil
}
