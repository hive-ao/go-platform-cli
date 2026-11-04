// @author Seok Kyun. Choi.
// @since 2026-07-19
package loki

import (
	"fmt"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

func newLabelValuesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "label-values <label>",
		Short: "특정 Loki 라벨의 값 목록을 조회한다",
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

			values, err := client.ListLokiLabelValues(datasourceUID, args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, stringListResult(values), nil)
		},
	}

	cmd.Flags().String("datasource", "", "Loki 데이터소스 UID (필수)")

	return cmd
}
