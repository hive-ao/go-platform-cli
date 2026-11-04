// @author Seok Kyun. Choi.
// @since 2026-07-11
package issue

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newCommentUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <issue-iid> <note-id>",
		Short: "이슈 댓글을 수정한다",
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
			iid, err := parseInt("이슈 IID", args[0])
			if err != nil {
				return err
			}
			noteID, err := parseInt("note ID", args[1])
			if err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			body, _ := cmd.Flags().GetString("body")
			if body == "" {
				if cfg.Agent.Enabled {
					return fmt.Errorf("에이전트 모드에서는 --body가 필수입니다")
				}

				existing, err := api.GetIssueComment(client, project, iid, noteID)
				if err != nil {
					return err
				}

				body, err = cliutil.BodyFromEditor(existing.Body)
				if err != nil {
					return err
				}
				if body == "" {
					return fmt.Errorf("댓글 내용이 비어 있습니다")
				}
			}

			updated, err := api.UpdateIssueComment(client, project, iid, noteID, body)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCommentResult(updated, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("body", "b", "", "변경할 댓글 내용 (없으면 $EDITOR 실행)")

	return cmd
}
