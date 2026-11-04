// @author Seok Kyun. Choi.
// @since 2026-07-16
package workflow

import "github.com/spf13/cobra"

// NewCommand returns the `workflow` command with its list subcommand.
// Workflows can only be created/edited from the Dooray web UI — the API is
// read-only, so this package (unlike tag) only ever has one subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workflow",
		Short: "프로젝트 워크플로(상태) 목록을 조회한다",
	}

	cmd.AddCommand(newListCmd())

	return cmd
}
