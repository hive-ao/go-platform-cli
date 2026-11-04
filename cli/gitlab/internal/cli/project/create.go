// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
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
				Group:                cliutil.OverrideString(flags, "group", cfg.Project.DefaultGroup),
				Visibility:           cliutil.OverrideString(flags, "visibility", cfg.Project.Visibility),
				DefaultBranch:        cliutil.OverrideString(flags, "default-branch", cfg.Project.DefaultBranch),
				InitializeWithReadme: cliutil.OverrideBool(flags, "readme", cfg.Project.InitializeWithReadme),
				Settings: api.ProjectSettingsInput{
					Wiki:                                   cliutil.OverrideBool(flags, "wiki", cfg.Project.Settings.Wiki),
					Issues:                                 cliutil.OverrideBool(flags, "issues", cfg.Project.Settings.Issues),
					MergeRequests:                          cliutil.OverrideBool(flags, "merge-requests", cfg.Project.Settings.MergeRequests),
					RemoveSourceBranchAfterMerge:           cliutil.OverrideBool(flags, "remove-source-branch-after-merge", cfg.Project.Settings.RemoveSourceBranchAfterMerge),
					MergeMethod:                            cliutil.OverrideString(flags, "merge-method", cfg.Project.Settings.MergeMethod),
					ApprovalsBeforeMerge:                   cliutil.OverrideInt(flags, "approvals-before-merge", cfg.Project.Settings.ApprovalsBeforeMerge),
					OnlyAllowMergeIfPipelineSucceeds:       cliutil.OverrideBool(flags, "pipeline-required", cfg.Project.Settings.OnlyAllowMergeIfPipelineSucceeds),
					OnlyAllowMergeIfAllDiscussionsResolved: cliutil.OverrideBool(flags, "discussions-resolved-required", cfg.Project.Settings.OnlyAllowMergeIfAllDiscussionsResolved),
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

			if err := applyExtras(client, created.ID, cfg); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newProjectResult(created), nil)
		},
	}

	registerCommonFlags(cmd)
	cmd.Flags().String("group", "", "그룹 경로 (기본값: config의 project.default_group)")
	cmd.Flags().Bool("readme", false, "README로 초기화")

	return cmd
}
