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

func newQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query",
		Short: "LogQL 순간 쿼리로 로그를 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			datasourceUID, _ := flags.GetString("datasource")
			query, _ := flags.GetString("query")
			timeStr, _ := flags.GetString("time")
			limit, _ := flags.GetInt("limit")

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

			result, err := client.QueryLoki(datasourceUID, query, ts, limit)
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
	cmd.Flags().String("time", "", "평가 시각 (RFC3339, 생략 시 now)")
	cmd.Flags().Int("limit", 100, "최대 결과 수")

	return cmd
}
