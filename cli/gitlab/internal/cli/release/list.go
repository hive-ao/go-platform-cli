// @author Seok Kyun. Choi.
// @since 2026-07-26
package release

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "릴리스 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, cfg, err := newClient(cmd)
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			orderBy, _ := flags.GetString("order-by")
			sort, _ := flags.GetString("sort")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			releases, resp, err := api.ListReleases(client, api.ListReleasesInput{
				ProjectPath: project,
				OrderBy:     orderBy,
				Sort:        sort,
				Page:        page,
				PerPage:     perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newReleaseListResult(releases), meta)
		},
	}

	cmd.Flags().String("order-by", "", "정렬 기준 (released_at|created_at)")
	cmd.Flags().String("sort", "", "정렬 방향 (asc|desc)")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}
