// @author Seok Kyun. Choi.
// @since 2026-07-12
package issue

import (
	"fmt"
	"strconv"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// NewCommand returns the `issue` command with its list/view/create/update/
// close/reopen/comment subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "issue",
		Short: "GitHub 이슈를 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd(), newCloseCmd(), newReopenCmd(), newCommentCmd())

	return cmd
}

func parseNumber(label, s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s는 숫자여야 합니다: %s", label, s)
	}
	return n, nil
}

// issueResult is the human/JSON/YAML view of a single issue.
// Body is only populated by `issue view` — list omits it to keep list
// output lean.
type issueResult struct {
	Number    int    `json:"number" yaml:"number"`
	Repo      string `json:"repo" yaml:"repo"`
	Title     string `json:"title" yaml:"title"`
	State     string `json:"state" yaml:"state"`
	Author    string `json:"author" yaml:"author"`
	UpdatedAt string `json:"updated_at" yaml:"updated_at"`
	URL       string `json:"url" yaml:"url"`
	Body      string `json:"body,omitempty" yaml:"body,omitempty"`
}

// String renders issueResult for human-mode output (used via fmt's %v).
func (r issueResult) String() string {
	s := fmt.Sprintf(
		"Number:  #%d\nRepo:    %s\nTitle:   %s\nState:   %s\nAuthor:  %s\nURL:     %s",
		r.Number, r.Repo, r.Title, r.State, r.Author, r.URL,
	)
	if r.Body != "" {
		s += fmt.Sprintf("\n\nBody:\n%s", r.Body)
	}
	return s
}

func newIssueResult(i *github.Issue, repo, dateFormat string) issueResult {
	updatedAt := ""
	if i.UpdatedAt != nil {
		updatedAt = i.GetUpdatedAt().Format(dateFormat)
	}

	return issueResult{
		Number:    i.GetNumber(),
		Repo:      repo,
		Title:     i.GetTitle(),
		State:     i.GetState(),
		Author:    i.GetUser().GetLogin(),
		UpdatedAt: updatedAt,
		URL:       i.GetHTMLURL(),
	}
}

// issueListResult is the human/JSON/YAML view of an issue list; it
// implements output.Tabler for human-mode table rendering.
type issueListResult []issueResult

func newIssueListResult(issues []*github.Issue, repo, dateFormat string) issueListResult {
	results := make(issueListResult, len(issues))
	for i, iss := range issues {
		results[i] = newIssueResult(iss, repo, dateFormat)
	}
	return results
}

// Header implements output.Tabler.
func (l issueListResult) Header() []string {
	return []string{"NUMBER", "TITLE", "STATE", "AUTHOR", "UPDATED"}
}

// Rows implements output.Tabler.
func (l issueListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("#%d", r.Number), r.Title, r.State, r.Author, r.UpdatedAt}
	}
	return rows
}
