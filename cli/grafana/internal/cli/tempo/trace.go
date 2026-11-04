// @author Seok Kyun. Choi.
// @since 2026-08-23
package tempo

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

// newTraceCmd returns the `trace` command with its view subcommand.
func newTraceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "trace",
		Short: "트레이스 단건을 조회한다",
	}

	cmd.AddCommand(newTraceViewCmd())

	return cmd
}

// traceResult is the human/JSON/YAML view of `tempo trace view`. The span
// tree is OpenTelemetry JSON and can be large, so — like dashboard view's
// full model — human mode shows only a pointer to --json/--yaml.
type traceResult struct {
	TraceID string `json:"trace_id" yaml:"trace_id"`
	Trace   any    `json:"trace" yaml:"trace"`
}

func newTraceResult(traceID string, raw json.RawMessage) (traceResult, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return traceResult{}, fmt.Errorf("트레이스를 파싱할 수 없습니다: %w", err)
	}
	return traceResult{TraceID: traceID, Trace: v}, nil
}

// String renders traceResult for human-mode output (used via fmt's %v).
func (r traceResult) String() string {
	return fmt.Sprintf("trace_id: %s\n(전체 스팬 트리는 --json/--yaml 참고)", r.TraceID)
}

func newTraceViewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "view <trace-id>",
		Short: "트레이스 상세(스팬 트리)를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			datasourceUID, _ := cmd.Flags().GetString("datasource")
			if datasourceUID == "" {
				return fmt.Errorf("--datasource는 필수입니다")
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			raw, err := client.GetTrace(datasourceUID, args[0])
			if err != nil {
				return err
			}

			result, err := newTraceResult(args[0], raw)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, result, nil)
		},
	}

	cmd.Flags().String("datasource", "", "Tempo 데이터소스 UID (필수)")

	return cmd
}
