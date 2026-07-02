// @author Seok Kyun. Choi.
// @since 2026-07-02
package comment

import (
	"fmt"

	"github.com/spf13/cobra"

	"go-gitlab-cli/internal/api"
	"go-gitlab-cli/internal/cli/cliutil"
	"go-gitlab-cli/internal/config"
)

func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <mr-iid> <note-id>",
		Short: "MR 댓글을 삭제한다",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			iid, err := parseInt("MR IID", args[0])
			if err != nil {
				return err
			}
			noteID, err := parseInt("note ID", args[1])
			if err != nil {
				return err
			}

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("댓글 %d를 삭제하시겠습니까?", noteID))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			if err := api.DeleteComment(client, project, iid, noteID); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, deleteResult{Message: fmt.Sprintf("댓글 %d를 삭제했습니다.", noteID)}, nil)
		},
	}

	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}
