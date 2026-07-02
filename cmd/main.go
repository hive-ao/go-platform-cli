// @author Seok Kyun. Choi.
// @since 2026-07-02
package main

import (
	"fmt"
	"os"

	"go-gitlab-cli/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
