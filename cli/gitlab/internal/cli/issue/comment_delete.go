// @author Seok Kyun. Choi.
// @since 2026-12-11
package issue

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

type commentDeleteResult struct {
	IID     int  `json:"iid" yaml:"iid"`
	NoteID  int  `json:"note_id" yaml:"note_id"`
	Deleted bool `json:"deleted" yaml:"deleted"`
}

func (r commentDeleteResult) String() string {
	return fmt.Sprintf("삭제함: 이슈 #%d 댓글 %d", r.IID, r.NoteID)
}

// newCommentDeleteCmd deletes 이슈 댓글 for real, but only when a person allowed it for
// gitlab-cli in ~/.config/hive-cli/allow.yaml (pkg/guard). Closed by default.
func newCommentDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <issue-iid> <note-id>",
		Short: "이슈 댓글을 삭제한다 (기본으로 막힘 — 허용 목록에 있어야 함)",
		Long: `이슈 댓글을 삭제한다. 되돌릴 수 없어 기본으로 막혀 있다.
사람이 ~/.config/hive-cli/allow.yaml의 gitlab-cli 목록에 "issue comment delete"를 넣어야 열린다.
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
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("이슈 #%d의 댓글 %d를 삭제하시겠습니까? (되돌릴 수 없습니다)", iid, noteID))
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
			if _, err := client.Notes.DeleteIssueNote(project, iid, noteID); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, commentDeleteResult{IID: iid, NoteID: noteID, Deleted: true}, nil)
		},
	}
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")
	return cmd
}
