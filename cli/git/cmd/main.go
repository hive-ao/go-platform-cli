// @author Seok Kyun. Choi.
// @since 2026-06-07
package main

import (
	"os"

	"github.com/hive-ao/go-platform-cli/cli/git/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
