// @author Seok Kyun. Choi.
// @since 2026-07-19
package loki

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana"
	"go-grafana-cli/internal/cli/cliutil"
	"go-grafana-cli/internal/config"
)

func newQueryRangeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query-range",
		Short: "LogQL range 쿼리로 로그를 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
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

			start, end, err := resolveTimeRange(since, startStr, endStr)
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

// resolveTimeRange resolves the [start, end) range for a Loki range query.
// --start (with optional --end, defaulting to now) takes precedence over
// --since; --since alone sets start = now - since, end = now.
func resolveTimeRange(since time.Duration, startStr, endStr string) (start, end time.Time, err error) {
	now := time.Now()

	if startStr != "" {
		start, err = time.Parse(time.RFC3339, startStr)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("--start를 파싱할 수 없습니다 (RFC3339 형식 필요): %w", err)
		}
		end = now
		if endStr != "" {
			end, err = time.Parse(time.RFC3339, endStr)
			if err != nil {
				return time.Time{}, time.Time{}, fmt.Errorf("--end를 파싱할 수 없습니다 (RFC3339 형식 필요): %w", err)
			}
		}
		return start, end, nil
	}

	return now.Add(-since), now, nil
}
