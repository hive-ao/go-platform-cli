// @author Seok Kyun. Choi.
// @since 2026-10-10
package main

import (
	"os"

	"github.com/hive-ao/go-sonar-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
