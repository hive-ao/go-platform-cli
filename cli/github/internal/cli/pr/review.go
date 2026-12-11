// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"fmt"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// newReviewCmd returns the `pr review` command with its list/create
// subcommands — inline diff comments, as opposed to `pr comment`'s
// conversation comments (see docs/design.md). There is no `pr review
// resolve` — GitHub only supports resolving review threads via GraphQL,
// which pkg/github (a REST client) does not wrap.
func newReviewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "review",
		Short: "GitHub PR 인라인 코드리뷰 댓글을 조회·생성·삭제한다",
	}

	cmd.AddCommand(newReviewListCmd(), newReviewCreateCmd(), newReviewDeleteCmd())

	return cmd
}

// reviewCommentResult is the human/JSON/YAML view of a single inline diff
// comment.
type reviewCommentResult struct {
	ID        int64  `json:"id" yaml:"id"`
	Path      string `json:"path" yaml:"path"`
	Line      int    `json:"line" yaml:"line"`
	Author    string `json:"author" yaml:"author"`
	Body      string `json:"body" yaml:"body"`
	CreatedAt string `json:"created_at" yaml:"created_at"`
}

func newReviewCommentResult(c *github.PullRequestComment, dateFormat string) reviewCommentResult {
	createdAt := ""
	if c.CreatedAt != nil {
		createdAt = c.GetCreatedAt().Format(dateFormat)
	}

	return reviewCommentResult{
		ID:        c.GetID(),
		Path:      c.GetPath(),
		Line:      c.GetLine(),
		Author:    c.GetUser().GetLogin(),
		Body:      c.GetBody(),
		CreatedAt: createdAt,
	}
}

// reviewCommentListResult is the human/JSON/YAML view of an inline diff
// comment list; it implements output.Tabler for human-mode table rendering.
type reviewCommentListResult []reviewCommentResult

func newReviewCommentListResult(comments []*github.PullRequestComment, dateFormat string) reviewCommentListResult {
	results := make(reviewCommentListResult, len(comments))
	for i, c := range comments {
		results[i] = newReviewCommentResult(c, dateFormat)
	}
	return results
}

// Header implements output.Tabler.
func (l reviewCommentListResult) Header() []string {
	return []string{"ID", "PATH", "LINE", "AUTHOR", "BODY"}
}

// Rows implements output.Tabler.
func (l reviewCommentListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{fmt.Sprintf("%d", r.ID), r.Path, fmt.Sprintf("%d", r.Line), r.Author, summarize(r.Body)}
	}
	return rows
}

// reviewResult is the human/JSON/YAML view of a submitted review.
type reviewResult struct {
	ID     int64  `json:"id" yaml:"id"`
	State  string `json:"state" yaml:"state"`
	Author string `json:"author" yaml:"author"`
	Body   string `json:"body" yaml:"body"`
}

// String renders reviewResult for human-mode output (used via fmt's %v).
func (r reviewResult) String() string {
	return fmt.Sprintf("ID:      %d\nState:   %s\nAuthor:  %s\n\n%s", r.ID, r.State, r.Author, r.Body)
}

func newReviewResult(r *github.PullRequestReview) reviewResult {
	return reviewResult{
		ID:     r.GetID(),
		State:  r.GetState(),
		Author: r.GetUser().GetLogin(),
		Body:   r.GetBody(),
	}
}
