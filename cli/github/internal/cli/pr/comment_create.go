// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newCommentCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <pr-number>",
		Short: "PR에 대화형 댓글을 작성한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			number, err := parseNumber("PR 번호", args[0])
			if err != nil {
				return err
			}

			body, _ := cmd.Flags().GetString("body")
			if body == "" {
				if cfg.Agent.Enabled {
					return fmt.Errorf("에이전트 모드에서는 --body가 필수입니다")
				}
				body, err = cliutil.BodyFromEditor("")
				if err != nil {
					return err
				}
				if body == "" {
					return fmt.Errorf("댓글 내용이 비어 있습니다")
				}
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			created, err := api.CreatePullRequestComment(cmd.Context(), client, owner, name, number, body)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCommentResult(created, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("body", "b", "", "댓글 내용 (없으면 $EDITOR 실행)")

	return cmd
}
