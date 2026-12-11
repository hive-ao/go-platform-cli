// @author Seok Kyun. Choi.
// @since 2026-12-11
package issue

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

type commentDeleteResult struct {
	CommentID int64 `json:"comment_id" yaml:"comment_id"`
	Deleted   bool  `json:"deleted" yaml:"deleted"`
}

func (r commentDeleteResult) String() string {
	return fmt.Sprintf("삭제함: 이슈 댓글 %d", r.CommentID)
}

// newCommentDeleteCmd deletes 이슈 댓글 for real, but only when a person allowed it for
// github-cli in ~/.config/hive-cli/allow.yaml (pkg/guard). Closed by default.
func newCommentDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <issue-number> <comment-id>",
		Short: "이슈 댓글을 삭제한다 (기본으로 막힘 — 허용 목록에 있어야 함)",
		Long: `이슈 댓글을 삭제한다. 되돌릴 수 없어 기본으로 막혀 있다.
사람이 ~/.config/hive-cli/allow.yaml의 github-cli 목록에 "issue comment delete"를 넣어야 열린다.
열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "댓글이 사라진다(수정은 issue comment update)"); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			number, err := parseNumber("이슈 번호", args[0])
			if err != nil {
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
			c, _, err := client.Issues.GetComment(cmd.Context(), owner, name, commentID)
			if err != nil {
				return err
			}
			if err := cliutil.CheckBelongs("이슈", number, commentID, c.GetIssueURL()); err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("%s/%s의 이슈 댓글 %d를 삭제하시겠습니까? (되돌릴 수 없습니다)", owner, name, commentID))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}
			if _, err := client.Issues.DeleteComment(cmd.Context(), owner, name, commentID); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, commentDeleteResult{CommentID: commentID, Deleted: true}, nil)
		},
	}
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")
	return cmd
}
