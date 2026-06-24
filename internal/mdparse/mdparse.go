// @author Seok Kyun. Choi.
// @since 2026-06-24
package mdparse

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Parse reads a markdown file and returns the subject and body.
// Subject is extracted from the first "# heading" line.
// If no heading is found, the filename without extension is used as subject.
// Body is the entire file content.
func Parse(path string) (subject, body string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", fmt.Errorf("read file %s: %w", path, err)
	}
	content := string(data)
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			subject = strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
			return subject, content, nil
		}
	}
	base := filepath.Base(path)
	subject = strings.TrimSuffix(base, filepath.Ext(base))
	return subject, content, nil
}
