// @author Seok Kyun. Choi.
// @since 2026-07-26
package commit

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "커밋 목록을 조회한다",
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
			refName, _ := flags.GetString("ref")
			path, _ := flags.GetString("path")
			author, _ := flags.GetString("author")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			commits, resp, err := api.ListCommits(client, api.ListCommitsInput{
				ProjectPath: project,
				RefName:     refName,
				Path:        path,
				Author:      author,
				Page:        page,
				PerPage:     perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newCommitListResult(commits), meta)
		},
	}

	cmd.Flags().String("ref", "", "브랜치/태그/SHA (기본값: 기본 브랜치)")
	cmd.Flags().String("path", "", "이 경로를 건드린 커밋만 조회")
	cmd.Flags().String("author", "", "작성자 필터")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}
