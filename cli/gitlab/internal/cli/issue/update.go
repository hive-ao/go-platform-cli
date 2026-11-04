// @author Seok Kyun. Choi.
// @since 2026-07-11
package issue

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <iid>",
		Short: "이슈를 수정한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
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

			flags := cmd.Flags()
			addLabels, _ := flags.GetStringSlice("label")
			removeLabels, _ := flags.GetStringSlice("unlabel")

			var assignees *[]string
			if flags.Changed("assignee") {
				v, _ := flags.GetStringSlice("assignee")
				assignees = &v
			}

			in := api.UpdateIssueInput{
				Title:        cliutil.OptionalString(flags, "title"),
				Description:  cliutil.OptionalString(flags, "description"),
				Assignees:    assignees,
				AddLabels:    addLabels,
				RemoveLabels: removeLabels,
				MilestoneID:  cliutil.OptionalInt(flags, "milestone-id"),
				Confidential: cliutil.OptionalBool(flags, "confidential"),
				DueDate:      cliutil.OptionalString(flags, "due-date"),
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			updated, err := api.UpdateIssue(client, project, iid, in)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newIssueResult(updated, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("title", "t", "", "제목 변경")
	cmd.Flags().StringP("description", "d", "", "설명 변경")
	cmd.Flags().StringSliceP("assignee", "a", nil, "담당자 변경 (username, 쉼표 구분, 복수 가능)")
	cmd.Flags().StringSliceP("label", "l", nil, "라벨 추가 (쉼표 구분)")
	cmd.Flags().StringSlice("unlabel", nil, "라벨 제거 (쉼표 구분)")
	cmd.Flags().Int("milestone-id", 0, "마일스톤 ID 변경")
	cmd.Flags().Bool("confidential", false, "기밀 여부 변경")
	cmd.Flags().String("due-date", "", "마감일 변경 (YYYY-MM-DD)")

	return cmd
}
