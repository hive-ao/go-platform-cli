// @author Seok Kyun. Choi.
// @since 2026-10-17
package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

func newTestFlags() *pflag.FlagSet {
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("profile", "", "")
	fs.String("bot-token", "", "")
	fs.Bool("json", false, "")
	fs.Bool("yaml", false, "")
	fs.Bool("agent", false, "")
	return fs
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// load clears SLACK_CLI_PROFILE/SLACK_CLI_BOT_TOKEN, applies env, then
// loads content with the given flags.
func load(t *testing.T, content string, env, set map[string]string) (*Config, error) {
	t.Helper()
	for _, k := range []string{"SLACK_CLI_PROFILE", "SLACK_CLI_BOT_TOKEN"} {
		t.Setenv(k, env[k])
	}
	flags := newTestFlags()
	_ = flags.Set("config", writeConfig(t, content))
	for k, v := range set {
		_ = flags.Set(k, v)
	}
	return Load(flags)
}

const legacyYAML = `default:
  bot_token: xoxb-legacy
  timeout: 15
`

const profilesYAML = `default:
  profile: work
  bot_token: xoxb-legacy
  timeout: 15
profiles:
  work:
    bot_token: xoxb-work
  home:
    bot_token: ""
`

func TestLoad_LegacyFileIsProfileDefault(t *testing.T) {
	cfg, err := load(t, legacyYAML, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active != DefaultProfile || cfg.Default.BotToken != "xoxb-legacy" || cfg.Default.Timeout != 15 {
		t.Errorf("legacy 파일 해석이 달라짐: Active=%q %+v", cfg.Active, cfg.Default)
	}
}

func TestLoad_ProfileSelectionOrder(t *testing.T) {
	tests := []struct {
		name, env, flag, wantName, wantToken string
	}{
		{name: "default.profile", wantName: "work", wantToken: "xoxb-work"},
		{name: "환경변수가 default.profile을 덮음", env: "default", wantName: "default", wantToken: "xoxb-legacy"},
		{name: "플래그가 환경변수를 덮음", env: "default", flag: "work", wantName: "work", wantToken: "xoxb-work"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := map[string]string{}
			if tt.flag != "" {
				set["profile"] = tt.flag
			}
			cfg, err := load(t, profilesYAML, map[string]string{"SLACK_CLI_PROFILE": tt.env}, set)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Active != tt.wantName || cfg.Default.BotToken != tt.wantToken {
				t.Errorf("Active=%q BotToken=%q", cfg.Active, cfg.Default.BotToken)
			}
		})
	}
}

func TestLoad_ProfileDoesNotInheritDefaultToken(t *testing.T) {
	cfg, err := load(t, profilesYAML, nil, map[string]string{"profile": "home"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.BotToken != "" {
		t.Errorf("프로필이 default.bot_token을 물려받음: %q", cfg.Default.BotToken)
	}
	if cfg.Default.Timeout != 15 {
		t.Errorf("timeout은 전역이어야 함: %d", cfg.Default.Timeout)
	}
}

func TestLoad_BotTokenOverridesSelectedProfile(t *testing.T) {
	cfg, err := load(t, profilesYAML, map[string]string{"SLACK_CLI_BOT_TOKEN": "xoxb-env"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.BotToken != "xoxb-env" {
		t.Errorf("env가 프로필 값을 덮지 못함: %q", cfg.Default.BotToken)
	}
	cfg, err = load(t, profilesYAML, map[string]string{"SLACK_CLI_BOT_TOKEN": "xoxb-env"}, map[string]string{"bot-token": "xoxb-flag"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Default.BotToken != "xoxb-flag" {
		t.Errorf("플래그가 env를 덮지 못함: %q", cfg.Default.BotToken)
	}
}

func TestLoad_UnknownProfile(t *testing.T) {
	_, err := load(t, profilesYAML, nil, map[string]string{"profile": "nope"})
	var pe *ProfileError
	if !errors.As(err, &pe) || pe.Name != "nope" || len(pe.Available) != 2 {
		t.Fatalf("err = %v", err)
	}
	if _, err := load(t, legacyYAML, map[string]string{"SLACK_CLI_PROFILE": "nope"}, nil); !errors.As(err, &pe) {
		t.Errorf("legacy 파일에서 err = %v, want *ProfileError", err)
	}
}

func TestProfiles(t *testing.T) {
	t.Setenv("SLACK_CLI_PROFILE", "")
	flags := newTestFlags()
	_ = flags.Set("config", writeConfig(t, profilesYAML))
	names, byName, active, err := Profiles(flags)
	if err != nil {
		t.Fatal(err)
	}
	// default.bot_token이 있으면 profiles에 default가 없어도 default 프로필로 나온다.
	if len(names) != 3 || names[0] != "default" || names[1] != "home" || names[2] != "work" || active != "work" {
		t.Errorf("names=%v active=%q", names, active)
	}
	if byName["default"].BotToken != "xoxb-legacy" {
		t.Errorf("byName = %+v", byName)
	}
}

func TestSaveDefault(t *testing.T) {
	tests := []struct {
		name, content, profile string
		want                   map[string]any
	}{
		{
			name: "default 프로필은 default.bot_token에 쓴다", content: legacyYAML, profile: DefaultProfile,
			want: map[string]any{"default": map[string]any{"bot_token": "xoxb-new", "timeout": 15}},
		},
		{
			name: "다른 프로필은 profiles.<이름>에 쓰고 default는 그대로", content: legacyYAML, profile: "work",
			want: map[string]any{
				"default":  map[string]any{"bot_token": "xoxb-legacy", "timeout": 15},
				"profiles": map[string]any{"work": map[string]any{"bot_token": "xoxb-new"}},
			},
		},
		{
			name: "profiles.default가 있으면 그 항목에 쓴다", content: "profiles:\n  default:\n    bot_token: old\n", profile: DefaultProfile,
			want: map[string]any{
				"default":  map[string]any{"timeout": 30},
				"profiles": map[string]any{"default": map[string]any{"bot_token": "xoxb-new"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, tt.content)
			if err := SaveDefault(path, tt.profile, "xoxb-new"); err != nil {
				t.Fatal(err)
			}
			data, _ := os.ReadFile(path)
			var got, want map[string]any
			_ = yaml.Unmarshal(data, &got)
			wantData, _ := yaml.Marshal(tt.want)
			_ = yaml.Unmarshal(wantData, &want)
			gotData, _ := yaml.Marshal(got)
			if string(gotData) != string(wantData) {
				t.Errorf("got:\n%s\nwant:\n%s", gotData, wantData)
			}
		})
	}
}
