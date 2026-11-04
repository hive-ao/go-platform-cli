// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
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
			applyConfig, _ := flags.GetBool("apply-config")

			var in api.UpdateProjectInput
			if applyConfig {
				in = configSettingsInput(flags, cfg)
			} else {
				in = api.UpdateProjectInput{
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
			}

			if in.DefaultBranch != nil {
				branch, err := skipMissingDefaultBranch(cmd, client, projectRef, *in.DefaultBranch)
				if err != nil {
					return err
				}
				in.DefaultBranch = branch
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
	cmd.Flags().Bool("apply-config", false, "config.yaml의 project.settings 값을 기본값으로 반영한다 (create와 동일, --group/--readme 등 생성 전용 항목은 제외)")

	return cmd
}

// configSettingsInput builds an UpdateProjectInput from cfg.Project (the same
// base values `project create` uses), letting explicit flags override them —
// used only when --apply-config is set. Visibility/DefaultBranch/MergeMethod
// are left untouched (nil) when both the flag and config are empty, since
// sending an empty value to the GitLab API would be rejected or would clear
// the field unintentionally.
func configSettingsInput(flags *pflag.FlagSet, cfg *config.Config) api.UpdateProjectInput {
	visibility := cliutil.OverrideString(flags, "visibility", cfg.Project.Visibility)
	defaultBranch := cliutil.OverrideString(flags, "default-branch", cfg.Project.DefaultBranch)
	mergeMethod := cliutil.OverrideString(flags, "merge-method", cfg.Project.Settings.MergeMethod)

	wiki := cliutil.OverrideBool(flags, "wiki", cfg.Project.Settings.Wiki)
	issues := cliutil.OverrideBool(flags, "issues", cfg.Project.Settings.Issues)
	mergeRequests := cliutil.OverrideBool(flags, "merge-requests", cfg.Project.Settings.MergeRequests)
	removeSourceBranch := cliutil.OverrideBool(flags, "remove-source-branch-after-merge", cfg.Project.Settings.RemoveSourceBranchAfterMerge)
	pipelineRequired := cliutil.OverrideBool(flags, "pipeline-required", cfg.Project.Settings.OnlyAllowMergeIfPipelineSucceeds)
	discussionsResolvedRequired := cliutil.OverrideBool(flags, "discussions-resolved-required", cfg.Project.Settings.OnlyAllowMergeIfAllDiscussionsResolved)
	approvalsBeforeMerge := cliutil.OverrideInt(flags, "approvals-before-merge", cfg.Project.Settings.ApprovalsBeforeMerge)

	return api.UpdateProjectInput{
		Visibility:                             nilIfEmpty(visibility),
		DefaultBranch:                          nilIfEmpty(defaultBranch),
		Wiki:                                   &wiki,
		Issues:                                 &issues,
		MergeRequests:                          &mergeRequests,
		RemoveSourceBranchAfterMerge:           &removeSourceBranch,
		MergeMethod:                            nilIfEmpty(mergeMethod),
		ApprovalsBeforeMerge:                   &approvalsBeforeMerge,
		OnlyAllowMergeIfPipelineSucceeds:       &pipelineRequired,
		OnlyAllowMergeIfAllDiscussionsResolved: &discussionsResolvedRequired,
	}
}

// skipMissingDefaultBranch checks whether branch exists in projectRef before
// GitLab's EditProject rejects the whole request over it (GitLab requires
// default_branch to already exist in the repository, e.g. before any push).
// If missing, it prints a warning and returns nil so the caller drops the
// field and still applies the rest of the update (visibility, settings,
// protected_branches/webhooks/variables) instead of failing outright.
func skipMissingDefaultBranch(cmd *cobra.Command, client *gitlab.Client, projectRef, branch string) (*string, error) {
	proj, err := api.GetProject(client, projectRef)
	if err != nil {
		return nil, err
	}

	exists, err := api.BranchExists(client, proj.ID, branch)
	if err != nil {
		return nil, err
	}
	if !exists {
		fmt.Fprintf(cmd.ErrOrStderr(), "경고: 브랜치 %q가 없어 default_branch 설정을 건너뜁니다 (%s)\n", branch, projectRef)
		return nil, nil
	}
	return &branch, nil
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
