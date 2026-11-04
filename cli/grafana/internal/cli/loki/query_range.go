// @author Seok Kyun. Choi.
// @since 2026-07-19
package loki

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

func newQueryRangeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query-range",
		Short: "LogQL range 쿼리로 로그를 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			datasourceUID, _ := flags.GetString("datasource")
			query, _ := flags.GetString("query")
			since, _ := flags.GetDuration("since")
			startStr, _ := flags.GetString("start")
			endStr, _ := flags.GetString("end")
			limit, _ := flags.GetInt("limit")

			if datasourceUID == "" {
				return fmt.Errorf("--datasource는 필수입니다")
			}
			if query == "" {
				return fmt.Errorf("--query는 필수입니다")
			}

			start, end, err := cliutil.ResolveTimeRange(since, startStr, endStr)
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			result, err := client.QueryLokiRange(datasourceUID, query, start, end, limit)
			if err != nil {
				return err
			}

			entries, err := newLogEntryList(result)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, entries, nil)
		},
	}

	cmd.Flags().String("datasource", "", "Loki 데이터소스 UID (필수)")
	cmd.Flags().String("query", "", "LogQL 쿼리 (필수)")
	cmd.Flags().Duration("since", time.Hour, "조회 시작 시각을 now 기준 상대 시간으로 지정 (예: 30m, 2h). --start/--end 지정 시 무시됨")
	cmd.Flags().String("start", "", "조회 시작 시각 (RFC3339, 예: 2026-07-19T00:00:00Z). --end와 함께 지정")
	cmd.Flags().String("end", "", "조회 종료 시각 (RFC3339). --start와 함께 지정, 생략 시 now")
	cmd.Flags().Int("limit", 100, "최대 결과 수")

	return cmd
}
