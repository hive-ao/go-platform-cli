// @author Seok Kyun. Choi.
// @since 2026-07-26
package milestone

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "마일스톤을 생성한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			title, _ := flags.GetString("title")
			description, _ := flags.GetString("description")
			startDate, _ := flags.GetString("start-date")
			dueDate, _ := flags.GetString("due-date")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			created, err := api.CreateMilestone(client, api.CreateMilestoneInput{
				ProjectPath: project,
				Title:       title,
				Description: description,
				StartDate:   startDate,
				DueDate:     dueDate,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMilestoneResult(created), nil)
		},
	}

	cmd.Flags().StringP("title", "t", "", "마일스톤 제목 (필수)")
	cmd.Flags().StringP("description", "d", "", "설명")
	cmd.Flags().String("start-date", "", "시작일 (YYYY-MM-DD)")
	cmd.Flags().String("due-date", "", "마감일 (YYYY-MM-DD)")

	_ = cmd.MarkFlagRequired("title")

	return cmd
}
