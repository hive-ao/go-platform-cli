// @author Seok Kyun. Choi.
// @since 2026-07-19
package dashboard

import (
	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "대시보드를 검색한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			query, _ := cmd.Flags().GetString("query")

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			results, err := client.ListDashboards(query)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newDashboardListResult(results), nil)
		},
	}

	cmd.Flags().String("query", "", "제목/태그 검색어 (생략 시 전체 대시보드)")

	return cmd
}
