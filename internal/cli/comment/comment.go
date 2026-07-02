// @author Seok Kyun. Choi.
// @since 2026-07-02
package comment

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"
)

// NewCommand returns the `comment` command with its list/create/update/
// delete subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "GitLab MR 댓글을 조회·생성·수정·삭제한다",
	}

	cmd.AddCommand(newListCmd(), newCreateCmd(), newUpdateCmd(), newDeleteCmd())

	return cmd
}

func parseInt(label, s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s는 숫자여야 합니다: %s", label, s)
	}
	return n, nil
}

// commentResult is the human/JSON/YAML view of a single comment.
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

// deleteResult is the human/JSON/YAML view of a `comment delete` result.
type deleteResult struct {
	Message string `json:"message" yaml:"message"`
}

// String renders deleteResult for human-mode output (used via fmt's %v).
func (r deleteResult) String() string { return r.Message }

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

// bodyFromEditor opens $EDITOR (default "vi") on a temp file pre-filled
// with existing, and returns the trimmed result. Used when --body is
// omitted on `comment create`/`comment update`.
func bodyFromEditor(existing string) (string, error) {
	tmp, err := os.CreateTemp("", "gitlab-cli-comment-*.md")
	if err != nil {
		return "", fmt.Errorf("임시 파일을 생성할 수 없습니다: %w", err)
	}
	defer os.Remove(tmp.Name())

	if existing != "" {
		if _, err := tmp.WriteString(existing); err != nil {
			tmp.Close()
			return "", fmt.Errorf("임시 파일에 쓸 수 없습니다: %w", err)
		}
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("임시 파일을 닫을 수 없습니다: %w", err)
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}

	cmd := exec.Command(editor, tmp.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("에디터를 실행할 수 없습니다 (%s): %w", editor, err)
	}

	content, err := os.ReadFile(tmp.Name())
	if err != nil {
		return "", fmt.Errorf("임시 파일을 읽을 수 없습니다: %w", err)
	}

	return strings.TrimSpace(string(content)), nil
}
