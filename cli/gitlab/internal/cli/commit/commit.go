// @author Seok Kyun. Choi.
// @since 2026-07-26
package commit

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// NewCommand returns the `commit` command with its list/view/compare/
// comment/status subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "commit",
		Short: "GitLab 커밋을 조회·비교하고 댓글·상태를 관리한다",
	}

	cmd.AddCommand(newListCmd(), newViewCmd(), newCompareCmd(), newCommentCmd(), newStatusCmd())

	return cmd
}

func newClient(cmd *cobra.Command) (*gitlab.Client, *config.Config, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, nil, err
	}
	client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
	if err != nil {
		return nil, nil, err
	}
	return client, cfg, nil
}

// commitResult is the human/JSON/YAML view of a single commit.
type commitResult struct {
	ID          string `json:"id" yaml:"id"`
	ShortID     string `json:"short_id" yaml:"short_id"`
	Title       string `json:"title" yaml:"title"`
	Message     string `json:"message,omitempty" yaml:"message,omitempty"`
	AuthorName  string `json:"author_name" yaml:"author_name"`
	CommittedAt string `json:"committed_at" yaml:"committed_at"`
	URL         string `json:"web_url" yaml:"web_url"`
}

// String renders commitResult for human-mode output.
func (r commitResult) String() string {
	s := fmt.Sprintf(
		"SHA:         %s\nTitle:       %s\nAuthor:      %s\nCommitted:   %s\nURL:         %s",
		r.ShortID, r.Title, r.AuthorName, r.CommittedAt, r.URL,
	)
	if r.Message != "" {
		s += fmt.Sprintf("\n\nMessage:\n%s", r.Message)
	}
	return s
}

func newCommitResult(c *gitlab.Commit) commitResult {
	committedAt := ""
	if c.CommittedDate != nil {
		committedAt = c.CommittedDate.Format("2006-01-02 15:04:05")
	}
	return commitResult{
		ID:          c.ID,
		ShortID:     c.ShortID,
		Title:       c.Title,
		AuthorName:  c.AuthorName,
		CommittedAt: committedAt,
		URL:         c.WebURL,
	}
}

func newCommitViewResult(c *gitlab.Commit) commitResult {
	r := newCommitResult(c)
	r.Message = c.Message
	return r
}

// commitListResult is the human/JSON/YAML view of a commit list; it
// implements output.Tabler for human-mode table rendering.
type commitListResult []commitResult

func newCommitListResult(commits []*gitlab.Commit) commitListResult {
	results := make(commitListResult, len(commits))
	for i, c := range commits {
		results[i] = newCommitResult(c)
	}
	return results
}

// Header implements output.Tabler.
func (l commitListResult) Header() []string { return []string{"SHA", "TITLE", "AUTHOR", "COMMITTED"} }

// Rows implements output.Tabler.
func (l commitListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ShortID, r.Title, r.AuthorName, r.CommittedAt}
	}
	return rows
}
