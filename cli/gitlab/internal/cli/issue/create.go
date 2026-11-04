// @author Seok Kyun. Choi.
// @since 2026-07-11
package issue

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "이슈를 생성한다",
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
			assignees, _ := flags.GetStringSlice("assignee")
			labels, _ := flags.GetStringSlice("label")
			milestoneID, _ := flags.GetInt("milestone-id")
			confidential, _ := flags.GetBool("confidential")
			dueDate, _ := flags.GetString("due-date")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			created, err := api.CreateIssue(client, api.CreateIssueInput{
				ProjectPath:  project,
				Title:        title,
				Description:  description,
				Assignees:    assignees,
				Labels:       labels,
				MilestoneID:  milestoneID,
				Confidential: confidential,
				DueDate:      dueDate,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newIssueResult(created, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("title", "t", "", "이슈 제목 (필수)")
	cmd.Flags().StringP("description", "d", "", "이슈 설명")
	cmd.Flags().StringSliceP("assignee", "a", nil, "담당자 username (쉼표 구분, 복수 가능)")
	cmd.Flags().StringSliceP("label", "l", nil, "라벨 (쉼표 구분)")
	cmd.Flags().Int("milestone-id", 0, "마일스톤 ID")
	cmd.Flags().Bool("confidential", false, "기밀 이슈로 생성")
	cmd.Flags().String("due-date", "", "마감일 (YYYY-MM-DD)")

	_ = cmd.MarkFlagRequired("title")

	return cmd
}
