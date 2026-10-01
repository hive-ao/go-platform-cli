// @author Seok Kyun. Choi.
// @since 2026-08-23
package main

import (
	"os"

	"github.com/hive-ao/go-slack-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
