// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/resourceevents"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/timetrack"
)

// NewCommand returns the `mr` command with its list/view/create/update/
// close/delete/time/events subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mr",
		Short: "GitLab Merge Request를 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newDiffCmd(), newCreateCmd(), newUpdateCmd(), newCloseCmd(), newReopenCmd(), newApproveCmd(), newMergeCmd(), newDeleteCmd())
	cmd.AddCommand(timetrack.NewCommand(api.TimeTrackingMergeRequest, "MR IID"))
	cmd.AddCommand(resourceevents.NewCommand(resourceevents.Fetchers{
		Labels:     api.ListMergeRequestLabelEvents,
		States:     api.ListMergeRequestStateEvents,
		Milestones: api.ListMergeRequestMilestoneEvents,
	}, "MR IID"))

	return cmd
}

func parseIID(s string) (int, error) {
	iid, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("MR IID는 숫자여야 합니다: %s", s)
	}
	return iid, nil
}

// mrResult is the human/JSON/YAML view of a single merge request.
// Description is only populated by `mr view` — list omits it to keep list
// output lean.
type mrResult struct {
	IID          int    `json:"iid" yaml:"iid"`
	Project      string `json:"project" yaml:"project"`
	Title        string `json:"title" yaml:"title"`
	State        string `json:"state" yaml:"state"`
	Author       string `json:"author" yaml:"author"`
	SourceBranch string `json:"source_branch" yaml:"source_branch"`
	TargetBranch string `json:"target_branch" yaml:"target_branch"`
	UpdatedAt    string `json:"updated_at" yaml:"updated_at"`
	URL          string `json:"url" yaml:"url"`
	Description  string `json:"description,omitempty" yaml:"description,omitempty"`
}

// String renders mrResult for human-mode output (used via fmt's %v).
func (r mrResult) String() string {
	s := fmt.Sprintf(
		"IID:     !%d\nProject: %s\nTitle:   %s\nState:   %s\nAuthor:  %s\nBranch:  %s -> %s\nURL:     %s",
		r.IID, r.Project, r.Title, r.State, r.Author, r.SourceBranch, r.TargetBranch, r.URL,
	)
	if r.Description != "" {
		s += fmt.Sprintf("\n\nDescription:\n%s", r.Description)
	}
	return s
}

func newMRResult(m *gitlab.MergeRequest, dateFormat string) mrResult {
	author := ""
	if m.Author != nil {
		author = m.Author.Username
	}
	updatedAt := ""
	if m.UpdatedAt != nil {
		updatedAt = m.UpdatedAt.Format(dateFormat)
	}

	return mrResult{
		IID:          m.IID,
		Project:      projectPathFromMR(m),
		Title:        m.Title,
		State:        m.State,
		Author:       author,
		SourceBranch: m.SourceBranch,
		TargetBranch: m.TargetBranch,
		UpdatedAt:    updatedAt,
		URL:          m.WebURL,
	}
}

// projectPathFromMR extracts "group/project" from the MR's full reference
// (e.g. "group/project!42"), which GitLab always includes regardless of
// whether the MR was fetched by project or by group.
func projectPathFromMR(m *gitlab.MergeRequest) string {
	if m.References == nil {
		return ""
	}
	full := m.References.Full
	if idx := strings.LastIndex(full, "!"); idx > 0 {
		return full[:idx]
	}
	return full
}

// mrListResult is the human/JSON/YAML view of a merge request list; it
// implements output.Tabler for human-mode table rendering.
type mrListResult []mrResult

func newMRListResult(mrs []*gitlab.MergeRequest, dateFormat string) mrListResult {
	results := make(mrListResult, len(mrs))
	for i, m := range mrs {
		results[i] = newMRResult(m, dateFormat)
	}
	return results
}

// Header implements output.Tabler.
func (l mrListResult) Header() []string {
	return []string{"IID", "PROJECT", "TITLE", "STATE", "AUTHOR", "UPDATED"}
}

// Rows implements output.Tabler.
func (l mrListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("!%d", r.IID), r.Project, r.Title, r.State, r.Author, r.UpdatedAt}
	}
	return rows
}
