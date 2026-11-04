// @author Seok Kyun. Choi.
// @since 2026-07-13
package mr

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newMergeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "merge <iid>",
		Short: "MR을 병합한다 (되돌릴 수 없음)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "병합은 되돌릴 수 없다"); err != nil {
				return err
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

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("MR !%d를 병합하시겠습니까? (되돌릴 수 없습니다)", iid))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}

			flags := cmd.Flags()
			squash, _ := flags.GetBool("squash")
			removeSourceBranch, _ := flags.GetBool("remove-source-branch")
			mergeCommitMessage, _ := flags.GetString("merge-commit-message")
			squashCommitMessage, _ := flags.GetString("squash-commit-message")
			sha, _ := flags.GetString("sha")
			whenPipelineSucceeds, _ := flags.GetBool("when-pipeline-succeeds")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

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
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}
