// @author Seok Kyun. Choi.
// @since 2026-06-07
package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/syaku/go-git-cli/internal/config"
	"github.com/syaku/go-git-cli/internal/discover"
)

// EnsureGitAvailable reports an error when the git executable is not on
// PATH. exec.Command only surfaces that failure per-invocation (and runGit
// discards it, returning just a bool), so without this check a missing git
// looks like every repo silently failing instead of one clear message.
func EnsureGitAvailable() error {
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git 실행 파일을 찾을 수 없습니다: https://git-scm.com/downloads 에서 설치한 뒤 PATH에 추가하세요")
	}
	return nil
}

// RunAll executes git <args> in each of the given repository directories
// sequentially. Returns true if all repositories succeeded.
func RunAll(repos []string, args []string) bool {
	ok := true
	cwd, _ := os.Getwd()
	for _, repo := range repos {
		fmt.Printf("\n>>> %s\n", label(cwd, repo))
		if !runGit(repo, args) {
			ok = false
		}
	}
	return ok
}

// Clone clones all projects in groups using base_url + project + ".git".
// If a group's disable_push is true, push is blocked after each clone.
func Clone(groups []config.Group) bool {
	ok := true
	for _, g := range groups {
		for _, project := range g.Projects {
			dir := filepath.Join(g.Workspace, project)
			if discover.IsGitRepo(dir) {
				fmt.Printf(">>> %s (already exists, skip)\n", project)
				continue
			}
			fmt.Printf("\n>>> %s\n", project)
			url := g.BaseURL + project + ".git"
			if !runGit(g.Workspace, []string{"clone", url, project}) {
				ok = false
				continue
			}
			if g.DisablePush {
				runGit(dir, []string{"remote", "set-url", "--push", "origin", "no_push"})
				fmt.Println("    push disabled")
			}
		}
	}
	return ok
}

// label returns a path to display for repo, relative to cwd when possible.
func label(cwd, repo string) string {
	if cwd == "" {
		return repo
	}
	if rel, err := filepath.Rel(cwd, repo); err == nil {
		return rel
	}
	return repo
}

// runGit runs git <args> in dir, wiring stdout/stderr to the terminal.
// Returns true on success.
func runGit(dir string, args []string) bool {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}
