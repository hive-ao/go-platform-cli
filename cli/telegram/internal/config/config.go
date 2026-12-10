// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

// Config는 telegram-cli 설정이다. ~/.telegram-cli/config.yaml(또는 --config, 또는
// TELEGRAM_CLI_CONFIG_DATA의 YAML)에서 읽는다.
type Config struct {
	Default  Default             `mapstructure:"default"`
	Profiles map[string]*Profile `mapstructure:"profiles"`
	// Active는 이번 실행에서 고른 프로필 이름이다. Load 뒤 Default.BotToken·APIID·APIHash·Session은
	// 그 프로필의 값(환경변수·플래그로 덮은 뒤)이다.
	Active string `mapstructure:"-"`
	Output Output `mapstructure:"output"`
	Agent  Agent  `mapstructure:"agent"`
}

// DefaultProfile은 프로필을 고르지 않았을 때의 이름이다. profiles 없이 default.* 에 적은 값이 이 프로필이다.
const DefaultProfile = "default"

// Profile은 텔레그램 연결 하나다. 봇 토큰(봇 API)과 api id·api hash·세션(계정 API)을 함께 둘 수 있다.
// 프로필은 default.* 값을 물려받지 않는다 — 계정끼리 값이 섞이지 않게.
type Profile struct {
	BotToken string `mapstructure:"bot_token"`
	APIID    int    `mapstructure:"api_id"`
	APIHash  string `mapstructure:"api_hash"`
	Session  string `mapstructure:"session"`
}

// Default는 모든 명령이 쓰는 연결 설정이다. Timeout은 프로필과 무관한 전역 값이다.
type Default struct {
	Profile  string `mapstructure:"profile"`
	BotToken string `mapstructure:"bot_token"`
	APIID    int    `mapstructure:"api_id"`
	APIHash  string `mapstructure:"api_hash"`
	Session  string `mapstructure:"session"`
	// BaseURL은 봇 API 서버 주소다(자체 호스팅 서버용). 비면 https://api.telegram.org.
	BaseURL string `mapstructure:"base_url"`
	Timeout int    `mapstructure:"timeout"`
}

// Output은 결과 출력 방식이다.
type Output struct {
	Format string `mapstructure:"format"`
	Color  bool   `mapstructure:"color"`
}

// Agent는 AI 에이전트 모드(항상 JSON, 프롬프트 없음)다.
type Agent struct {
	Enabled bool `mapstructure:"enabled"`
}

func defaultConfig() *Config {
	return &Config{
		Default: Default{Timeout: 30},
		Output:  Output{Format: "human", Color: true},
	}
}
