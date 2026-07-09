// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"strconv"

	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab"
	"go-gitlab-cli/internal/cli/cliutil"
	"go-gitlab-cli/internal/config"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <group/project>",
		Short: "GitLab 프로젝트 설정을 수정한다 (--group으로 다른 그룹 이동 가능)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			// 이동 후에는 기존 "group/project" 경로가 더 이상 유효하지 않으므로,
			// 이후 호출은 반환된 프로젝트의 숫자 ID로 참조한다.
			projectRef := args[0]
			if targetGroup := cliutil.OptionalString(cmd.Flags(), "group"); targetGroup != nil {
				moved, err := api.MoveProject(client, projectRef, *targetGroup)
				if err != nil {
					return err
				}
				projectRef = strconv.Itoa(moved.ID)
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

			updated, err := api.UpdateProject(client, projectRef, in)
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
	cmd.Flags().String("group", "", "프로젝트를 이 그룹으로 이동한다 (그룹 경로)")

	return cmd
}
