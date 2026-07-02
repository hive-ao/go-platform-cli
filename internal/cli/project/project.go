// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/xanzy/go-gitlab"
)

// NewCommand returns the `project` command with its create/update subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "GitLab 프로젝트를 생성·수정한다",
	}

	cmd.AddCommand(newCreateCmd(), newUpdateCmd())

	return cmd
}

// registerCommonFlags registers the flags shared by `project create` and
// `project update` — GitLab Project API(EditProject)-level settings.
func registerCommonFlags(cmd *cobra.Command) {
	cmd.Flags().String("visibility", "", "private | internal | public")
	cmd.Flags().String("default-branch", "", "기본 브랜치명")
	cmd.Flags().Bool("wiki", false, "위키 활성화")
	cmd.Flags().Bool("issues", false, "이슈 활성화")
	cmd.Flags().Bool("merge-requests", false, "MR 활성화")
	cmd.Flags().Bool("remove-source-branch-after-merge", false, "병합 후 소스 브랜치 삭제")
	cmd.Flags().String("merge-method", "", "merge | rebase_merge | ff")
	cmd.Flags().Int("approvals-before-merge", 0, "MR 병합 전 최소 승인 수")
	cmd.Flags().Bool("pipeline-required", false, "파이프라인 성공 시에만 병합 허용")
	cmd.Flags().Bool("discussions-resolved-required", false, "모든 토론 해결 시에만 병합 허용")
}

// overrideString returns the flag value when explicitly set, otherwise base.
func overrideString(flags *pflag.FlagSet, name, base string) string {
	if flags.Changed(name) {
		v, _ := flags.GetString(name)
		return v
	}
	return base
}

// overrideBool returns the flag value when explicitly set, otherwise base.
func overrideBool(flags *pflag.FlagSet, name string, base bool) bool {
	if flags.Changed(name) {
		v, _ := flags.GetBool(name)
		return v
	}
	return base
}

// overrideInt returns the flag value when explicitly set, otherwise base.
func overrideInt(flags *pflag.FlagSet, name string, base int) int {
	if flags.Changed(name) {
		v, _ := flags.GetInt(name)
		return v
	}
	return base
}

// optionalString returns a pointer to the flag value only when explicitly
// set, so unset flags leave the existing GitLab value untouched on update.
func optionalString(flags *pflag.FlagSet, name string) *string {
	if !flags.Changed(name) {
		return nil
	}
	v, _ := flags.GetString(name)
	return &v
}

func optionalBool(flags *pflag.FlagSet, name string) *bool {
	if !flags.Changed(name) {
		return nil
	}
	v, _ := flags.GetBool(name)
	return &v
}

func optionalInt(flags *pflag.FlagSet, name string) *int {
	if !flags.Changed(name) {
		return nil
	}
	v, _ := flags.GetInt(name)
	return &v
}

// projectResult is the human/JSON/YAML view of a created or updated project.
type projectResult struct {
	Name          string `json:"name" yaml:"name"`
	Path          string `json:"path" yaml:"path"`
	URL           string `json:"url" yaml:"url"`
	Visibility    string `json:"visibility" yaml:"visibility"`
	DefaultBranch string `json:"default_branch" yaml:"default_branch"`
}

// String renders projectResult for human-mode output (used via fmt's %v).
func (r projectResult) String() string {
	return fmt.Sprintf(
		"Name:           %s\nPath:           %s\nURL:            %s\nVisibility:     %s\nDefault Branch: %s",
		r.Name, r.Path, r.URL, r.Visibility, r.DefaultBranch,
	)
}

func newProjectResult(p *gitlab.Project) projectResult {
	return projectResult{
		Name:          p.Name,
		Path:          p.PathWithNamespace,
		URL:           p.WebURL,
		Visibility:    string(p.Visibility),
		DefaultBranch: p.DefaultBranch,
	}
}
