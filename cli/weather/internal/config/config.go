// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package config는 weather-cli 설정을 읽는다. 값은 플래그 > 환경변수
// (WEATHER_CLI_*) > 설정 파일(~/.weather-cli/config.yaml) 순으로 합친다. 설정 파일
// 내용 전체를 WEATHER_CLI_CONFIG_DATA로 줄 수도 있다(이때 파일은 읽지 않는다).
//
// Open-Meteo는 키 없이 부르므로 필수 값이 없다. 선택 칸 apikey(상업용 키)만 비밀이고
// 기본 위치(location)는 개인 정보다 — 둘 다 출력·로그에 싣지 않는다.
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
const ConfigDataEnv = "WEATHER_CLI_CONFIG_DATA"

// APIKeyEnv는 상업용 키를 직접 담는 환경변수다(하이브 키 저장소가 넣어 준다).
const APIKeyEnv = "WEATHER_CLI_APIKEY"

// Output은 사람용 출력 형식이다.
type Output struct {
	Format string `yaml:"format"`
}

// Agent는 AI 에이전트 모드(항상 JSON)다.
type Agent struct {
	Enabled bool `yaml:"enabled"`
}

// Location은 위치를 지정하지 않았을 때 쓰는 기본 위치다. 개인 정보다.
type Location struct {
	Name      string   `yaml:"name,omitempty"`
	Latitude  *float64 `yaml:"latitude,omitempty"`
	Longitude *float64 `yaml:"longitude,omitempty"`
}

// Set은 좌표가 둘 다 있는지다.
func (l Location) Set() bool { return l.Latitude != nil && l.Longitude != nil }

// File은 설정 파일의 모양이다.
type File struct {
	// APIKey는 Open-Meteo 상업용 키(선택)다. 있으면 상업용 주소로 부른다. 로그에 남기지 않는다.
	APIKey string `yaml:"apikey,omitempty"`
	// Timeout은 요청 제한(초, 기본 30)이다.
	Timeout int `yaml:"timeout"`
	// BaseURL은 API 주소를 바꾼다(프록시·테스트용). 키가 이 주소로 가므로 믿는 곳만 적는다.
	BaseURL string `yaml:"base_url,omitempty"`
	// Language는 지명 언어(기본 ko)다.
	Language string `yaml:"language,omitempty"`
	// 단위 기본값(플래그가 이긴다): celsius|fahrenheit · kmh|ms|mph|kn · mm|inch.
	TemperatureUnit   string   `yaml:"temperature_unit,omitempty"`
	WindSpeedUnit     string   `yaml:"wind_speed_unit,omitempty"`
	PrecipitationUnit string   `yaml:"precipitation_unit,omitempty"`
	Location          Location `yaml:"location"`
	Output            Output   `yaml:"output"`
	Agent             Agent    `yaml:"agent"`
}

// APIKey 출처 이름.
const (
	SourceNone       = ""
	SourceEnv        = "env"
	SourceConfigData = "config-data"
	SourceFile       = "file"
)

// Config는 합쳐진 설정이다.
type Config struct {
	File
	// KeySource는 상업용 키가 어디서 왔는지다.
	KeySource string
	// Path는 설정 파일 경로다.
	Path string
}

// DefaultPath는 ~/.weather-cli/config.yaml이다.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".weather-cli", "config.yaml"), nil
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
			// 값에 키·위치가 있어 원인 오류(내용 일부를 담을 수 있다)를 붙이지 않는다.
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
	if cfg.APIKey != "" {
		cfg.KeySource = SourceFile
		if fromData {
			cfg.KeySource = SourceConfigData
		}
	}
	if v := os.Getenv(APIKeyEnv); v != "" {
		cfg.APIKey, cfg.KeySource = v, SourceEnv
	}
	env := func(dst *string, name string) {
		if v := os.Getenv(name); v != "" {
			*dst = v
		}
	}
	env(&cfg.BaseURL, "WEATHER_CLI_BASE_URL")
	env(&cfg.Language, "WEATHER_CLI_LANGUAGE")
	env(&cfg.TemperatureUnit, "WEATHER_CLI_TEMPERATURE_UNIT")
	env(&cfg.WindSpeedUnit, "WEATHER_CLI_WIND_SPEED_UNIT")
	env(&cfg.PrecipitationUnit, "WEATHER_CLI_PRECIPITATION_UNIT")
	env(&cfg.Location.Name, "WEATHER_CLI_LOCATION_NAME")
	env(&cfg.Output.Format, "WEATHER_CLI_OUTPUT")
	fl := func(dst **float64, name string) {
		if v := os.Getenv(name); v != "" {
			if n, err := strconv.ParseFloat(v, 64); err == nil {
				*dst = &n
			}
		}
	}
	fl(&cfg.Location.Latitude, "WEATHER_CLI_LOCATION_LATITUDE")
	fl(&cfg.Location.Longitude, "WEATHER_CLI_LOCATION_LONGITUDE")
	if v := os.Getenv("WEATHER_CLI_TIMEOUT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Timeout = n
		}
	}
	if v := os.Getenv("WEATHER_CLI_AGENT_MODE"); v != "" {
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
	if cfg.Language == "" {
		cfg.Language = "ko"
	}
	return cfg, nil
}
