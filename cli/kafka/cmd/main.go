// @author Seok Kyun. Choi.
// @since 2026-08-23
package main

import (
	"os"

	"github.com/hive-ao/go-platform-cli/cli/kafka/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
