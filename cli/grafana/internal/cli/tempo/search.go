// @author Seok Kyun. Choi.
// @since 2026-08-23
package tempo

import (
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

// traceListItem is the human/JSON/YAML view of a single entry in a trace
// search result.
type traceListItem struct {
	TraceID         string `json:"trace_id" yaml:"trace_id"`
	RootServiceName string `json:"root_service_name,omitempty" yaml:"root_service_name,omitempty"`
	RootTraceName   string `json:"root_trace_name,omitempty" yaml:"root_trace_name,omitempty"`
	DurationMs      int64  `json:"duration_ms,omitempty" yaml:"duration_ms,omitempty"`
}

// traceListResult is the human/JSON/YAML view of `tempo search`. It
// implements output.Tabler for human-mode table rendering.
type traceListResult []traceListItem

func newTraceListResult(traces []api.TraceSummary) traceListResult {
	items := make(traceListResult, len(traces))
	for i, t := range traces {
		items[i] = traceListItem{
			TraceID: t.TraceID, RootServiceName: t.RootServiceName,
			RootTraceName: t.RootTraceName, DurationMs: t.DurationMs,
		}
	}
	return items
}

// Header implements output.Tabler.
func (l traceListResult) Header() []string {
	return []string{"TRACE_ID", "ROOT_SERVICE", "ROOT_NAME", "DURATION_MS"}
}

// Rows implements output.Tabler.
func (l traceListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, t := range l {
		rows[i] = []string{t.TraceID, t.RootServiceName, t.RootTraceName, strconv.FormatInt(t.DurationMs, 10)}
	}
	return rows
}

func newSearchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "TraceQL로 트레이스를 검색한다",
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

			traces, err := client.SearchTraces(datasourceUID, query, start, end, limit)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTraceListResult(traces), nil)
		},
	}

	cmd.Flags().String("datasource", "", "Tempo 데이터소스 UID (필수)")
	cmd.Flags().String("query", "", "TraceQL 쿼리 (필수)")
	cmd.Flags().Duration("since", time.Hour, "조회 시작 시각을 now 기준 상대 시간으로 지정. --start/--end 지정 시 무시됨")
	cmd.Flags().String("start", "", "조회 시작 시각 (RFC3339). --end와 함께 지정")
	cmd.Flags().String("end", "", "조회 종료 시각 (RFC3339). --start와 함께 지정, 생략 시 now")
	cmd.Flags().Int("limit", 20, "최대 결과 수")

	return cmd
}
