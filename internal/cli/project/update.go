// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"github.com/spf13/cobra"

	"go-gitlab-cli/internal/api"
	"go-gitlab-cli/internal/cli/cliutil"
	"go-gitlab-cli/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <group/project>",
		Short: "GitLab 프로젝트 설정을 수정한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			in := api.UpdateProjectInput{
				Visibility:                             cliutil.OptionalString(flags, "visibility"),
				DefaultBranch:                          cliutil.OptionalString(flags, "default-branch"),
				Wiki:                                   cliutil.OptionalBool(flags, "wiki"),
				Issues:                                 cliutil.OptionalBool(flags, "issues"),
				MergeRequests:                          cliutil.OptionalBool(flags, "merge-requests"),
				RemoveSourceBranchAfterMerge:           cliutil.OptionalBool(flags, "remove-source-branch-after-merge"),
				MergeMethod:                            cliutil.OptionalString(flags, "merge-method"),
				ApprovalsBeforeMerge:                   cliutil.OptionalInt(flags, "approvals-before-merge"),
				OnlyAllowMergeIfPipelineSucceeds:       cliutil.OptionalBool(flags, "pipeline-required"),
				OnlyAllowMergeIfAllDiscussionsResolved: cliutil.OptionalBool(flags, "discussions-resolved-required"),
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			updated, err := api.UpdateProject(client, args[0], in)
			if err != nil {
				return err
			}

			if err := applyExtras(client, updated.ID, cfg); err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newProjectResult(updated), nil)
		},
	}

	registerCommonFlags(cmd)

	return cmd
}
