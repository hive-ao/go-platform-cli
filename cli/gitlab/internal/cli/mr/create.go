// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "MR을 생성한다",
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
			sourceBranch, _ := flags.GetString("source-branch")
			targetBranch, _ := flags.GetString("target-branch")
			assignees, _ := flags.GetStringSlice("assignee")
			reviewers, _ := flags.GetStringSlice("reviewer")
			labels, _ := flags.GetStringSlice("label")
			milestoneID, _ := flags.GetInt("milestone-id")
			removeSourceBranch, _ := flags.GetBool("remove-source-branch")
			squash, _ := flags.GetBool("squash")
			draft, _ := flags.GetBool("draft")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			created, err := api.CreateMergeRequest(client, api.CreateMergeRequestInput{
				ProjectPath:        project,
				Title:              title,
				Description:        description,
				SourceBranch:       sourceBranch,
				TargetBranch:       targetBranch,
				Assignees:          assignees,
				Reviewers:          reviewers,
				Labels:             labels,
				MilestoneID:        milestoneID,
				RemoveSourceBranch: removeSourceBranch,
				Squash:             squash,
				Draft:              draft,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMRResult(created, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().StringP("title", "t", "", "MR 제목 (필수)")
	cmd.Flags().StringP("description", "d", "", "MR 설명")
	cmd.Flags().StringP("source-branch", "s", "", "소스 브랜치 (필수)")
	cmd.Flags().StringP("target-branch", "b", "", "대상 브랜치 (필수)")
	cmd.Flags().StringSliceP("assignee", "a", nil, "담당자 username (쉼표 구분, 다중 지정 가능)")
	cmd.Flags().StringSlice("reviewer", nil, "리뷰어 username (쉼표 구분, 다중 지정 가능)")
	cmd.Flags().StringSliceP("label", "l", nil, "라벨 (쉼표 구분)")
	cmd.Flags().Int("milestone-id", 0, "마일스톤 ID")
	cmd.Flags().Bool("remove-source-branch", false, "병합 후 소스 브랜치 삭제")
	cmd.Flags().Bool("squash", false, "Squash merge 사용")
	cmd.Flags().Bool("draft", false, "Draft MR으로 생성")

	_ = cmd.MarkFlagRequired("title")
	_ = cmd.MarkFlagRequired("source-branch")
	_ = cmd.MarkFlagRequired("target-branch")

	return cmd
}
