// @author Seok Kyun. Choi.
// @since 2026-07-12
package config

// Config is the top-level go-github-cli configuration, loaded from
// ~/.github-cli/config.yaml (or the path given via --config).
type Config struct {
	Default Default `mapstructure:"default"`
	Output  Output  `mapstructure:"output"`
	Repo    Repo    `mapstructure:"repo"`
	Agent   Agent   `mapstructure:"agent"`
}

// Default holds the GitHub connection settings shared by every command.
// There is no Host field — this CLI targets public github.com only.
type Default struct {
	Token   string `mapstructure:"token"`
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
