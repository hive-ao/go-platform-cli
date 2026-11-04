// @author Seok Kyun. Choi.
// @since 2026-08-23
package topic

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli/cliutil"
)

func newConfigCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "config <name>",
		Short: "토픽 설정값을 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}
			defer client.Close()

			entries, err := client.TopicConfig(context.Background(), args[0])
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTopicConfigResult(entries), nil)
		},
	}
}
