// @author Seok Kyun. Choi.
// @since 2026-07-12
package pr

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newReviewListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <pr-number>",
		Short: "PR 인라인 diff 코드리뷰 댓글 목록을 조회한다",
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
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			comments, resp, err := api.ListReviewComments(cmd.Context(), client, api.ListReviewCommentsInput{
				Owner:   owner,
				Repo:    name,
				Number:  number,
				Page:    page,
				PerPage: perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Page: resp.NextPage, PerPage: perPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newReviewCommentListResult(comments, cfg.Output.DateFormat), meta)
		},
	}

	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 50, "페이지당 항목 수")

	return cmd
}
