// @author Seok Kyun. Choi.
// @since 2026-06-07
package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/syaku/go-git-cli/internal/config"
)

// Runner executes git commands across all configured projects.
type Runner struct {
	groups []config.Group
}

// New creates a Runner from groups.
func New(groups []config.Group) *Runner {
	return &Runner{groups: groups}
}

// RunAll executes git <args> in each project directory sequentially.
// Returns true if all projects succeeded.
func (r *Runner) RunAll(args []string) bool {
	ok := true
	for _, g := range r.groups {
		for _, project := range g.Projects {
			dir := filepath.Join(g.Workspace, project)
			if !isGitRepo(dir) {
				fmt.Fprintf(os.Stderr, "\n>>> %s (not a git repo, skip)\n", project)
				ok = false
				continue
			}
			fmt.Printf("\n>>> %s\n", project)
			if !runGit(dir, args) {
				ok = false
			}
		}
	}
	return ok
}

// Clone clones all projects using base_url + project + ".git".
// If disable_push is true, push is blocked after each clone.
func (r *Runner) Clone() bool {
	ok := true
	for _, g := range r.groups {
		for _, project := range g.Projects {
			dir := filepath.Join(g.Workspace, project)
			if isGitRepo(dir) {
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

func isGitRepo(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil && info.IsDir()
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
