// @author Seok Kyun. Choi.
// @since 2026-07-04
package channel

import "github.com/spf13/cobra"

// NewCommand returns the `messenger channel` command with its list/members
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "channel",
		Short: "메신저 채널을 조회한다",
	}

	cmd.AddCommand(newListCmd(), newMembersCmd())

	return cmd
}
