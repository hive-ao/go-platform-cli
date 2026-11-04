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

func newQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query",
		Short: "PromQL 순간 쿼리를 실행한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			datasourceUID, _ := flags.GetString("datasource")
			query, _ := flags.GetString("query")
			timeStr, _ := flags.GetString("time")

			if datasourceUID == "" {
				return fmt.Errorf("--datasource는 필수입니다")
			}
			if query == "" {
				return fmt.Errorf("--query는 필수입니다")
			}

			ts := time.Now()
			if timeStr != "" {
				ts, err = time.Parse(time.RFC3339, timeStr)
				if err != nil {
					return fmt.Errorf("--time을 파싱할 수 없습니다 (RFC3339 형식 필요): %w", err)
				}
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			result, err := client.QueryPrometheus(datasourceUID, query, ts)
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
	cmd.Flags().String("time", "", "평가 시각 (RFC3339, 생략 시 now)")

	return cmd
}
