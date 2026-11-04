// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/xanzy/go-gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// NewCommand returns the `label` command with its list/view/create/update/
// delete subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "label",
		Short: "GitLab 라벨(프로젝트/그룹)을 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd(), newDeleteCmd())

	return cmd
}

// scope identifies whether a label subcommand targets a single project or a
// group — exactly one of Project/Group is non-empty.
type scope struct {
	Project string
	Group   string
}

// resolveScope reads --project (or GITLAB_CLI_PROJECT) first; if absent,
// falls back to --group (or config's project.default_group). Every label
// subcommand applies this branching — unlike mr/issue, a label can be
// created/read at either scope, not just listed.
func resolveScope(cfg *config.Config, flags *pflag.FlagSet) (scope, error) {
	if project, err := cliutil.ProjectPath(flags); err == nil {
		return scope{Project: project}, nil
	}
	group := cliutil.OverrideString(flags, "group", cfg.Project.DefaultGroup)
	if group == "" {
		return scope{}, fmt.Errorf("대상을 지정해야 합니다 (--project/GITLAB_CLI_PROJECT 또는 --group/config의 project.default_group)")
	}
	return scope{Group: group}, nil
}

// labelResult is the human/JSON/YAML view of a single label (project or
// group scope share the same shape).
type labelResult struct {
	Name                   string `json:"name" yaml:"name"`
	Color                  string `json:"color" yaml:"color"`
	Description            string `json:"description" yaml:"description"`
	Priority               int    `json:"priority" yaml:"priority"`
	OpenIssuesCount        int    `json:"open_issues_count" yaml:"open_issues_count"`
	ClosedIssuesCount      int    `json:"closed_issues_count" yaml:"closed_issues_count"`
	OpenMergeRequestsCount int    `json:"open_merge_requests_count" yaml:"open_merge_requests_count"`
}

// String renders labelResult for human-mode output (used via fmt's %v).
func (r labelResult) String() string {
	return fmt.Sprintf(
		"Name:          %s\nColor:         %s\nDescription:   %s\nPriority:      %d\nOpen Issues:   %d\nClosed Issues: %d\nOpen MRs:      %d",
		r.Name, r.Color, r.Description, r.Priority, r.OpenIssuesCount, r.ClosedIssuesCount, r.OpenMergeRequestsCount,
	)
}

func newLabelResultFromProject(l *gitlab.Label) labelResult {
	return labelResult{
		Name:                   l.Name,
		Color:                  l.Color,
		Description:            l.Description,
		Priority:               l.Priority,
		OpenIssuesCount:        l.OpenIssuesCount,
		ClosedIssuesCount:      l.ClosedIssuesCount,
		OpenMergeRequestsCount: l.OpenMergeRequestsCount,
	}
}

func newLabelResultFromGroup(l *gitlab.GroupLabel) labelResult {
	return labelResult{
		Name:                   l.Name,
		Color:                  l.Color,
		Description:            l.Description,
		Priority:               l.Priority,
		OpenIssuesCount:        l.OpenIssuesCount,
		ClosedIssuesCount:      l.ClosedIssuesCount,
		OpenMergeRequestsCount: l.OpenMergeRequestsCount,
	}
}

// labelListResult is the human/JSON/YAML view of a label list; it
// implements output.Tabler for human-mode table rendering.
type labelListResult []labelResult

func newLabelListResultFromProject(labels []*gitlab.Label) labelListResult {
	results := make(labelListResult, len(labels))
	for i, l := range labels {
		results[i] = newLabelResultFromProject(l)
	}
	return results
}

func newLabelListResultFromGroup(labels []*gitlab.GroupLabel) labelListResult {
	results := make(labelListResult, len(labels))
	for i, l := range labels {
		results[i] = newLabelResultFromGroup(l)
	}
	return results
}

// Header implements output.Tabler.
func (l labelListResult) Header() []string {
	return []string{"NAME", "COLOR", "DESCRIPTION", "PRIORITY"}
}

// Rows implements output.Tabler.
func (l labelListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.Name, r.Color, r.Description, fmt.Sprintf("%d", r.Priority)}
	}
	return rows
}
