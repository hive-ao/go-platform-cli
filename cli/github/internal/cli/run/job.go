// @author Seok Kyun. Choi.
// @since 2026-07-13
package run

import (
	"github.com/spf13/cobra"
)

// newJobCmd returns the `job` command with its view/list/rerun/log
// subcommands.
func newJobCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "job",
		Short: "GitHub Actions job을 조회·재시도·로그 조회한다",
	}

	cmd.AddCommand(newJobViewCmd(), newJobListCmd(), newJobRerunCmd(), newJobLogCmd())

	return cmd
}
