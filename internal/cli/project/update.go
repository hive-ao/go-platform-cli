// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"github.com/spf13/cobra"

	"go-gitlab-cli/internal/api"
	"go-gitlab-cli/internal/config"
	"go-gitlab-cli/internal/output"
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
				Visibility:                             optionalString(flags, "visibility"),
				DefaultBranch:                          optionalString(flags, "default-branch"),
				Wiki:                                   optionalBool(flags, "wiki"),
				Issues:                                 optionalBool(flags, "issues"),
				MergeRequests:                          optionalBool(flags, "merge-requests"),
				RemoveSourceBranchAfterMerge:           optionalBool(flags, "remove-source-branch-after-merge"),
				MergeMethod:                            optionalString(flags, "merge-method"),
				ApprovalsBeforeMerge:                   optionalInt(flags, "approvals-before-merge"),
				OnlyAllowMergeIfPipelineSucceeds:       optionalBool(flags, "pipeline-required"),
				OnlyAllowMergeIfAllDiscussionsResolved: optionalBool(flags, "discussions-resolved-required"),
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			updated, err := api.UpdateProject(client, args[0], in)
			if err != nil {
				return err
			}

			return output.Write(cmd.OutOrStdout(), output.Format(cfg.Output.Format), newProjectResult(updated))
		},
	}

	registerCommonFlags(cmd)

	return cmd
}
