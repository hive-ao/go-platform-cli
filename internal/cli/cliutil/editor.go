// @author Seok Kyun. Choi.
// @since 2026-07-12
package cliutil

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// BodyFromEditor opens $EDITOR (default "vi") on a temp file pre-filled with
// existing, and returns the trimmed result. Used when --body is omitted on
// comment/issue/pr create/update commands.
func BodyFromEditor(existing string) (string, error) {
	tmp, err := os.CreateTemp("", "github-cli-comment-*.md")
	if err != nil {
		return "", fmt.Errorf("임시 파일을 생성할 수 없습니다: %w", err)
	}
	defer os.Remove(tmp.Name())

	if existing != "" {
		if _, err := tmp.WriteString(existing); err != nil {
			tmp.Close()
			return "", fmt.Errorf("임시 파일에 쓸 수 없습니다: %w", err)
		}
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("임시 파일을 닫을 수 없습니다: %w", err)
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}

	cmd := exec.Command(editor, tmp.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("에디터를 실행할 수 없습니다 (%s): %w", editor, err)
	}

	content, err := os.ReadFile(tmp.Name())
	if err != nil {
		return "", fmt.Errorf("임시 파일을 읽을 수 없습니다: %w", err)
	}

	return strings.TrimSpace(string(content)), nil
}
