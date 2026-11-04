// @author Seok Kyun. Choi.
// @since 2026-07-02
package project

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list [group]",
		Short: "그룹의 GitLab 프로젝트 목록을 조회한다",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			group := cfg.Project.DefaultGroup
			if len(args) == 1 {
				group = args[0]
			}
			if group == "" {
				return fmt.Errorf("대상 그룹을 지정해야 합니다 (인수 또는 config의 project.default_group)")
			}

			flags := cmd.Flags()
			includeSubgroups, _ := flags.GetBool("include-subgroups")
			search, _ := flags.GetString("search")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			projects, resp, err := api.ListProjects(client, api.ListProjectsInput{
				Group:            group,
				IncludeSubgroups: includeSubgroups,
				Search:           search,
				Page:             page,
				PerPage:          perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newProjectListResult(projects), meta)
		},
	}

	cmd.Flags().Bool("include-subgroups", true, "하위 그룹 프로젝트 포함")
	cmd.Flags().String("search", "", "프로젝트명 검색")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}
