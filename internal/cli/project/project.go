// @author Seok Kyun. Choi.
// @since 2026-07-03
package project

import "github.com/spf13/cobra"

// NewCommand returns the `project` command with its list/get/create/update
// subcommands.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "두레이 프로젝트를 조회·생성한다",
	}

	cmd.AddCommand(newListCmd(), newGetCmd(), newCreateCmd(), newUpdateCmd())

	return cmd
}
