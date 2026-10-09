// @author Seok Kyun. Choi.
// @since 2026-10-09
package main

import (
	"os"

	"github.com/hive-ao/go-cloudflare-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
