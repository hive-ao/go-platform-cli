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

// seriesResult is the human/JSON/YAML view of `prometheus series`. It
// implements output.Tabler for human-mode table rendering — each label set
// renders as one JSON-encoded cell (label sets vary in shape, so there is
// no fixed column layout to use instead).
type seriesResult []map[string]string

// Header implements output.Tabler.
func (l seriesResult) Header() []string {
	return []string{"LABELS"}
}

// Rows implements output.Tabler.
func (l seriesResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, labels := range l {
		rows[i] = []string{formatMetric(labels)}
	}
	return rows
}

func newSeriesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "series",
		Short: "PromQL 시리즈 셀렉터로 라벨셋을 열거한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			datasourceUID, _ := flags.GetString("datasource")
			matches, _ := flags.GetStringArray("match")
			since, _ := flags.GetDuration("since")
			startStr, _ := flags.GetString("start")
			endStr, _ := flags.GetString("end")

			if datasourceUID == "" {
				return fmt.Errorf("--datasource는 필수입니다")
			}
			if len(matches) == 0 {
				return fmt.Errorf("--match는 최소 1개 필수입니다")
			}

			start, end, err := cliutil.ResolveTimeRange(since, startStr, endStr)
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			series, err := client.ListPrometheusSeries(datasourceUID, matches, start, end)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, seriesResult(series), nil)
		},
	}

	cmd.Flags().String("datasource", "", "Prometheus 데이터소스 UID (필수)")
	cmd.Flags().StringArray("match", nil, "시리즈 셀렉터, 반복 가능 (예: --match 'up{job=\"api\"}'), 최소 1개 필수")
	cmd.Flags().Duration("since", time.Hour, "조회 시작 시각을 now 기준 상대 시간으로 지정. --start/--end 지정 시 무시됨")
	cmd.Flags().String("start", "", "조회 시작 시각 (RFC3339). --end와 함께 지정")
	cmd.Flags().String("end", "", "조회 종료 시각 (RFC3339). --start와 함께 지정, 생략 시 now")

	return cmd
}
