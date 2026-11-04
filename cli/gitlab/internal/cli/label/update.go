// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <name>",
		Short: "라벨을 수정한다 (--project 또는 --group 중 하나)",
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

			flags := cmd.Flags()
			in := api.UpdateLabelInput{
				NewName:     cliutil.OptionalString(flags, "new-name"),
				Color:       cliutil.OptionalString(flags, "color"),
				Description: cliutil.OptionalString(flags, "description"),
				Priority:    cliutil.OptionalInt(flags, "priority"),
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			var result labelResult
			if sc.Project != "" {
				updated, uerr := api.UpdateProjectLabel(client, sc.Project, name, in)
				if uerr != nil {
					return uerr
				}
				result = newLabelResultFromProject(updated)
			} else {
				updated, uerr := api.UpdateGroupLabel(client, sc.Group, name, in)
				if uerr != nil {
					return uerr
				}
				result = newLabelResultFromGroup(updated)
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("group", "", "그룹 라벨 수정 (--project 생략 시 사용, 기본값: config의 project.default_group)")
	cmd.Flags().String("new-name", "", "이름 변경")
	cmd.Flags().StringP("color", "c", "", "색상 변경, 예: #FF0000")
	cmd.Flags().StringP("description", "d", "", "설명 변경")
	cmd.Flags().Int("priority", 0, "우선순위 변경")

	return cmd
}
