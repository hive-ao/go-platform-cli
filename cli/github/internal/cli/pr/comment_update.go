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

func newCommentUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <pr-number> <comment-id>",
		Short: "PR 대화형 댓글을 수정한다",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			// args[0]（PR 번호）은 GitHub API가 댓글 ID만으로 식별 가능해 실제로는
			// 쓰이지 않지만, gh 관례(pr 하위 댓글이라는 문맥)를 맞추기 위해 인자로 받는다.
			if _, err := parseNumber("PR 번호", args[0]); err != nil {
				return err
			}
			commentID, err := parseCommentID(args[1])
			if err != nil {
				return err
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			body, _ := cmd.Flags().GetString("body")
			if body == "" {
				if cfg.Agent.Enabled {
					return fmt.Errorf("에이전트 모드에서는 --body가 필수입니다")
				}

				existing, err := api.GetPullRequestComment(cmd.Context(), client, owner, name, commentID)
				if err != nil {
					return err
				}

				body, err = cliutil.BodyFromEditor(existing.GetBody())
				if err != nil {
					return err
				}
				if body == "" {
					return fmt.Errorf("댓글 내용이 비어 있습니다")
				}
			}

			updated, err := api.UpdatePullRequestComment(cmd.Context(), client, owner, name, commentID, body)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCommentResult(updated, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("body", "b", "", "변경할 댓글 내용 (없으면 $EDITOR 실행)")

	return cmd
}
