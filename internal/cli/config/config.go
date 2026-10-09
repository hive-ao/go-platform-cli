// @author Seok Kyun. Choi.
// @since 2026-10-09
package config

import "github.com/spf13/cobra"

// NewCommand returns the `config` command with its init subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "youtube-cli 설정을 관리한다",
	}

	cmd.AddCommand(newInitCmd())

	return cmd
}
