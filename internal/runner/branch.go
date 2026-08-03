// @author Seok Kyun. Choi.
// @since 2026-08-03
package runner

import (
	"os"
	"path/filepath"
	"strings"
)

// branchLabel returns dir's current branch for display in the repo header.
// It reads .git/HEAD directly instead of shelling out to "git rev-parse
// --abbrev-ref HEAD" — across dozens of repos, avoiding one extra
// fork/exec per repo adds up. Submodules aren't a supported target (see
// docs/design.md), so a "?" is returned for anything unreadable rather
// than handling worktree-style ".git" files.
func branchLabel(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, ".git", "HEAD"))
	if err != nil {
		return "?"
	}

	content := strings.TrimSpace(string(data))
	if name, ok := strings.CutPrefix(content, "ref: refs/heads/"); ok {
		return name
	}

	// Detached HEAD: content is a raw commit hash.
	if len(content) >= 7 {
		return content[:7] + " (detached)"
	}
	return content
}
