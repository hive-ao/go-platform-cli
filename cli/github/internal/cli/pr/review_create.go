// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newReviewCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <pr-number>",
		Short: "PR 리뷰를 제출한다 (인라인 댓글 포함 가능)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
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

			flags := cmd.Flags()
			event, _ := flags.GetString("event")
			body, _ := flags.GetString("body")
			rawComments, _ := flags.GetStringArray("comment")

			comments, err := parseReviewComments(rawComments)
			if err != nil {
				return err
			}

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			created, err := api.CreateReview(cmd.Context(), client, api.CreateReviewInput{
				Owner:    owner,
				Repo:     name,
				Number:   number,
				Body:     body,
				Event:    event,
				Comments: comments,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newReviewResult(created), nil)
		},
	}

	cmd.Flags().String("event", "", "APPROVE | REQUEST_CHANGES | COMMENT (필수)")
	cmd.Flags().StringP("body", "b", "", "리뷰 전체 코멘트")
	cmd.Flags().StringArray("comment", nil, "인라인 댓글 (path:line:body 형식, 반복 지정 가능)")

	_ = cmd.MarkFlagRequired("event")

	return cmd
}

// parseReviewComments parses --comment values in "path:line:body" form.
// body may itself contain colons, so only the first two are treated as
// separators.
func parseReviewComments(raw []string) ([]api.ReviewCommentInput, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	comments := make([]api.ReviewCommentInput, len(raw))
	for i, s := range raw {
		parts := strings.SplitN(s, ":", 3)
		if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
			return nil, fmt.Errorf("--comment는 path:line:body 형식이어야 합니다: %q", s)
		}
		line, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("--comment의 line은 숫자여야 합니다: %q", s)
		}
		comments[i] = api.ReviewCommentInput{Path: parts[0], Line: line, Body: parts[2]}
	}
	return comments, nil
}
