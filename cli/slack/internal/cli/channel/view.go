// @author Seok Kyun. Choi.
// @since 2026-08-23
package channel

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/cli/cliutil"
)

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view <channel>",
		Short: "채널 상세 정보를 조회한다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := cliutil.Connect(cmd.Flags())
			if err != nil {
				return err
			}

			chID, err := cliutil.ResolveChannel(client, args[0])
			if err != nil {
				return err
			}

			ch, err := client.GetChannel(chID)
			if err != nil {
				return err
			}

			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newChannelResult(ch), nil)
		},
	}
}
