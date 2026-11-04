// @author Seok Kyun. Choi.
// @since 2026-07-02
package main

import (
	"os"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
