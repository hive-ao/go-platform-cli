// @author Seok Kyun. Choi.
// @since 2026-07-04
package organization

import "github.com/spf13/cobra"

// NewCommand returns the `organization` command with its list subcommand.
// There is no `organization get` — Dooray's Admin API exposes no
// single-organization detail endpoint, only the list.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "organization",
		Short: "조직 정보를 조회한다",
	}

	cmd.AddCommand(newListCmd())

	return cmd
}
