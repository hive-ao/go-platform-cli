// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"github.com/spf13/cobra"

	"go-gitlab-cli/internal/api"
	"go-gitlab-cli/internal/cli/cliutil"
	"go-gitlab-cli/internal/config"
	"go-gitlab-cli/internal/output"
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
			assignee, _ := flags.GetString("assignee")
			labels, _ := flags.GetStringSlice("label")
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
				Assignee:           assignee,
				Labels:             labels,
				RemoveSourceBranch: removeSourceBranch,
				Squash:             squash,
				Draft:              draft,
			})
			if err != nil {
				return err
			}

			return output.Write(cmd.OutOrStdout(), output.Format(cfg.Output.Format), newMRResult(created, cfg.Output.DateFormat))
		},
	}

	cmd.Flags().StringP("title", "t", "", "MR 제목 (필수)")
	cmd.Flags().StringP("description", "d", "", "MR 설명")
	cmd.Flags().StringP("source-branch", "s", "", "소스 브랜치 (필수)")
	cmd.Flags().StringP("target-branch", "b", "", "대상 브랜치 (필수)")
	cmd.Flags().StringP("assignee", "a", "", "담당자 username")
	cmd.Flags().StringSliceP("label", "l", nil, "라벨 (쉼표 구분)")
	cmd.Flags().Bool("remove-source-branch", false, "병합 후 소스 브랜치 삭제")
	cmd.Flags().Bool("squash", false, "Squash merge 사용")
	cmd.Flags().Bool("draft", false, "Draft MR으로 생성")

	_ = cmd.MarkFlagRequired("title")
	_ = cmd.MarkFlagRequired("source-branch")
	_ = cmd.MarkFlagRequired("target-branch")

	return cmd
}
