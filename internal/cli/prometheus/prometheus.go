// @author Seok Kyun. Choi.
// @since 2026-08-23
package prometheus

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	api "gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana"
)

// NewCommand returns the `prometheus` command with its query/query-range/
// metrics/labels/label-values/metadata/series subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "prometheus",
		Short: "Grafana에 연결된 Prometheus 데이터소스를 조회한다",
	}

	cmd.AddCommand(
		newQueryCmd(), newQueryRangeCmd(), newMetricsCmd(), newLabelsCmd(),
		newLabelValuesCmd(), newMetadataCmd(), newSeriesCmd(),
	)

	return cmd
}

// queryResult is the human/JSON/YAML view of `prometheus query`/
// `prometheus query-range`. Result's shape depends on ResultType (vector/
// matrix/scalar/string); like dashboard view's full model, human mode does
// not attempt a table and points to --json/--yaml for the actual data.
type queryResult struct {
	ResultType string `json:"result_type" yaml:"result_type"`
	Result     any    `json:"result" yaml:"result"`
}

func newQueryResult(r *api.PromQueryResult) (queryResult, error) {
	var v any
	if err := json.Unmarshal(r.Data.Result, &v); err != nil {
		return queryResult{}, fmt.Errorf("Prometheus 쿼리 결과를 파싱할 수 없습니다: %w", err)
	}
	return queryResult{ResultType: r.Data.ResultType, Result: v}, nil
}

// String renders queryResult for human-mode output (used via fmt's %v).
func (r queryResult) String() string {
	return fmt.Sprintf("result_type: %s\n(전체 결과는 --json/--yaml 참고)", r.ResultType)
}

// stringListResult is the human/JSON/YAML view of a flat string list
// (metric names, label names, label values). It implements output.Tabler
// for human-mode table rendering.
type stringListResult []string

// Header implements output.Tabler.
func (l stringListResult) Header() []string {
	return []string{"VALUE"}
}

// Rows implements output.Tabler.
func (l stringListResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, v := range l {
		rows[i] = []string{v}
	}
	return rows
}

// formatMetric renders a metric label set as a single deterministic string
// (encoding/json sorts map keys), for table columns that need to show a
// whole label set in one cell.
func formatMetric(labels map[string]string) string {
	b, _ := json.Marshal(labels)
	return string(b)
}
