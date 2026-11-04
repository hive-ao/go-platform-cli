// @author Seok Kyun. Choi.
// @since 2026-08-23
package topic

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/cliutil"
)

func newOffsetsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "offsets <name>",
		Short: "토픽 파티션별 start/end 오프셋을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			defer client.Close()

			offsets, err := client.TopicOffsets(context.Background(), args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTopicOffsetsResult(offsets), nil)
		},
	}
}
