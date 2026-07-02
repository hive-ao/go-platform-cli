// @author Seok Kyun. Choi.
// @since 2026-07-02
package discussion

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// NewCommand returns the `discussion` command with its create subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "discussion",
		Short: "GitLab MR 인라인 코드리뷰 댓글을 관리한다",
	}

	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newCreateCmd())
	cmd.AddCommand(newDeleteCmd())
	cmd.AddCommand(newResolveCmd())

	return cmd
}

// discussionResult is the human/JSON/YAML view of a created inline discussion.
type discussionResult struct {
	ID   string `json:"id" yaml:"id"`
	Body string `json:"body" yaml:"body"`
	File string `json:"file" yaml:"file"`
	Line int    `json:"line" yaml:"line"`
}

// String renders discussionResult for human-mode output.
func (r discussionResult) String() string {
	return fmt.Sprintf("ID:   %s\nFile: %s (line %d)\n\n%s", r.ID, r.File, r.Line, r.Body)
}

// deleteResult is the human/JSON/YAML view of a deleted discussion.
type deleteResult struct {
	Message string `json:"message" yaml:"message"`
}

// String renders deleteResult for human-mode output.
func (r deleteResult) String() string {
	return r.Message
}

func parseInt(label, s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s는 숫자여야 합니다: %s", label, s)
	}
	return n, nil
}
