// @author Seok Kyun. Choi.
// @since 2026-07-03
package cache

import "github.com/spf13/cobra"

// NewCommand returns the `cache` command with its clear subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cache",
		Short: "프로젝트/위키 조회 캐시를 관리한다",
	}

	cmd.AddCommand(newClearCmd())

	return cmd
}
