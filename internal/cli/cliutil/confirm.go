// @author Seok Kyun. Choi.
// @since 2026-07-02
package cliutil

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Confirm prompts the user with a y/N question and reports whether they
// confirmed.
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
