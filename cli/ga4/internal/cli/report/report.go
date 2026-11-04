// @author Seok Kyun. Choi.
// @since 2026-10-09
package report

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/ga4"
)

// NewCommand returns the `report` command with run, realtime and
// compatibility subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "report",
		Short: "GA4 보고서를 조회한다",
	}

	cmd.AddCommand(newRunCmd())
	cmd.AddCommand(newRealtimeCmd())
	cmd.AddCommand(newCompatibilityCmd())

	return cmd
}

type reportMetadata struct {
	CurrencyCode string `json:"currencyCode,omitempty" yaml:"currencyCode,omitempty"`
	TimeZone     string `json:"timeZone,omitempty" yaml:"timeZone,omitempty"`
}

// reportResult is the human/JSON/YAML view of a report. Columns keeps the
// requested dimension-then-metric order for the human table; it is not part
// of the JSON/YAML output.
type reportResult struct {
	Items     []map[string]string `json:"rows" yaml:"rows"`
	RowCount  int64               `json:"row_count" yaml:"row_count"`
	Truncated bool                `json:"truncated" yaml:"truncated"`
	Metadata  *reportMetadata     `json:"metadata,omitempty" yaml:"metadata,omitempty"`
	columns   []string
}

func newReportResult(r *ga4.Report, dimensions, metrics []string) reportResult {
	res := reportResult{
		Items: r.Rows, RowCount: r.RowCount, Truncated: r.Truncated,
		columns: append(append([]string{}, dimensions...), metrics...),
	}
	if res.Items == nil {
		res.Items = []map[string]string{}
	}
	if r.CurrencyCode != "" || r.TimeZone != "" {
		res.Metadata = &reportMetadata{CurrencyCode: r.CurrencyCode, TimeZone: r.TimeZone}
	}
	return res
}

// Header implements output.Tabler.
func (r reportResult) Header() []string { return r.columns }

// Rows implements output.Tabler.
func (r reportResult) Rows() [][]string {
	rows := make([][]string, len(r.Items))
	for i, row := range r.Items {
		cells := make([]string, len(r.columns))
		for j, c := range r.columns {
			cells[j] = row[c]
		}
		rows[i] = cells
	}
	return rows
}

func addFieldFlags(cmd *cobra.Command) {
	cmd.Flags().StringSlice("metrics", nil, "측정항목 API 이름, 쉼표 구분 (예: sessions,activeUsers)")
	cmd.Flags().StringSlice("dimensions", nil, "차원 API 이름, 쉼표 구분 (예: country,date)")
}

func requireMetrics(cmd *cobra.Command) ([]string, error) {
	metrics, _ := cmd.Flags().GetStringSlice("metrics")
	if len(metrics) == 0 {
		return nil, &cliutil.ArgError{Err: errors.New("--metrics는 필수입니다")}
	}
	return metrics, nil
}

func newRunCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run",
		Short: "코어 보고서를 실행한다",
		Long: `코어 보고서(runReport)를 실행한다.

날짜는 GA 문법 그대로(today·yesterday·7daysAgo·2026-10-01), 기본 7daysAgo~today.
--filter는 <차원>==<값> · <차원>=~<부분문자열> · <차원>=^<접두> 세 형식이며 반복하면 AND다.
--order-by는 <측정항목|차원>[:desc]. --limit 기본 100, 최대 1000.
결과의 row_count는 전체 행 수, truncated는 limit으로 잘렸는지다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			metrics, err := requireMetrics(cmd)
			if err != nil {
				return err
			}
			dimensions, _ := cmd.Flags().GetStringSlice("dimensions")
			start, _ := cmd.Flags().GetString("start")
			end, _ := cmd.Flags().GetString("end")
			filterExprs, _ := cmd.Flags().GetStringArray("filter")
			orderExprs, _ := cmd.Flags().GetStringSlice("order-by")
			limit, _ := cmd.Flags().GetInt64("limit")

			filters, err := parseFilters(filterExprs)
			if err != nil {
				return err
			}
			orderBy, err := parseOrderBy(orderExprs)
			if err != nil {
				return err
			}

			cfg, client, err := cliutil.Connect(cmd.Context(), cmd.Flags())
			if err != nil {
				return err
			}
			prop, err := cfg.ResolveProperty("")
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			rep, err := client.RunReport(ctx, prop, ga4.ReportOptions{
				Metrics: metrics, Dimensions: dimensions, StartDate: start, EndDate: end,
				Filters: filters, OrderBy: orderBy, Limit: limit,
			})
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newReportResult(rep, dimensions, metrics), nil)
		},
	}

	addFieldFlags(cmd)
	cmd.Flags().String("start", "7daysAgo", "시작일 (GA 문법)")
	cmd.Flags().String("end", "today", "종료일 (GA 문법)")
	cmd.Flags().StringArray("filter", nil, "차원 필터 (<차원>==<값> | =~ 부분일치 | =^ 접두), 반복하면 AND")
	cmd.Flags().StringSlice("order-by", nil, "정렬 (<측정항목|차원>[:desc]), 쉼표 구분")
	cmd.Flags().Int64("limit", ga4.DefaultLimit, "최대 행 수 (최대 1000)")

	return cmd
}

func newRealtimeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "realtime",
		Short: "실시간 보고서를 실행한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			metrics, err := requireMetrics(cmd)
			if err != nil {
				return err
			}
			dimensions, _ := cmd.Flags().GetStringSlice("dimensions")
			minutes, _ := cmd.Flags().GetInt64("minutes")
			limit, _ := cmd.Flags().GetInt64("limit")

			cfg, client, err := cliutil.Connect(cmd.Context(), cmd.Flags())
			if err != nil {
				return err
			}
			prop, err := cfg.ResolveProperty("")
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			rep, err := client.RunRealtimeReport(ctx, prop, ga4.RealtimeOptions{
				Metrics: metrics, Dimensions: dimensions, Minutes: minutes, Limit: limit,
			})
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newReportResult(rep, dimensions, metrics), nil)
		},
	}

	addFieldFlags(cmd)
	cmd.Flags().Int64("minutes", ga4.DefaultMinutes, "최근 몇 분을 볼지")
	cmd.Flags().Int64("limit", ga4.DefaultLimit, "최대 행 수 (최대 1000)")

	return cmd
}

// compatibilityResult is the human/JSON/YAML view of `report compatibility`.
type compatibilityResult struct {
	Dimensions []ga4.CompatibilityItem `json:"dimensions" yaml:"dimensions"`
	Metrics    []ga4.CompatibilityItem `json:"metrics" yaml:"metrics"`
}

// Header implements output.Tabler.
func (r compatibilityResult) Header() []string {
	return []string{"KIND", "API_NAME", "COMPATIBILITY"}
}

// Rows implements output.Tabler.
func (r compatibilityResult) Rows() [][]string {
	var rows [][]string
	for _, d := range r.Dimensions {
		rows = append(rows, []string{"dimension", d.APIName, d.Compatibility})
	}
	for _, m := range r.Metrics {
		rows = append(rows, []string{"metric", m.APIName, m.Compatibility})
	}
	return rows
}

func newCompatibilityCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "compatibility",
		Short: "차원·측정항목 조합이 함께 쓰일 수 있는지 확인한다",
		Long:  `보고서를 실행하기 전에 --metrics·--dimensions 조합 중 함께 쓸 수 없는(INCOMPATIBLE) 항목을 알려 준다.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			metrics, _ := cmd.Flags().GetStringSlice("metrics")
			dimensions, _ := cmd.Flags().GetStringSlice("dimensions")
			if len(metrics) == 0 && len(dimensions) == 0 {
				return &cliutil.ArgError{Err: errors.New("--metrics 또는 --dimensions가 필요합니다")}
			}

			cfg, client, err := cliutil.Connect(cmd.Context(), cmd.Flags())
			if err != nil {
				return err
			}
			prop, err := cfg.ResolveProperty("")
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			ctx, cancel := cliutil.Timeout(cfg)
			defer cancel()

			c, err := client.CheckCompatibility(ctx, prop, metrics, dimensions)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg,
				compatibilityResult{Dimensions: c.Dimensions, Metrics: c.Metrics}, nil)
		},
	}

	addFieldFlags(cmd)

	return cmd
}
