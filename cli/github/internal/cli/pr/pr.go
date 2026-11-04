// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"fmt"
	"strconv"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// NewCommand returns the `pr` command with its list/view/create/update/
// close/reopen/merge/comment/review subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pr",
		Short: "GitHub Pull Request를 조회·생성·수정한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCreateCmd(), newUpdateCmd(), newCloseCmd(), newReopenCmd(), newMergeCmd(), newDiffCmd(), newCommentCmd(), newReviewCmd())

	return cmd
}

func parseNumber(label, s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s는 숫자여야 합니다: %s", label, s)
	}
	return n, nil
}

// prResult is the human/JSON/YAML view of a single pull request.
// Body is only populated by `pr view` — list omits it to keep list output
// lean.
type prResult struct {
	Number    int    `json:"number" yaml:"number"`
	Repo      string `json:"repo" yaml:"repo"`
	Title     string `json:"title" yaml:"title"`
	State     string `json:"state" yaml:"state"`
	Draft     bool   `json:"draft" yaml:"draft"`
	Head      string `json:"head" yaml:"head"`
	Base      string `json:"base" yaml:"base"`
	Author    string `json:"author" yaml:"author"`
	UpdatedAt string `json:"updated_at" yaml:"updated_at"`
	URL       string `json:"url" yaml:"url"`
	Body      string `json:"body,omitempty" yaml:"body,omitempty"`
}

// String renders prResult for human-mode output (used via fmt's %v).
func (r prResult) String() string {
	s := fmt.Sprintf(
		"Number:  #%d\nRepo:    %s\nTitle:   %s\nState:   %s\nDraft:   %t\nHead:    %s\nBase:    %s\nAuthor:  %s\nURL:     %s",
		r.Number, r.Repo, r.Title, r.State, r.Draft, r.Head, r.Base, r.Author, r.URL,
	)
	if r.Body != "" {
		s += fmt.Sprintf("\n\nBody:\n%s", r.Body)
	}
	return s
}

func newPRResult(p *github.PullRequest, repo, dateFormat string) prResult {
	updatedAt := ""
	if p.UpdatedAt != nil {
		updatedAt = p.GetUpdatedAt().Format(dateFormat)
	}

	return prResult{
		Number:    p.GetNumber(),
		Repo:      repo,
		Title:     p.GetTitle(),
		State:     p.GetState(),
		Draft:     p.GetDraft(),
		Head:      p.GetHead().GetRef(),
		Base:      p.GetBase().GetRef(),
		Author:    p.GetUser().GetLogin(),
		UpdatedAt: updatedAt,
		URL:       p.GetHTMLURL(),
	}
}

// prListResult is the human/JSON/YAML view of a pull request list; it
// implements output.Tabler for human-mode table rendering.
type prListResult []prResult

func newPRListResult(prs []*github.PullRequest, repo, dateFormat string) prListResult {
	results := make(prListResult, len(prs))
	for i, p := range prs {
		results[i] = newPRResult(p, repo, dateFormat)
	}
	return results
}

// Header implements output.Tabler.
func (l prListResult) Header() []string {
	return []string{"NUMBER", "TITLE", "STATE", "HEAD", "BASE", "AUTHOR", "UPDATED"}
}

// Rows implements output.Tabler.
func (l prListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("#%d", r.Number), r.Title, r.State, r.Head, r.Base, r.Author, r.UpdatedAt}
	}
	return rows
}
