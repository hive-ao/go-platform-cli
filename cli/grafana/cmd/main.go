// @author Seok Kyun. Choi.
// @since 2026-07-19
package main

import (
	"os"

	"github.com/hive-ao/go-platform-cli/cli/grafana/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
