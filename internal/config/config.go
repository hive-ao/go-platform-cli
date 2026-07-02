// @author Seok Kyun. Choi.
// @since 2026-07-02
package config

// Config is the top-level go-gitlab-cli configuration, loaded from
// ~/.gitlab-cli/config.yaml (or the path given via --config).
type Config struct {
	Default Default `mapstructure:"default"`
	Output  Output  `mapstructure:"output"`
	Project Project `mapstructure:"project"`
	Agent   Agent   `mapstructure:"agent"`
}

// Default holds the GitLab connection settings shared by every command.
type Default struct {
	Host    string `mapstructure:"host"`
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

// Project holds the default values used by `project create`/`project update`.
type Project struct {
	DefaultGroup         string          `mapstructure:"default_group"`
	Visibility           string          `mapstructure:"visibility"`
	DefaultBranch        string          `mapstructure:"default_branch"`
	InitializeWithReadme bool            `mapstructure:"initialize_with_readme"`
	Settings             ProjectSettings `mapstructure:"settings"`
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

// Agent controls AI 에이전트 모드 behavior.
type Agent struct {
	Enabled         bool   `mapstructure:"enabled"`
	OutputFormat    string `mapstructure:"output_format"`
	SuppressPrompts bool   `mapstructure:"suppress_prompts"`
	ExitOnError     bool   `mapstructure:"exit_on_error"`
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
		Agent: Agent{
			OutputFormat:    "json",
			SuppressPrompts: true,
			ExitOnError:     true,
		},
	}
}
