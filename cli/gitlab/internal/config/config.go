// @author Seok Kyun. Choi.
// @since 2026-07-02
package config

// Config is the top-level go-gitlab-cli configuration, loaded from
// ~/.gitlab-cli/config.yaml (or the path given via --config).
type Config struct {
	Default  Default             `mapstructure:"default"`
	Profiles map[string]*Profile `mapstructure:"profiles"`
	// Active is the profile name selected for this run. Default.Host and
	// Default.Token hold that profile's values after flag/env overrides.
	Active  string  `mapstructure:"-"`
	Output  Output  `mapstructure:"output"`
	Project Project `mapstructure:"project"`
	Agent   Agent   `mapstructure:"agent"`
}

// DefaultProfile is the profile used when none is selected, and the name
// under which a legacy file with only default.host/default.token is read.
const DefaultProfile = "default"

// Default holds the GitLab connection settings shared by every command.
// Profile names the profile used when --profile and GITLAB_CLI_PROFILE are
// absent. Host/Token are the legacy single-host values (profile "default")
// in the file; after Load they hold the selected profile's values.
type Default struct {
	Profile string `mapstructure:"profile"`
	Host    string `mapstructure:"host"`
	Token   string `mapstructure:"token"`
	Timeout int    `mapstructure:"timeout"`
}

// Profile is one GitLab connection (host + personal access token).
type Profile struct {
	Host  string `mapstructure:"host"`
	Token string `mapstructure:"token"`
}

// Output controls how command results are rendered.
type Output struct {
	Format     string `mapstructure:"format"`
	Color      bool   `mapstructure:"color"`
	Pager      bool   `mapstructure:"pager"`
	DateFormat string `mapstructure:"date_format"`
}

// Project holds the default values used by `project create`/`project update`.
type Project struct {
	DefaultGroup         string            `mapstructure:"default_group"`
	Visibility           string            `mapstructure:"visibility"`
	DefaultBranch        string            `mapstructure:"default_branch"`
	InitializeWithReadme bool              `mapstructure:"initialize_with_readme"`
	Settings             ProjectSettings   `mapstructure:"settings"`
	ProtectedBranches    []ProtectedBranch `mapstructure:"protected_branches"`
	Webhooks             []Webhook         `mapstructure:"webhooks"`
	Variables            []Variable        `mapstructure:"variables"`
}

// Variable describes a GitLab project CI/CD variable applied by `project
// create`/`project update`. Matched by Key; existing variables whose value
// and flags already match are left untouched. VariableType is one of
// env_var (default, empty string) or file.
type Variable struct {
	Key          string `mapstructure:"key"`
	Value        string `mapstructure:"value"`
	Protected    bool   `mapstructure:"protected"`
	Masked       bool   `mapstructure:"masked"`
	VariableType string `mapstructure:"variable_type"`
}

// ProtectedBranch describes a branch protection rule applied by
// `project create`/`project update`. Push/Merge are one of
// no_one|developer|maintainer|owner.
type ProtectedBranch struct {
	Name           string `mapstructure:"name"`
	Push           string `mapstructure:"push"`
	Merge          string `mapstructure:"merge"`
	AllowForcePush bool   `mapstructure:"allow_force_push"`
}

// Webhook describes a GitLab project webhook applied by `project create`/
// `project update`. Existing webhooks are matched by URL and left untouched.
type Webhook struct {
	URL                    string        `mapstructure:"url"`
	SecretToken            string        `mapstructure:"secret_token"`
	SSLVerify              bool          `mapstructure:"ssl_verify"`
	PushEventsBranchFilter string        `mapstructure:"push_events_branch_filter"`
	Events                 WebhookEvents `mapstructure:"events"`
}

// WebhookEvents lists the event types that trigger a Webhook. YAML keys
// follow the GitLab UI naming; go-gitlab v0.108.0 does not support
// feature_flag, milestone, or emoji events.
type WebhookEvents struct {
	Push                  bool `mapstructure:"push"`
	TagPush               bool `mapstructure:"tag_push"`
	Comments              bool `mapstructure:"comments"`
	ConfidentialComments  bool `mapstructure:"confidential_comments"`
	WorkItems             bool `mapstructure:"work_items"`
	ConfidentialWorkItems bool `mapstructure:"confidential_work_items"`
	MergeRequests         bool `mapstructure:"merge_requests"`
	Job                   bool `mapstructure:"job"`
	Pipeline              bool `mapstructure:"pipeline"`
	WikiPage              bool `mapstructure:"wiki_page"`
	Deployment            bool `mapstructure:"deployment"`
	Releases              bool `mapstructure:"releases"`
	ResourceAccessToken   bool `mapstructure:"resource_access_token"`
}

// ProjectSettings maps to GitLab Project API(EditProject)-level fields.
type ProjectSettings struct {
	Wiki                                   bool   `mapstructure:"wiki"`
	Issues                                 bool   `mapstructure:"issues"`
	MergeRequests                          bool   `mapstructure:"merge_requests"`
	RemoveSourceBranchAfterMerge           bool   `mapstructure:"remove_source_branch_after_merge"`
	MergeMethod                            string `mapstructure:"merge_method"`
	ApprovalsBeforeMerge                   int    `mapstructure:"approvals_before_merge"`
	OnlyAllowMergeIfPipelineSucceeds       bool   `mapstructure:"only_allow_merge_if_pipeline_succeeds"`
	OnlyAllowMergeIfAllDiscussionsResolved bool   `mapstructure:"only_allow_merge_if_all_discussions_resolved"`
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
