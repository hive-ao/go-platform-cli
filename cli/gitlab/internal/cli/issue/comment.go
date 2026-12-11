// @author Seok Kyun. Choi.
// @since 2026-07-11
package issue

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"
)

// newCommentCmd returns the `issue comment` command with its list/create/
// update subcommands.
func newCommentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "GitLab 이슈 댓글을 조회·생성·수정·삭제한다",
	}

	cmd.AddCommand(newCommentListCmd(), newCommentCreateCmd(), newCommentUpdateCmd(), newCommentDeleteCmd())

	return cmd
}

func parseInt(label, s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s는 숫자여야 합니다: %s", label, s)
	}
	return n, nil
}

// commentResult is the human/JSON/YAML view of a single issue comment.
type commentResult struct {
	ID        int    `json:"id" yaml:"id"`
	Author    string `json:"author" yaml:"author"`
	Body      string `json:"body" yaml:"body"`
	CreatedAt string `json:"created_at" yaml:"created_at"`
}

// String renders commentResult for human-mode output (used via fmt's %v).
func (r commentResult) String() string {
	return fmt.Sprintf("ID:      %d\nAuthor:  %s\nCreated: %s\n\n%s", r.ID, r.Author, r.CreatedAt, r.Body)
}

func newCommentResult(n *gitlab.Note, dateFormat string) commentResult {
	createdAt := ""
	if n.CreatedAt != nil {
		createdAt = n.CreatedAt.Format(dateFormat)
	}

	return commentResult{
		ID:        n.ID,
		Author:    n.Author.Username,
		Body:      n.Body,
		CreatedAt: createdAt,
	}
}

// commentListResult is the human/JSON/YAML view of a comment list; it
// implements output.Tabler for human-mode table rendering.
type commentListResult []commentResult

func newCommentListResult(notes []*gitlab.Note, dateFormat string) commentListResult {
	results := make(commentListResult, len(notes))
	for i, n := range notes {
		results[i] = newCommentResult(n, dateFormat)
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
		rows[i] = []string{strconv.Itoa(r.ID), r.Author, r.CreatedAt, summarize(r.Body)}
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
