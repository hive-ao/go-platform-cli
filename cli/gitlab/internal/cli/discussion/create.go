// @author Seok Kyun. Choi.
// @since 2026-07-02
package discussion

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <mr-iid>",
		Short: "MR diff의 특정 줄에 인라인 코드리뷰 댓글을 게시한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}
			iid, err := parseInt("MR IID", args[0])
			if err != nil {
				return err
			}

			file, _ := cmd.Flags().GetString("file")
			if file == "" {
				return fmt.Errorf("--file은 필수입니다")
			}
			line, _ := cmd.Flags().GetInt("line")
			if line <= 0 {
				return fmt.Errorf("--line은 1 이상의 정수여야 합니다")
			}
			oldFile, _ := cmd.Flags().GetString("old-file")
			oldLine, _ := cmd.Flags().GetInt("old-line")
			body, _ := cmd.Flags().GetString("body")
			if body == "" {
				return fmt.Errorf("--body는 필수입니다")
			}

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			result, err := api.CreateDiscussion(client, api.DiscussionInput{
				ProjectPath: project,
				MRIID:       iid,
				File:        file,
				Line:        line,
				OldFile:     oldFile,
				OldLine:     oldLine,
				Body:        body,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, discussionResult{
				ID:   result.ID,
				Body: result.Body,
				File: result.File,
				Line: result.Line,
			}, nil)
		},
	}

	cmd.Flags().StringP("file", "f", "", "댓글 달 파일 경로 new_path 기준 (필수)")
	cmd.Flags().IntP("line", "l", 0, "새 코드 기준 줄 번호 (필수)")
	cmd.Flags().String("old-file", "", "파일명이 변경된 경우 old_path (선택)")
	cmd.Flags().Int("old-line", 0, "삭제된 줄 번호 (선택)")
	cmd.Flags().StringP("body", "b", "", "댓글 내용 (필수)")

	return cmd
}
