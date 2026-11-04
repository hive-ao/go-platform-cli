// @author Seok Kyun. Choi.
// @since 2026-07-19
package main

import (
	"os"

	"github.com/hive-ao/go-grafana-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
