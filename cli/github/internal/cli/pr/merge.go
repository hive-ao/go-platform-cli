// @author Seok Kyun. Choi.
// @since 2026-07-13
package pr

import (
	"fmt"

	"github.com/google/go-github/v69/github"
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// prMergeResult is the human/JSON/YAML view of a pull request merge result.
type prMergeResult struct {
	Merged  bool   `json:"merged" yaml:"merged"`
	SHA     string `json:"sha" yaml:"sha"`
	Message string `json:"message" yaml:"message"`
}

// String renders prMergeResult for human-mode output (used via fmt's %v).
func (r prMergeResult) String() string {
	return fmt.Sprintf("Merged:  %t\nSHA:     %s\nMessage: %s", r.Merged, r.SHA, r.Message)
}

func newPRMergeResult(m *github.PullRequestMergeResult) prMergeResult {
	return prMergeResult{Merged: m.GetMerged(), SHA: m.GetSHA(), Message: m.GetMessage()}
}

func newMergeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "merge <number>",
		Short: "Pull Request를 병합한다 (되돌릴 수 없음)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "병합은 되돌릴 수 없다"); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}
			number, err := parseNumber("PR 번호", args[0])
			if err != nil {
				return err
			}

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes && !cfg.Agent.Enabled {
				ok, err := cliutil.Confirm(cmd.InOrStdin(), cmd.OutOrStdout(), fmt.Sprintf("PR #%d를 병합하시겠습니까? (되돌릴 수 없습니다)", number))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
			}

			flags := cmd.Flags()
			mergeMethod, _ := flags.GetString("merge-method")
			commitTitle, _ := flags.GetString("commit-title")
			commitMessage, _ := flags.GetString("commit-message")
			sha, _ := flags.GetString("sha")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			result, err := api.MergePullRequest(cmd.Context(), client, owner, name, number, api.MergePullRequestInput{
				MergeMethod:   mergeMethod,
				CommitTitle:   commitTitle,
				CommitMessage: commitMessage,
				SHA:           sha,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newPRMergeResult(result), nil)
		},
	}

	cmd.Flags().String("merge-method", "", "병합 방식 (merge|squash|rebase, 기본값: merge)")
	cmd.Flags().String("commit-title", "", "병합 커밋 제목")
	cmd.Flags().String("commit-message", "", "병합 커밋 메시지에 덧붙일 내용")
	cmd.Flags().String("sha", "", "병합 대상 커밋 SHA 고정 (헤드가 다르면 실패)")
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀")

	return cmd
}
