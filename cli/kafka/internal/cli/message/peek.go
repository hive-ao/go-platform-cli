// @author Seok Kyun. Choi.
// @since 2026-08-23
package message

import (
	"context"

	"github.com/spf13/cobra"

	api "github.com/hive-ao/go-integrations-sdk/pkg/kafka"
	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/cliutil"
)

func newPeekCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "peek <topic>",
		Short: "토픽 메시지를 컨슈머 그룹에 join하지 않고 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			defer client.Close()

			flags := cmd.Flags()
			mode, _ := flags.GetString("mode")
			offset, _ := flags.GetInt64("offset")
			limit, _ := flags.GetInt("limit")

			var partition *int32
			if flags.Changed("partition") {
				p, _ := flags.GetInt32("partition")
				partition = &p
			}

			records, err := client.FetchRecords(context.Background(), api.FetchRequest{
				Topic:     args[0],
				Partition: partition,
				Mode:      mode,
				Offset:    offset,
				Limit:     limit,
			})
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newPeekResult(records), nil)
		},
	}

	cmd.Flags().Int32("partition", 0, "조회할 파티션 (생략 시 전체 파티션)")
	cmd.Flags().String("mode", "latest", "시작 위치: earliest|latest|offset")
	cmd.Flags().Int64("offset", 0, "시작 오프셋 (--mode offset일 때 필수)")
	cmd.Flags().Int("limit", 10, "최대 조회 개수")

	return cmd
}
