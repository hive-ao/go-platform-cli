// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newViewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "view <name>",
		Short: "라벨 상세 정보를 조회한다 (--project 또는 --group 중 하나)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			sc, err := resolveScope(cfg, cmd.Flags())
			if err != nil {
				return err
			}
			name := args[0]

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			var result labelResult
			if sc.Project != "" {
				l, gerr := api.GetProjectLabel(client, sc.Project, name)
				if gerr != nil {
					return gerr
				}
				result = newLabelResultFromProject(l)
			} else {
				l, gerr := api.GetGroupLabel(client, sc.Group, name)
				if gerr != nil {
					return gerr
				}
				result = newLabelResultFromGroup(l)
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("group", "", "그룹 라벨 조회 (--project 생략 시 사용, 기본값: config의 project.default_group)")

	return cmd
}
