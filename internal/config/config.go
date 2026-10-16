// @author Seok Kyun. Choi.
// @since 2026-08-23
package config

// Config is the top-level go-slack-cli configuration, loaded from
// ~/.slack-cli/config.yaml (or the path given via --config).
type Config struct {
	Default  Default             `mapstructure:"default"`
	Profiles map[string]*Profile `mapstructure:"profiles"`
	// Active is the connection profile selected for this run. After Load,
	// Default.BotToken holds that profile's token (after --bot-token and
	// SLACK_CLI_BOT_TOKEN overrides).
	Active string `mapstructure:"-"`
	Output Output `mapstructure:"output"`
	Agent  Agent  `mapstructure:"agent"`
}

// DefaultProfile is the profile used when none is selected, and the name
// under which a file without a profiles section (only default.bot_token)
// is read.
const DefaultProfile = "default"

// Profile is one Slack workspace connection. A profile never inherits
// default.bot_token, so tokens of different workspaces are never mixed.
type Profile struct {
	BotToken string `mapstructure:"bot_token"`
}

// Default holds the Slack connection settings shared by every command.
// Profile names the profile used when --profile and SLACK_CLI_PROFILE are
// absent; BotToken in the file is the profile "default". Timeout is global
// and not part of any profile.
type Default struct {
	Profile  string `mapstructure:"profile"`
	BotToken string `mapstructure:"bot_token"`
	Timeout  int    `mapstructure:"timeout"`
}

// Output controls how command results are rendered.
type Output struct {
	Format     string `mapstructure:"format"`
	Color      bool   `mapstructure:"color"`
	Pager      bool   `mapstructure:"pager"`
	DateFormat string `mapstructure:"date_format"`
}

// Agent controls whether AI 에이전트 모드 is active. When Enabled, every
// command always emits JSON (see cliutil.WriteResult/PrintAgentError) and
// skips confirmation prompts — this is not independently configurable, so
// Agent has no other fields.
type Agent struct {
	Enabled bool `mapstructure:"enabled"`
}

func defaultConfig() *Config {
	return &Config{
		Default: Default{Timeout: 30},
		Output: Output{
			Format:     "human",
			Color:      true,
			Pager:      true,
			DateFormat: "2006-01-02 15:04",
		},
	}
}
