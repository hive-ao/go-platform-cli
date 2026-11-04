// @author Seok Kyun. Choi.
// @since 2026-08-23
package prometheus

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

// metadataRow is the human/JSON/YAML view of a single metric's metadata.
type metadataRow struct {
	Metric string `json:"metric" yaml:"metric"`
	Type   string `json:"type" yaml:"type"`
	Help   string `json:"help,omitempty" yaml:"help,omitempty"`
	Unit   string `json:"unit,omitempty" yaml:"unit,omitempty"`
}

// metadataResult is the human/JSON/YAML view of `prometheus metadata`. It
// implements output.Tabler for human-mode table rendering.
type metadataResult []metadataRow

func newMetadataResult(byMetric map[string][]api.PromMetadata) metadataResult {
	names := make([]string, 0, len(byMetric))
	for name := range byMetric {
		names = append(names, name)
	}
	sort.Strings(names)

	var rows metadataResult
	for _, name := range names {
		for _, m := range byMetric[name] {
			rows = append(rows, metadataRow{Metric: name, Type: m.Type, Help: m.Help, Unit: m.Unit})
		}
	}
	return rows
}

// Header implements output.Tabler.
func (l metadataResult) Header() []string {
	return []string{"METRIC", "TYPE", "UNIT", "HELP"}
}

// Rows implements output.Tabler.
func (l metadataResult) Rows() [][]string {
	rows := make([][]string, len(l))
	for i, m := range l {
		rows[i] = []string{m.Metric, m.Type, m.Unit, m.Help}
	}
	return rows
}

func newMetadataCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "metadata",
		Short: "메트릭 타입·설명·단위를 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			datasourceUID, _ := flags.GetString("datasource")
			metric, _ := flags.GetString("metric")
			if datasourceUID == "" {
				return fmt.Errorf("--datasource는 필수입니다")
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			byMetric, err := client.ListPrometheusMetadata(datasourceUID, metric)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newMetadataResult(byMetric), nil)
		},
	}

	cmd.Flags().String("datasource", "", "Prometheus 데이터소스 UID (필수)")
	cmd.Flags().String("metric", "", "특정 메트릭으로 좁히기 (생략 시 전체)")

	return cmd
}
