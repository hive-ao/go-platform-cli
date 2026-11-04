// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <iid>",
		Short: "MR을 수정한다",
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

			in := api.UpdateMergeRequestInput{
				Title:              cliutil.OptionalString(flags, "title"),
				Description:        cliutil.OptionalString(flags, "description"),
				TargetBranch:       cliutil.OptionalString(flags, "target-branch"),
				Assignees:          cliutil.OptionalStringSlice(flags, "assignee"),
				Reviewers:          cliutil.OptionalStringSlice(flags, "reviewer"),
				AddLabels:          addLabels,
				RemoveLabels:       removeLabels,
				MilestoneID:        cliutil.OptionalInt(flags, "milestone-id"),
				RemoveSourceBranch: cliutil.OptionalBool(flags, "remove-source-branch"),
				Squash:             cliutil.OptionalBool(flags, "squash"),
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			updated, err := api.UpdateMergeRequest(client, project, iid, in)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMRResult(updated, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("title", "t", "", "제목 변경")
	cmd.Flags().StringP("description", "d", "", "설명 변경")
	cmd.Flags().StringP("target-branch", "b", "", "대상 브랜치 변경")
	cmd.Flags().StringSliceP("assignee", "a", nil, "담당자 변경 (username, 쉼표 구분, 다중 지정 가능)")
	cmd.Flags().StringSlice("reviewer", nil, "리뷰어 변경 (username, 쉼표 구분, 다중 지정 가능)")
	cmd.Flags().StringSliceP("label", "l", nil, "라벨 추가 (쉼표 구분)")
	cmd.Flags().StringSlice("unlabel", nil, "라벨 제거 (쉼표 구분)")
	cmd.Flags().Int("milestone-id", 0, "마일스톤 ID 변경")
	cmd.Flags().Bool("remove-source-branch", false, "병합 후 소스 브랜치 삭제 설정 변경")
	cmd.Flags().Bool("squash", false, "Squash 설정 변경")

	return cmd
}
