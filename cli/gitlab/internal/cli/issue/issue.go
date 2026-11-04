// @author Seok Kyun. Choi.
// @since 2026-07-11
package issue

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

// NewCommand returns the `issue` command with its list/view/create/update/
// close/reopen/comment/time/events subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "issue",
		Short: "GitLab 이슈를 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd(), newCloseCmd(), newReopenCmd(), newCommentCmd())
	cmd.AddCommand(timetrack.NewCommand(api.TimeTrackingIssue, "이슈 IID"))
	cmd.AddCommand(resourceevents.NewCommand(resourceevents.Fetchers{
		Labels:     api.ListIssueLabelEvents,
		States:     api.ListIssueStateEvents,
		Milestones: api.ListIssueMilestoneEvents,
	}, "이슈 IID"))

	return cmd
}

func parseIID(s string) (int, error) {
	iid, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("이슈 IID는 숫자여야 합니다: %s", s)
	}
	return iid, nil
}

// issueResult is the human/JSON/YAML view of a single issue.
// Description is only populated by `issue view` — list omits it to keep
// list output lean.
type issueResult struct {
	IID         int    `json:"iid" yaml:"iid"`
	Project     string `json:"project" yaml:"project"`
	Title       string `json:"title" yaml:"title"`
	State       string `json:"state" yaml:"state"`
	Author      string `json:"author" yaml:"author"`
	UpdatedAt   string `json:"updated_at" yaml:"updated_at"`
	URL         string `json:"url" yaml:"url"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// String renders issueResult for human-mode output (used via fmt's %v).
func (r issueResult) String() string {
	s := fmt.Sprintf(
		"IID:     #%d\nProject: %s\nTitle:   %s\nState:   %s\nAuthor:  %s\nURL:     %s",
		r.IID, r.Project, r.Title, r.State, r.Author, r.URL,
	)
	if r.Description != "" {
		s += fmt.Sprintf("\n\nDescription:\n%s", r.Description)
	}
	return s
}

func newIssueResult(i *gitlab.Issue, dateFormat string) issueResult {
	author := ""
	if i.Author != nil {
		author = i.Author.Username
	}
	updatedAt := ""
	if i.UpdatedAt != nil {
		updatedAt = i.UpdatedAt.Format(dateFormat)
	}

	return issueResult{
		IID:       i.IID,
		Project:   projectPathFromIssue(i),
		Title:     i.Title,
		State:     i.State,
		Author:    author,
		UpdatedAt: updatedAt,
		URL:       i.WebURL,
	}
}

// projectPathFromIssue extracts "group/project" from the issue's full
// reference (e.g. "group/project#42"), which GitLab always includes
// regardless of whether the issue was fetched by project or by group.
func projectPathFromIssue(i *gitlab.Issue) string {
	if i.References == nil {
		return ""
	}
	full := i.References.Full
	if idx := strings.LastIndex(full, "#"); idx > 0 {
		return full[:idx]
	}
	return full
}

// issueListResult is the human/JSON/YAML view of an issue list; it
// implements output.Tabler for human-mode table rendering.
type issueListResult []issueResult

func newIssueListResult(issues []*gitlab.Issue, dateFormat string) issueListResult {
	results := make(issueListResult, len(issues))
	for i, issue := range issues {
		results[i] = newIssueResult(issue, dateFormat)
	}
	return results
}

// Header implements output.Tabler.
func (l issueListResult) Header() []string {
	return []string{"IID", "PROJECT", "TITLE", "STATE", "AUTHOR", "UPDATED"}
}

// Rows implements output.Tabler.
func (l issueListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("#%d", r.IID), r.Project, r.Title, r.State, r.Author, r.UpdatedAt}
	}
	return rows
}
