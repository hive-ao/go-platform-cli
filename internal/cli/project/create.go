// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"github.com/spf13/cobra"

	"go-gitlab-cli/internal/api"
	"go-gitlab-cli/internal/config"
	"go-gitlab-cli/internal/output"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "GitLab 프로젝트를 생성한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			in := api.CreateProjectInput{
				Name:                 args[0],
				Group:                overrideString(flags, "group", cfg.Project.DefaultGroup),
				Visibility:           overrideString(flags, "visibility", cfg.Project.Visibility),
				DefaultBranch:        overrideString(flags, "default-branch", cfg.Project.DefaultBranch),
				InitializeWithReadme: overrideBool(flags, "readme", cfg.Project.InitializeWithReadme),
				Settings: api.ProjectSettingsInput{
					Wiki:                                   overrideBool(flags, "wiki", cfg.Project.Settings.Wiki),
					Issues:                                 overrideBool(flags, "issues", cfg.Project.Settings.Issues),
					MergeRequests:                          overrideBool(flags, "merge-requests", cfg.Project.Settings.MergeRequests),
					RemoveSourceBranchAfterMerge:           overrideBool(flags, "remove-source-branch-after-merge", cfg.Project.Settings.RemoveSourceBranchAfterMerge),
					MergeMethod:                            overrideString(flags, "merge-method", cfg.Project.Settings.MergeMethod),
					ApprovalsBeforeMerge:                   overrideInt(flags, "approvals-before-merge", cfg.Project.Settings.ApprovalsBeforeMerge),
					OnlyAllowMergeIfPipelineSucceeds:       overrideBool(flags, "pipeline-required", cfg.Project.Settings.OnlyAllowMergeIfPipelineSucceeds),
					OnlyAllowMergeIfAllDiscussionsResolved: overrideBool(flags, "discussions-resolved-required", cfg.Project.Settings.OnlyAllowMergeIfAllDiscussionsResolved),
				},
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			created, err := api.CreateProject(client, in)
			if err != nil {
				return err
			}

			return output.Write(cmd.OutOrStdout(), output.Format(cfg.Output.Format), newProjectResult(created))
		},
	}

	registerCommonFlags(cmd)
	cmd.Flags().String("group", "", "그룹 경로 (기본값: config의 project.default_group)")
	cmd.Flags().Bool("readme", false, "README로 초기화")

	return cmd
}
