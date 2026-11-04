// @author Seok Kyun. Choi.
// @since 2026-07-12
package issue

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "저장소의 이슈 목록을 조회한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			owner, name, err := cliutil.RepoRef(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			state, _ := flags.GetString("state")
			assignee, _ := flags.GetString("assignee")
			labels, _ := flags.GetStringSlice("label")
			milestone, _ := flags.GetString("milestone")
			creator, _ := flags.GetString("creator")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")
			sort, _ := flags.GetString("sort")
			direction, _ := flags.GetString("direction")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			issues, resp, err := api.ListIssues(cmd.Context(), client, api.ListIssuesInput{
				Owner:     owner,
				Repo:      name,
				State:     state,
				Labels:    labels,
				Milestone: milestone,
				Assignee:  assignee,
				Creator:   creator,
				Sort:      sort,
				Direction: direction,
				Page:      page,
				PerPage:   perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Page: resp.NextPage, PerPage: perPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newIssueListResult(issues, owner+"/"+name, cfg.Output.DateFormat), meta)
		},
	}

	cmd.Flags().StringP("state", "s", "open", "이슈 상태 (open|closed|all)")
	cmd.Flags().StringP("assignee", "a", "", "담당자 username")
	cmd.Flags().StringSliceP("label", "l", nil, "라벨 필터 (쉼표 구분, 복수 가능)")
	cmd.Flags().String("milestone", "", "마일스톤 필터 (번호, '*', 'none')")
	cmd.Flags().String("creator", "", "작성자 username")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")
	cmd.Flags().String("sort", "created", "정렬 기준 (created|updated|comments)")
	cmd.Flags().String("direction", "desc", "정렬 방향 (asc|desc)")

	return cmd
}
