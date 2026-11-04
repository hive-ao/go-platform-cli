// @author Seok Kyun. Choi.
// @since 2026-10-10
package main

import (
	"os"

	"github.com/hive-ao/go-platform-cli/cli/sonar/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
