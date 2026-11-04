// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "라벨 목록을 조회한다 (--project: 프로젝트 하나, --group: 그룹 전체)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			sc, err := resolveScope(cfg, cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			search, _ := flags.GetString("search")
			withCounts, _ := flags.GetBool("with-counts")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			var results labelListResult
			var resp *gitlab.Response

			if sc.Project != "" {
				labels, r, lerr := api.ListProjectLabels(client, api.ListProjectLabelsInput{
					ProjectPath: sc.Project,
					Search:      search,
					WithCounts:  withCounts,
					Page:        page,
					PerPage:     perPage,
				})
				if lerr != nil {
					return lerr
				}
				results, resp = newLabelListResultFromProject(labels), r
			} else {
				labels, r, lerr := api.ListGroupLabels(client, api.ListGroupLabelsInput{
					Group:      sc.Group,
					Search:     search,
					WithCounts: withCounts,
					Page:       page,
					PerPage:    perPage,
				})
				if lerr != nil {
					return lerr
				}
				results, resp = newLabelListResultFromGroup(labels), r
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, results, meta)
		},
	}

	cmd.Flags().String("group", "", "그룹 전체 라벨 조회 (--project 생략 시 사용, 기본값: config의 project.default_group)")
	cmd.Flags().String("search", "", "라벨 이름 검색어")
	cmd.Flags().Bool("with-counts", false, "이슈/MR 개수 포함 여부")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}
