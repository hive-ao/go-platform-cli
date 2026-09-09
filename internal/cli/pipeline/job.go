// @author Seok Kyun. Choi.
// @since 2026-07-13
package pipeline

import (
	"github.com/spf13/cobra"
)

// newJobCmd returns the `job` command with its view/list/retry/cancel/play/
// trace subcommands.
func newJobCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "job",
		Short: "GitLab job을 조회·재시도·취소·실행·로그 조회한다",
	}

	cmd.AddCommand(newJobViewCmd(), newJobListCmd(), newJobRetryCmd(), newJobCancelCmd(), newJobPlayCmd(), newJobTraceCmd())

	return cmd
}
