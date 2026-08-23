// @author Seok Kyun. Choi.
// @since 2026-08-23
package main

import (
	"os"

	"go-kafka-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
