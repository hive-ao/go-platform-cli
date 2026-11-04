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

func newLabelsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "labels",
		Short: "Loki 라벨 이름 목록을 조회한다",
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

			labels, err := client.ListLokiLabels(datasourceUID)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, stringListResult(labels), nil)
		},
	}

	cmd.Flags().String("datasource", "", "Loki 데이터소스 UID (필수)")

	return cmd
}
