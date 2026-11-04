// @author Seok Kyun. Choi.
// @since 2026-07-04
package comment

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// listItem is the human/JSON/YAML view of one comment in `post comment list`.
type listItem struct {
	ID        string `json:"id" yaml:"id"`
	Creator   string `json:"creator,omitempty" yaml:"creator,omitempty"`
	CreatedAt string `json:"createdAt,omitempty" yaml:"createdAt,omitempty"`
	Content   string `json:"content" yaml:"content"`
}

// listResult implements output.Tabler for human-mode table rendering.
type listResult []listItem

// Header implements output.Tabler.
func (l listResult) Header() []string {
	return []string{"ID", "CREATOR", "CREATED_AT", "CONTENT"}
}

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, r := range l {
		rows[i] = []string{r.ID, r.Creator, r.CreatedAt, r.Content}
	}
	return rows
}

func newItem(c dooray.PostComment) listItem {
	return listItem{ID: c.ID, Creator: c.Creator, CreatedAt: c.CreatedAt, Content: c.Content}
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <number|id>",
		Short: "업무 댓글 목록을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			project, err := cliutil.ProjectCode(cmd.Flags())
			if err != nil {
				return err
			}

			page, _ := cmd.Flags().GetInt("page")
			size, _ := cmd.Flags().GetInt("size")

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			info, err := cliutil.ResolveProject(cmd.Flags(), cfg, client, project)
			if err != nil {
				return err
			}

			postID, _, err := dooray.ResolvePost(client, info.ID, project, args[0])
			if err != nil {
				return err
			}

			comments, total, err := client.ListPostComments(info.ID, postID, page, size)
			if err != nil {
				return err
			}

			result := make(listResult, len(comments))
			for i, c := range comments {
				result[i] = newItem(c)
			}

			meta := &cliutil.Meta{Total: total, Page: page, PerPage: size}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, meta)
		},
	}

	cmd.Flags().Int("page", 0, "페이지 번호 (0-base)")
	cmd.Flags().Int("size", 20, "페이지 크기 (최대 100)")

	return cmd
}
