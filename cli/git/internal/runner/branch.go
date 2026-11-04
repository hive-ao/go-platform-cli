// @author Seok Kyun. Choi.
// @since 2026-08-03
package runner

import (
	"os"
	"path/filepath"
	"strings"
)

// branchLabel returns dir's current branch for display in the repo header.
// It reads HEAD directly instead of shelling out to "git rev-parse
// --abbrev-ref HEAD" — across dozens of repos, avoiding one extra
// fork/exec per repo adds up. When .git is a file ("gitdir: <path>", as in
// submodules and worktrees) the HEAD inside that gitdir is read; a relative
// path is resolved against dir. "?" is returned for anything unreadable.
func branchLabel(dir string) string {
	data, err := os.ReadFile(filepath.Join(headDir(dir), "HEAD"))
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

// headDir returns the directory holding dir's HEAD: dir/.git, or the target
// of dir/.git's "gitdir:" line when .git is a file.
func headDir(dir string) string {
	gitPath := filepath.Join(dir, ".git")
	info, err := os.Stat(gitPath)
	if err != nil || info.IsDir() {
		return gitPath
	}
	data, err := os.ReadFile(gitPath)
	if err != nil {
		return gitPath
	}
	target, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: ")
	if !ok {
		return gitPath
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(dir, target)
	}
	return target
}
