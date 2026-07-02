// @author Seok Kyun. Choi.
// @since 2026-07-02
package comment

import (
	"fmt"

	"github.com/spf13/cobra"

	"go-gitlab-cli/internal/api"
	"go-gitlab-cli/internal/cli/cliutil"
	"go-gitlab-cli/internal/config"
	"go-gitlab-cli/internal/output"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <mr-iid>",
		Short: "MR에 댓글을 작성한다",
		Args:  cobra.ExactArgs(1),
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

			body, _ := cmd.Flags().GetString("body")
			if body == "" {
				if cfg.Agent.Enabled {
					return fmt.Errorf("에이전트 모드에서는 --body가 필수입니다")
				}
				body, err = bodyFromEditor("")
				if err != nil {
					return err
				}
				if body == "" {
					return fmt.Errorf("댓글 내용이 비어 있습니다")
				}
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			created, err := api.CreateComment(client, project, iid, body)
			if err != nil {
				return err
			}

			return output.Write(cmd.OutOrStdout(), output.Format(cfg.Output.Format), newCommentResult(created, cfg.Output.DateFormat))
		},
	}

	cmd.Flags().StringP("body", "b", "", "댓글 내용 (없으면 $EDITOR 실행)")

	return cmd
}
