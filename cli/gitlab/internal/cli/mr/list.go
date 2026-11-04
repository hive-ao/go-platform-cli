// @author Seok Kyun. Choi.
// @since 2026-07-02
package mr

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xanzy/go-gitlab"

	api "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "MR 목록을 조회한다 (--project: 프로젝트 하나, --group: 그룹 전체)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			state, _ := flags.GetString("state")
			assignee, _ := flags.GetString("assignee")
			labels, _ := flags.GetStringSlice("label")
			targetBranch, _ := flags.GetString("target-branch")
			sourceBranch, _ := flags.GetString("source-branch")
			author, _ := flags.GetString("author")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")
			orderBy, _ := flags.GetString("order-by")
			sort, _ := flags.GetString("sort")

			client, err := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)
			if err != nil {
				return err
			}

			var mrs []*gitlab.MergeRequest
			var resp *gitlab.Response

			if project, perr := cliutil.ProjectPath(flags); perr == nil {
				mrs, resp, err = api.ListMergeRequests(client, api.ListMergeRequestsInput{
					ProjectPath:  project,
					State:        state,
					Assignee:     assignee,
					Labels:       labels,
					SourceBranch: sourceBranch,
					TargetBranch: targetBranch,
					Author:       author,
					Page:         page,
					PerPage:      perPage,
					OrderBy:      orderBy,
					Sort:         sort,
				})
			} else {
				group := cliutil.OverrideString(flags, "group", cfg.Project.DefaultGroup)
				if group == "" {
					return fmt.Errorf("대상을 지정해야 합니다 (--project/GITLAB_CLI_PROJECT 또는 --group/config의 project.default_group)")
				}
				mrs, resp, err = api.ListGroupMergeRequests(client, api.ListGroupMergeRequestsInput{
					Group:        group,
					State:        state,
					Assignee:     assignee,
					Labels:       labels,
					SourceBranch: sourceBranch,
					TargetBranch: targetBranch,
					Author:       author,
					Page:         page,
					PerPage:      perPage,
					OrderBy:      orderBy,
					Sort:         sort,
				})
			}
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Total: resp.TotalItems, Page: resp.CurrentPage, PerPage: resp.ItemsPerPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMRListResult(mrs, cfg.Output.DateFormat), meta)
		},
	}

	cmd.Flags().String("group", "", "그룹 전체 MR 조회 (--project 생략 시 사용, 기본값: config의 project.default_group)")
	cmd.Flags().StringP("state", "s", "opened", "MR 상태 (opened|closed|merged|all)")
	cmd.Flags().StringP("assignee", "a", "", "담당자 username")
	cmd.Flags().StringSliceP("label", "l", nil, "라벨 필터 (쉼표 구분, 복수 가능)")
	cmd.Flags().String("target-branch", "", "대상 브랜치 필터")
	cmd.Flags().String("source-branch", "", "소스 브랜치 필터")
	cmd.Flags().String("author", "", "작성자 username")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")
	cmd.Flags().String("order-by", "created_at", "정렬 기준 (created_at|updated_at)")
	cmd.Flags().String("sort", "desc", "정렬 방향 (asc|desc)")

	return cmd
}
