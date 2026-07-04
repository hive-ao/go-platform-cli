// @author Seok Kyun. Choi.
// @since 2026-07-04
package comment

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/syaku/go-dooray-cli/internal/cli/cliutil"
	"github.com/syaku/go-dooray-cli/internal/config"
	"github.com/syaku/go-dooray-cli/internal/dooray"
)

// deleteResult is the human/JSON/YAML view of a deleted comment.
type deleteResult struct {
	Message string `json:"message" yaml:"message"`
}

// String renders deleteResult for human-mode output.
func (r deleteResult) String() string {
	return r.Message
}

// newDeleteCmd returns `wiki comment delete`. This permanently deletes the
// comment (Dooray has no undo/trash for it), so it prompts for
// confirmation unless --yes is given or agent mode is active, matching
// `post comment delete`/`wiki delete`'s pattern.
func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <page-id> <comment-id>",
		Short: "위키 댓글을 삭제한다 (되돌릴 수 없음, --project 불필요)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			commentID := args[1]

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("댓글 %s를 삭제하시겠습니까?", commentID))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}

			client := dooray.New(cfg.Dooray.Host, cfg.Dooray.Token)
			wikiID, err := resolveWikiID(client, args[0])
			if err != nil {
				return err
			}

			if err := client.DeleteWikiComment(wikiID, args[0], commentID); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, deleteResult{Message: fmt.Sprintf("댓글 %s를 삭제했습니다.", commentID)}, nil)
		},
	}

	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}
