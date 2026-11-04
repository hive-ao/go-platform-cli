// @author Seok Kyun. Choi.
// @since 2026-07-02
package group

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

type groupDeleteResult struct {
	Group   string `json:"group" yaml:"group"`
	Deleted bool   `json:"deleted" yaml:"deleted"`
}

func (r groupDeleteResult) String() string { return fmt.Sprintf("삭제함: %v", r.Group) }

// newDeleteCmd deletes for real, but only when a person allowed it for
// gitlab-cli in ~/.config/hive-cli/allow.yaml (pkg/guard). Closed by default.
func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <group>",
		Short: "GitLab 그룹을 삭제한다 (기본으로 막힘 — 허용 목록에 있어야 함)",
		Long: `GitLab 그룹을 삭제한다. 하위 그룹·프로젝트가 전부 사라지는 되돌릴 수 없는 작업이라
기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의 gitlab-cli 목록에 "group delete"를 넣어야 열린다.
열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "하위 그룹·프로젝트가 전부 사라진다"); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("그룹 %s와 그 안의 프로젝트를 모두 삭제하시겠습니까? (되돌릴 수 없습니다)", args[0]))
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
			if _, err := client.Groups.DeleteGroup(args[0], nil); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, groupDeleteResult{Group: args[0], Deleted: true}, nil)
		},
	}
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")
	return cmd
}
