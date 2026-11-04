// @author Seok Kyun. Choi.
// @since 2026-08-23
package prometheus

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
		Short: "PromQL range 쿼리를 실행한다",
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
			step, _ := flags.GetDuration("step")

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

			result, err := client.QueryPrometheusRange(datasourceUID, query, start, end, step)
			if err != nil {
				return err
			}

			out, err := newQueryResult(result)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, out, nil)
		},
	}

	cmd.Flags().String("datasource", "", "Prometheus 데이터소스 UID (필수)")
	cmd.Flags().String("query", "", "PromQL 쿼리 (필수)")
	cmd.Flags().Duration("since", time.Hour, "조회 시작 시각을 now 기준 상대 시간으로 지정 (예: 30m, 2h). --start/--end 지정 시 무시됨")
	cmd.Flags().String("start", "", "조회 시작 시각 (RFC3339). --end와 함께 지정")
	cmd.Flags().String("end", "", "조회 종료 시각 (RFC3339). --start와 함께 지정, 생략 시 now")
	cmd.Flags().Duration("step", 15*time.Second, "쿼리 해상도 (예: 15s, 1m). 구간이 길면 크게 잡아야 포인트 수가 과도해지지 않는다")

	return cmd
}
