// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

type mrDeleteResult struct {
	IID     int  `json:"iid" yaml:"iid"`
	Deleted bool `json:"deleted" yaml:"deleted"`
}

func (r mrDeleteResult) String() string { return fmt.Sprintf("삭제함: %v", r.IID) }

// newDeleteCmd deletes for real, but only when a person allowed it for
// gitlab-cli in ~/.config/hive-cli/allow.yaml (pkg/guard). Closed by default.
func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <iid>",
		Short: "MR을 삭제한다(닫기는 mr close) (기본으로 막힘 — 허용 목록에 있어야 함)",
		Long: `MR을 삭제한다. 대부분은 mr close(언제든 다시 열 수 있음)로 충분하다. 삭제는 되돌릴 수 없어
기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의 gitlab-cli 목록에 "mr delete"를 넣어야 열린다.
열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "MR과 그 토론이 사라진다(닫기는 mr close)"); err != nil {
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
			iid, err := parseIID(args[0])
			if err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("MR !%d를 삭제하시겠습니까? (되돌릴 수 없습니다 — 닫기는 mr close)", iid))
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
			if _, err := client.MergeRequests.DeleteMergeRequest(project, iid); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, mrDeleteResult{IID: iid, Deleted: true}, nil)
		},
	}
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")
	return cmd
}
