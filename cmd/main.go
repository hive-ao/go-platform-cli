// @author Seok Kyun. Choi.
// @since 2026-07-02
package main

import (
	"os"

	"go-gitlab-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
