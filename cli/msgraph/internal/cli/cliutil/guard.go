// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// BinName is this CLI's name in the shared allow file (pkg/guard).
const BinName = "m365-cli"

// Guard keeps an irreversible command closed unless a person allowed it in
// ~/.config/hive-cli/allow.yaml. Call it first in RunE — before any API call.
// flag names one irreversible flag of cmd, if that is what is guarded.
func Guard(cmd *cobra.Command, reason string, flag ...string) error {
	return guard.Check(BinName, guard.Op(cmd.CommandPath(), flag...), reason)
}
