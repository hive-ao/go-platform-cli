// @author Seok Kyun. Choi.
// @since 2026-07-13
package run

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "레포 전체 워크플로우 실행 이력을 조회한다",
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
			status, _ := flags.GetString("status")
			branch, _ := flags.GetString("branch")
			event, _ := flags.GetString("event")
			actor, _ := flags.GetString("actor")
			page, _ := flags.GetInt("page")
			perPage, _ := flags.GetInt("per-page")

			client, err := api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)
			if err != nil {
				return err
			}

			runs, resp, err := api.ListWorkflowRuns(cmd.Context(), client, api.ListWorkflowRunsInput{
				Owner:   owner,
				Repo:    name,
				Status:  status,
				Branch:  branch,
				Event:   event,
				Actor:   actor,
				Page:    page,
				PerPage: perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Page: resp.NextPage, PerPage: perPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newRunListResult(runs.WorkflowRuns), meta)
		},
	}

	cmd.Flags().String("status", "", "상태 필터 (queued|in_progress|completed 등)")
	cmd.Flags().String("branch", "", "브랜치 필터")
	cmd.Flags().String("event", "", "트리거 이벤트 필터 (push|pull_request|schedule 등)")
	cmd.Flags().String("actor", "", "실행을 트리거한 사용자 필터")
	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}
