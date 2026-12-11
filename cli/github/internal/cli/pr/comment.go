// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"
)

// newCommentCmd returns the `pr comment` command with its list/create/update
// subcommands. GitHub treats these as the pull request's issue-style
// conversation comments — a separate command tree from `pr review`, which
// covers inline diff comments (see docs/design.md).
func newCommentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "GitHub PR 대화형 댓글을 조회·생성·수정·삭제한다",
	}

	cmd.AddCommand(newCommentListCmd(), newCommentCreateCmd(), newCommentUpdateCmd(), newCommentDeleteCmd())

	return cmd
}

func parseCommentID(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("댓글 ID는 숫자여야 합니다: %s", s)
	}
	return id, nil
}

// commentResult is the human/JSON/YAML view of a single PR conversation
// comment.
type commentResult struct {
	ID        int64  `json:"id" yaml:"id"`
	Author    string `json:"author" yaml:"author"`
	Body      string `json:"body" yaml:"body"`
	CreatedAt string `json:"created_at" yaml:"created_at"`
}

// String renders commentResult for human-mode output (used via fmt's %v).
func (r commentResult) String() string {
	return fmt.Sprintf("ID:      %d\nAuthor:  %s\nCreated: %s\n\n%s", r.ID, r.Author, r.CreatedAt, r.Body)
}

func newCommentResult(c *github.IssueComment, dateFormat string) commentResult {
	createdAt := ""
	if c.CreatedAt != nil {
		createdAt = c.GetCreatedAt().Format(dateFormat)
	}

	return commentResult{
		ID:        c.GetID(),
		Author:    c.GetUser().GetLogin(),
		Body:      c.GetBody(),
		CreatedAt: createdAt,
	}
}

// commentListResult is the human/JSON/YAML view of a comment list; it
// implements output.Tabler for human-mode table rendering.
type commentListResult []commentResult

func newCommentListResult(comments []*github.IssueComment, dateFormat string) commentListResult {
	results := make(commentListResult, len(comments))
	for i, c := range comments {
		results[i] = newCommentResult(c, dateFormat)
	}
	return results
}

// Header implements output.Tabler.
func (l commentListResult) Header() []string {
	return []string{"ID", "AUTHOR", "CREATED", "BODY"}
}

// Rows implements output.Tabler.
func (l commentListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{strconv.FormatInt(r.ID, 10), r.Author, r.CreatedAt, summarize(r.Body)}
	}
	return rows
}

// summarize collapses a comment body to a single table-friendly line.
func summarize(body string) string {
	line := strings.Join(strings.Fields(body), " ")
	const maxLen = 60
	if len(line) > maxLen {
		return line[:maxLen] + "..."
	}
	return line
}
