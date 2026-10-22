// @author Seok Kyun. Choi.
// @since 2026-10-22
package main

import (
	"os"

	"github.com/hive-ao/go-platform-cli/cli/mariadb/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
