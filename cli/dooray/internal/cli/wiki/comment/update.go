// @author Seok Kyun. Choi.
// @since 2026-07-04
package comment

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
)

// updateResult is the human/JSON/YAML view of an updated comment.
type updateResult struct {
	ID string `json:"id" yaml:"id"`
}

// String renders updateResult for human-mode output.
func (r updateResult) String() string {
	return r.ID
}

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <page-id> <comment-id>",
		Short: "위키 댓글을 수정한다 (--project 불필요)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			body, _ := cmd.Flags().GetString("body")
			if body == "" {
				return fmt.Errorf("--body 플래그는 필수입니다")
			}
			commentID := args[1]

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			wikiID, err := resolveWikiID(client, args[0])
			if err != nil {
				return err
			}

			if err := client.UpdateWikiComment(wikiID, args[0], commentID, body); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, updateResult{ID: commentID}, nil)
		},
	}

	cmd.Flags().String("body", "", "댓글 내용 (필수, markdown)")

	return cmd
}
