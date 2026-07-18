// @author Seok Kyun. Choi.
// @since 2026-07-19
package config

import "github.com/spf13/cobra"

// NewCommand returns the `config` command with its init subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "grafana-cli 설정을 관리한다",
	}

	cmd.AddCommand(newInitCmd())

	return cmd
}
