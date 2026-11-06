// @author Seok Kyun. Choi.
// @since 2026-07-13
package mr

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newMergeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "merge <iid>",
		Short: "MR을 병합한다 (기본은 fast-forward, 프로젝트 merge_method가 ff여야 한다)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			removeSourceBranch, _ := cmd.Flags().GetBool("remove-source-branch")
			if removeSourceBranch {
				if err := cliutil.Guard(cmd, "소스 브랜치가 삭제된다", "remove-source-branch"); err != nil {
					return err
				}
			}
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

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}
			allowMergeCommit, _ := cmd.Flags().GetBool("allow-merge-commit")
			if !allowMergeCommit {
				if err := requireFastForward(client, project); err != nil {
					return err
				}
			}

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("MR !%d를 병합하시겠습니까?", iid))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}

			flags := cmd.Flags()
			squash, _ := flags.GetBool("squash")
			mergeCommitMessage, _ := flags.GetString("merge-commit-message")
			squashCommitMessage, _ := flags.GetString("squash-commit-message")
			sha, _ := flags.GetString("sha")
			whenPipelineSucceeds, _ := flags.GetBool("when-pipeline-succeeds")

			merged, err := api.MergeMergeRequest(client, project, iid, api.MergeMergeRequestInput{
				Squash:                    squash,
				RemoveSourceBranch:        removeSourceBranch,
				MergeCommitMessage:        mergeCommitMessage,
				SquashCommitMessage:       squashCommitMessage,
				SHA:                       sha,
				MergeWhenPipelineSucceeds: whenPipelineSucceeds,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMRResult(merged, cfg.Output.DateFormat), nil)
		},
	}

	cmd.Flags().Bool("squash", false, "커밋을 하나로 squash해서 병합")
	cmd.Flags().Bool("remove-source-branch", false, "병합 후 소스 브랜치 삭제")
	cmd.Flags().String("merge-commit-message", "", "병합 커밋 메시지")
	cmd.Flags().String("squash-commit-message", "", "squash 커밋 메시지")
	cmd.Flags().String("sha", "", "병합 대상 커밋 SHA 고정 (헤드가 다르면 실패)")
	cmd.Flags().Bool("when-pipeline-succeeds", false, "파이프라인 성공 시 자동 병합")
	cmd.Flags().Bool("allow-merge-commit", false, "프로젝트 merge_method가 ff가 아니어도 병합 (머지 커밋이 생길 수 있음)")
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}

// requireFastForward fails unless the project merges with fast-forward, so a
// default merge never creates a merge commit.
func requireFastForward(client *gitlab.Client, project string) error {
	p, err := api.GetProject(client, project)
	if err != nil {
		return err
	}
	if p.MergeMethod == gitlab.FastForwardMerge {
		return nil
	}
	return fmt.Errorf("프로젝트 merge_method가 %q라서 fast-forward로 병합할 수 없습니다 — "+
		"프로젝트 설정(Merge method)을 Fast-forward merge로 바꾸거나, 머지 커밋을 허용하려면 --allow-merge-commit을 주세요", p.MergeMethod)
}
