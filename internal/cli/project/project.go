// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"
)

// NewCommand returns the `project` command with its list/view/create/
// update subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "GitLab 프로젝트를 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd())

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

// projectListResult is the human/JSON/YAML view of a project list; it
// implements output.Tabler for human-mode table rendering.
type projectListResult []projectResult

func newProjectListResult(projects []*gitlab.Project) projectListResult {
	results := make(projectListResult, len(projects))
	for i, p := range projects {
		results[i] = newProjectResult(p)
	}
	return results
}

// Header implements output.Tabler.
func (l projectListResult) Header() []string {
	return []string{"NAME", "PATH", "VISIBILITY", "URL"}
}

// Rows implements output.Tabler.
func (l projectListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, r.Path, r.Visibility, r.URL}
	}
	return rows
}
