// @author Seok Kyun. Choi.
// @since 2026-11-04
package main

import (
	"os"

	"github.com/hive-ao/go-platform-cli/cli/docker/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
