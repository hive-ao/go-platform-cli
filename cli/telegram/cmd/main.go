// @author Seok Kyun. Choi.
// @since 2026-12-10
package main

import (
	"os"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
