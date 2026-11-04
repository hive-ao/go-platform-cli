// @author Seok Kyun. Choi.
// @since 2026-07-02
package label

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

type labelDeleteResult struct {
	Name    string `json:"name" yaml:"name"`
	Deleted bool   `json:"deleted" yaml:"deleted"`
}

func deleteLabel(client *gitlab.Client, sc scope, name string) (*gitlab.Response, error) {
	if sc.Project != "" {
		return client.Labels.DeleteLabel(sc.Project, name, nil)
	}
	return client.GroupLabels.DeleteGroupLabel(sc.Group, name, nil)
}

func (r labelDeleteResult) String() string { return fmt.Sprintf("삭제함: %v", r.Name) }

// newDeleteCmd deletes for real, but only when a person allowed it for
// gitlab-cli in ~/.config/hive-cli/allow.yaml (pkg/guard). Closed by default.
func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <name>",
		Short: "라벨을 삭제한다 (기본으로 막힘 — 허용 목록에 있어야 함)",
		Long: `라벨을 삭제한다(--project: 프로젝트 라벨, --group: 그룹 라벨). 그 라벨이 붙어 있던 모든 이슈·MR 연결이 사라져
기본으로 막혀 있다. 사람이 ~/.config/hive-cli/allow.yaml의 gitlab-cli 목록에 "label delete"를 넣어야 열린다.
열려도 확인 프롬프트가 있다(--yes·--agent면 생략).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "라벨이 붙어 있던 모든 이슈·MR 연결이 사라진다"); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			sc, err := resolveScope(cfg, cmd.Flags())
			if err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("라벨 %q를 삭제하시겠습니까? (되돌릴 수 없습니다)", args[0]))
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
			if _, err := deleteLabel(client, sc, args[0]); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, labelDeleteResult{Name: args[0], Deleted: true}, nil)
		},
	}
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")
	return cmd
}
