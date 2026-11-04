// @author Seok Kyun. Choi.
// @since 2026-08-23
package annotation

import (
	"time"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/grafana"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/config"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "주석을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadRequired(cmd.Flags())
			if err != nil {
				return err
			}

			flags := cmd.Flags()
			since, _ := flags.GetDuration("since")
			startStr, _ := flags.GetString("start")
			endStr, _ := flags.GetString("end")
			tags, _ := flags.GetStringArray("tag")
			limit, _ := flags.GetInt("limit")

			start, end, err := cliutil.ResolveTimeRange(since, startStr, endStr)
			if err != nil {
				return err
			}

			client := api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)

			annotations, err := client.ListAnnotations(start, end, tags, limit)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newAnnotationListResult(annotations), nil)
		},
	}

	cmd.Flags().Duration("since", time.Hour, "조회 시작 시각을 now 기준 상대 시간으로 지정 (예: 30m, 2h). --start/--end 지정 시 무시됨")
	cmd.Flags().String("start", "", "조회 시작 시각 (RFC3339). --end와 함께 지정")
	cmd.Flags().String("end", "", "조회 종료 시각 (RFC3339). --start와 함께 지정, 생략 시 now")
	cmd.Flags().StringArray("tag", nil, "태그로 필터링, 반복 가능")
	cmd.Flags().Int("limit", 100, "최대 결과 수")

	return cmd
}
