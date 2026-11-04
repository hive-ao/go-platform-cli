// @author Seok Kyun. Choi.
// @since 2026-07-13
package pipeline

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "프로젝트 파이프라인 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			project, err := cliutil.ProjectPath(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			status, _ := flags.GetString("status")
			ref, _ := flags.GetString("ref")
			sha, _ := flags.GetString("sha")
			source, _ := flags.GetString("source")
			orderBy, _ := flags.GetString("order-by")
			sort, _ := flags.GetString("sort")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			pipelines, resp, err := api.ListProjectPipelines(client, api.ListProjectPipelinesInput{
				ProjectPath: project,
				Status:      status,
				Ref:         ref,
				SHA:         sha,
				Source:      source,
				OrderBy:     orderBy,
				Sort:        sort,
				Page:        page,
				PerPage:     perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newPipelineListResult(pipelines, cfg.Output.DateFormat), meta)
		},
	}

	cmd.Flags().String("status", "", "상태 필터 (running|pending|success|failed|canceled|skipped 등)")
	cmd.Flags().String("ref", "", "브랜치/태그 필터")
	cmd.Flags().String("sha", "", "커밋 SHA 필터")
	cmd.Flags().String("source", "", "트리거 소스 필터 (push|web|schedule|api 등)")
	cmd.Flags().String("order-by", "", "정렬 기준 (id|status|ref|updated_at|user_id)")
	cmd.Flags().String("sort", "", "정렬 방향 (asc|desc)")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}
