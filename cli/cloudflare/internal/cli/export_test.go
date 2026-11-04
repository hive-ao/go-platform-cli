// @author Seok Kyun. Choi.
// @since 2026-10-09
package cli

import "github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/cli/cliutil"

// classifyForTest returns the agent error code and exit code for err.
func classifyForTest(err error) (string, int) {
	return cliutil.ErrorCode(err), cliutil.ExitCode(err)
}
