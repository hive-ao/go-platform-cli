// @author Seok Kyun. Choi.
// @since 2026-07-13
package discover

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Find resolves baseDir (absolute, relative, or a glob pattern) and returns
// the absolute paths of the git repositories found within it.
//
// Each path matched by baseDir is checked directly first: if it is itself a
// git repository (a .git directory, or a .git file as in submodules and
// worktrees), it is used as-is. Otherwise its immediate subdirectories
// are scanned for git repositories (one level, not recursive).
func Find(baseDir string) ([]string, error) {
	expanded, err := ExpandHome(baseDir)
	if err != nil {
		return nil, err
	}

	matches, err := filepath.Glob(expanded)
	if err != nil {
		return nil, fmt.Errorf("잘못된 baseDir 패턴입니다: %s: %w", baseDir, err)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("baseDir와 일치하는 경로가 없습니다: %s", baseDir)
	}

	seen := make(map[string]bool)
	var repos []string
	for _, m := range matches {
		abs, err := filepath.Abs(m)
		if err != nil {
			continue
		}
		info, err := os.Stat(abs)
		if err != nil || !info.IsDir() {
			continue
		}

		if IsGitTarget(abs) {
			addRepo(&repos, seen, abs)
			continue
		}

		entries, err := os.ReadDir(abs)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			child := filepath.Join(abs, e.Name())
			if IsGitRepo(child) {
				addRepo(&repos, seen, child)
			}
		}
	}

	if len(repos) == 0 {
		return nil, fmt.Errorf("baseDir 하위에서 git 저장소를 찾지 못했습니다: %s", baseDir)
	}

	sort.Strings(repos)
	return repos, nil
}

// IsGitRepo reports whether dir contains a .git directory. Subfolder
// scanning uses this, so a nested .git file (a submodule inside a repo) is
// not mistaken for a standalone repository.
func IsGitRepo(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil && info.IsDir()
}

// IsGitTarget reports whether dir, which the user pointed at directly (--path
// or a registered path), is a git repository: its .git is a directory, or a
// file starting with "gitdir: " (submodule, git worktree).
func IsGitTarget(dir string) bool {
	gitPath := filepath.Join(dir, ".git")
	info, err := os.Stat(gitPath)
	if err != nil {
		return false
	}
	if info.IsDir() {
		return true
	}
	if !info.Mode().IsRegular() || info.Size() > 4096 {
		return false
	}
	data, err := os.ReadFile(gitPath)
	return err == nil && strings.HasPrefix(string(data), "gitdir: ")
}

func addRepo(repos *[]string, seen map[string]bool, dir string) {
	if seen[dir] {
		return
	}
	seen[dir] = true
	*repos = append(*repos, dir)
}

// ExpandHome expands a leading "~" or "~/" to the current user's home
// directory. Paths not starting with "~" are returned unchanged.
func ExpandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 확인할 수 없습니다: %w", err)
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, path[2:]), nil
}
