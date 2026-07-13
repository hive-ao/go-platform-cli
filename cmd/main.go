// @author Seok Kyun. Choi.
// @since 2026-06-07
package main

import (
	"os"

	"github.com/syaku/go-git-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
