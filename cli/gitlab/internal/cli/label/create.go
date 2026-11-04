// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "라벨을 생성한다 (--project 또는 --group 중 하나)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			sc, err := resolveScope(cfg, cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			name, _ := flags.GetString("name")
			color, _ := flags.GetString("color")
			description, _ := flags.GetString("description")
			priority, _ := flags.GetInt("priority")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			var result labelResult
			if sc.Project != "" {
				created, cerr := api.CreateProjectLabel(client, api.CreateProjectLabelInput{
					ProjectPath: sc.Project,
					Name:        name,
					Color:       color,
					Description: description,
					Priority:    priority,
				})
				if cerr != nil {
					return cerr
				}
				result = newLabelResultFromProject(created)
			} else {
				created, cerr := api.CreateGroupLabel(client, api.CreateGroupLabelInput{
					Group:       sc.Group,
					Name:        name,
					Color:       color,
					Description: description,
					Priority:    priority,
				})
				if cerr != nil {
					return cerr
				}
				result = newLabelResultFromGroup(created)
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("group", "", "그룹 라벨로 생성 (--project 생략 시 사용, 기본값: config의 project.default_group)")
	cmd.Flags().StringP("name", "n", "", "라벨 이름 (필수)")
	cmd.Flags().StringP("color", "c", "", "라벨 색상, 예: #FF0000 (필수)")
	cmd.Flags().StringP("description", "d", "", "라벨 설명")
	cmd.Flags().Int("priority", 0, "우선순위 (이슈보드 정렬용)")

	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("color")

	return cmd
}
