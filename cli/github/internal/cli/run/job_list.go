// @author Seok Kyun. Choi.
// @since 2026-07-13
package run

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func newJobListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <run-id>",
		Short: "워크플로우 실행 내 job 목록을 조회한다",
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
			runID, err := parseID("실행 ID", args[0])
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

			jobs, resp, err := api.ListWorkflowJobs(cmd.Context(), client, api.ListWorkflowJobsInput{
				Owner:   owner,
				Repo:    name,
				RunID:   runID,
				Page:    page,
				PerPage: perPage,
			})
			if err != nil {
				return err
			}

			meta := &cliutil.Meta{Page: resp.NextPage, PerPage: perPage}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newJobListResult(jobs.Jobs), meta)
		},
	}

	cmd.Flags().IntP("page", "p", 1, "페이지 번호")
	cmd.Flags().IntP("per-page", "P", 20, "페이지당 항목 수 (최대 100)")

	return cmd
}
