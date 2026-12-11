// @author Seok Kyun. Choi.
// @since 2026-12-11
package discussion

import (
	"fmt"
	"regexp"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

// discussionIDPattern is the GitLab discussion id shape: a 40-char lowercase hex SHA.
var discussionIDPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

type discussionDeleteResult struct {
	IID          int    `json:"iid" yaml:"iid"`
	DiscussionID string `json:"discussion_id" yaml:"discussion_id"`
	NoteID       int    `json:"note_id" yaml:"note_id"`
	Deleted      bool   `json:"deleted" yaml:"deleted"`
}

func (r discussionDeleteResult) String() string {
	return fmt.Sprintf("삭제함: MR !%d 디스커션 %s의 댓글 %d", r.IID, r.DiscussionID, r.NoteID)
}

// newDeleteCmd deletes MR 인라인 디스커션의 댓글(note) for real, but only when a person allowed it for
// gitlab-cli in ~/.config/hive-cli/allow.yaml (pkg/guard). Closed by default.
func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <mr-iid> <discussion-id> <note-id>",
		Short: "MR 인라인 디스커션의 댓글을 삭제한다 (기본으로 막힘 — 허용 목록에 있어야 함)",
		Long: `MR 인라인 디스커션의 댓글을 삭제한다. 되돌릴 수 없어 기본으로 막혀 있다.
사람이 ~/.config/hive-cli/allow.yaml의 gitlab-cli 목록에 "discussion delete"를 넣어야 열린다.
열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "디스커션의 댓글이 사라진다(해결 처리는 discussion resolve)"); err != nil {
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
			iid, err := parseInt("MR IID", args[0])
			if err != nil {
				return err
			}
			discussionID := args[1]
			if !discussionIDPattern.MatchString(discussionID) {
				return fmt.Errorf("디스커션 ID는 40자리 16진 문자열이어야 합니다: %s", discussionID)
			}
			noteID, err := parseInt("note ID", args[2])
			if err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("MR !%d 디스커션 %s의 댓글 %d를 삭제하시겠습니까? (되돌릴 수 없습니다)", iid, discussionID, noteID))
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
			if _, err := client.Discussions.DeleteMergeRequestDiscussionNote(project, iid, discussionID, noteID); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, discussionDeleteResult{IID: iid, DiscussionID: discussionID, NoteID: noteID, Deleted: true}, nil)
		},
	}
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")
	return cmd
}
