// @author Seok Kyun. Choi.
// @since 2026-08-23
package channel

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "채널 목록을 조회한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}

			types, _ := cmd.Flags().GetStringSlice("types")

			channels, err := client.ListChannels(types)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newChannelListResult(channels), nil)
		},
	}

	cmd.Flags().StringSlice("types", nil, "채널 타입, 쉼표 구분 (기본값: public_channel,private_channel)")

	return cmd
}
