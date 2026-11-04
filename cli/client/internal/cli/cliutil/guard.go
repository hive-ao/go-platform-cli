// @author Seok Kyun. Choi.
// @since 2026-11-04
package cliutil

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

// BinName is this CLI's name in the shared allow file (pkg/guard).
const BinName = "client-cli"

// Guard keeps an irreversible operation closed unless a person allowed it in
// ~/.config/hive-cli/allow.yaml (see pkg/guard). Call it first in RunE — before
// any network access. word is appended to the command path (e.g. "DELETE" for
// "http DELETE").
func Guard(cmd *cobra.Command, word, reason string) error {
	op := guard.Op(cmd.CommandPath())
	if word != "" {
		op += " " + word
	}
	return guard.Check(BinName, op, reason)
}

// Confirm asks prompt on out and reads y/yes from in. Anything else (EOF
// included) is no.
func Confirm(in io.Reader, out io.Writer, prompt string) (bool, error) {
	if _, err := fmt.Fprintf(out, "%s [y/N] ", prompt); err != nil {
		return false, err
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}
