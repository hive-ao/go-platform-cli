// @author Seok Kyun. Choi.
// @since 2026-07-12
package config

// Config is the top-level go-github-cli configuration, loaded from
// ~/.github-cli/config.yaml (or the path given via --config).
type Config struct {
	Default  Default             `mapstructure:"default"`
	Profiles map[string]*Profile `mapstructure:"profiles"`
	// Active is the connection profile selected for this run. After Load,
	// Default.Token/Host hold that profile's values (after the --token and
	// GITHUB_CLI_TOKEN overrides).
	Active string `mapstructure:"-"`
	Output Output `mapstructure:"output"`
	Repo   Repo   `mapstructure:"repo"`
	Agent  Agent  `mapstructure:"agent"`
}

// DefaultProfile is the profile used when none is selected, and the name
// under which a file without a profiles section (only default.token/host)
// is read.
const DefaultProfile = "default"

// Profile is one GitHub connection (account). A profile never inherits
// fields from default.* — an empty Host means github.com, not default.host.
type Profile struct {
	Token string `mapstructure:"token"`
	// Host is the GitHub Enterprise Server host (https://<host>/ or
	// https://<host>/api/v3/). Empty targets github.com.
	Host string `mapstructure:"host"`
}

// Default holds the GitHub connection settings shared by every command.
// Profile names the profile used when --profile and GITHUB_CLI_PROFILE are
// absent; Token/Host in the file are the profile "default". Timeout is not
// per profile.
type Default struct {
	Profile string `mapstructure:"profile"`
	Token   string `mapstructure:"token"`
	Host    string `mapstructure:"host"`
	Timeout int    `mapstructure:"timeout"`
}

// Output controls how command results are rendered.
type Output struct {
	Format     string `mapstructure:"format"`
	Color      bool   `mapstructure:"color"`
	Pager      bool   `mapstructure:"pager"`
	DateFormat string `mapstructure:"date_format"`
}

// Repo holds the default values used by `repo create`/`repo update`.
type Repo struct {
	DefaultOrg        string            `mapstructure:"default_org"`
	Visibility        string            `mapstructure:"visibility"`
	Webhooks          []Webhook         `mapstructure:"webhooks"`
	ProtectedBranches []ProtectedBranch `mapstructure:"protected_branches"`
	Secrets           []Secret          `mapstructure:"secrets"`
}

// Secret describes a GitHub Actions repository secret applied by `repo
// create`/`repo update`. Unlike Webhook/ProtectedBranch this is always
// overwritten — GitHub never returns a secret's plaintext value, so there is
// no existing value to compare against.
type Secret struct {
	Name  string `mapstructure:"name"`
	Value string `mapstructure:"value"`
}

// Webhook describes a GitHub repository webhook applied by `repo create`/
// `repo update`/`webhook apply`. Existing webhooks are matched by URL and
// left untouched.
type Webhook struct {
	URL         string   `mapstructure:"url"`
	Secret      string   `mapstructure:"secret"`
	ContentType string   `mapstructure:"content_type"`
	Events      []string `mapstructure:"events"`
}

// ProtectedBranch describes a branch protection rule applied by
// `repo create`/`repo update`. Existing protection is left untouched when
// it already matches the desired settings (idempotent reapply).
type ProtectedBranch struct {
	Name                   string `mapstructure:"name"`
	RequirePullRequest     bool   `mapstructure:"require_pull_request"`
	RequiredApprovingCount int    `mapstructure:"required_approving_count"`
	EnforceAdmins          bool   `mapstructure:"enforce_admins"`
	AllowForcePushes       bool   `mapstructure:"allow_force_pushes"`
	AllowDeletions         bool   `mapstructure:"allow_deletions"`
}

// Agent controls whether AI 에이전트 모드 is active. When Enabled, every
// command always emits JSON (see cliutil.WriteResult/PrintAgentError) and
// skips confirmation prompts/$EDITOR — this is not independently
// configurable, so Agent has no other fields.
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
