// @author Seok Kyun. Choi.
// @since 2026-10-09
package metadata

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	"github.com/hive-ao/go-integrations-sdk/pkg/ga4"
)

// metadataResult is the human/JSON/YAML view of `metadata`.
type metadataResult struct {
	Dimensions []ga4.FieldMetadata `json:"dimensions" yaml:"dimensions"`
	Metrics    []ga4.FieldMetadata `json:"metrics" yaml:"metrics"`
}

// Header implements output.Tabler.
func (r metadataResult) Header() []string {
	return []string{"KIND", "API_NAME", "UI_NAME", "CATEGORY"}
}

// Rows implements output.Tabler.
func (r metadataResult) Rows() [][]string {
	var rows [][]string
	for _, d := range r.Dimensions {
		rows = append(rows, []string{"dimension", d.APIName, d.UIName, d.Category})
	}
	for _, m := range r.Metrics {
		rows = append(rows, []string{"metric", m.APIName, m.UIName, m.Category})
	}
	return rows
}

// NewCommand returns the `metadata` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "metadata",
		Short: "보고서에 쓸 수 있는 차원·측정항목을 조회한다",
		Long: `보고서에 쓸 수 있는 차원·측정항목을 조회한다.
--query(이름·설명 부분 일치)나 --kind(dimension|metric) 없이 부르면 토큰을 아끼려고 API 이름만 돌려준다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			query, _ := cmd.Flags().GetString("query")
			kind, _ := cmd.Flags().GetString("kind")
			if kind != "" && kind != ga4.KindDimension && kind != ga4.KindMetric {
				return &cliutil.ArgError{Err: errors.New("--kind는 dimension 또는 metric이어야 합니다")}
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

			m, err := client.GetMetadata(ctx, prop, ga4.MetadataOptions{Query: query, Kind: kind})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg,
				metadataResult{Dimensions: m.Dimensions, Metrics: m.Metrics},
				&cliutil.Meta{Total: len(m.Dimensions) + len(m.Metrics)})
		},
	}

	cmd.Flags().String("query", "", "API 이름·UI 이름·설명 부분 일치(대소문자 무시)")
	cmd.Flags().String("kind", "", "dimension | metric (생략 시 둘 다)")

	return cmd
}
