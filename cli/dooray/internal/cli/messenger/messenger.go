// @author Seok Kyun. Choi.
// @since 2026-07-04
package messenger

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/messenger/channel"
	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/cli/messenger/message"
)

// NewCommand returns the `messenger` command with its send/dm/channel/message
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "messenger",
		Short: "두레이 메신저로 메시지를 전송·조회한다",
	}

	cmd.AddCommand(newSendCmd(), newDMCmd(), channel.NewCommand(), message.NewCommand())

	return cmd
}
