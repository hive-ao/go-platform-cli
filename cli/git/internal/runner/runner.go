// @author Seok Kyun. Choi.
// @since 2026-06-07
package runner

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/hive-ao/go-platform-cli/cli/git/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/git/internal/discover"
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
//
// If args is a force/delete push (see isForceOrDeletePush), each repo is
// checked against protectedBranches first; a repo whose push target is
// protected is skipped and reported as blocked instead of being run —
// use git directly against that one repo when it's really intended.
func RunAll(repos []string, args []string, protectedBranches []string) bool {
	ok := true
	cwd, _ := os.Getwd()
	protected := toSet(protectedBranches)
	for _, repo := range repos {
		header := repoHeader(cwd, repo)
		if blocked, branch := blockedByPushGuard(repo, args, protected); blocked {
			fmt.Fprintf(os.Stderr, "\n%s (차단됨: %s 브랜치로의 강제/삭제 push는 git-cli로 실행할 수 없습니다 — 해당 저장소에서 직접 git을 실행하세요)\n", header, branch)
			ok = false
			continue
		}
		if blocked, branch := blockedByLocalGuard(repo, args, protected); blocked {
			fmt.Fprintf(os.Stderr, "\n%s (차단됨: %s 브랜치를 대상으로 한 위험한 로컬 명령(reset --hard/clean -f/branch -D)은 git-cli로 실행할 수 없습니다 — 해당 저장소에서 직접 git을 실행하세요)\n", header, branch)
			ok = false
			continue
		}
		fmt.Printf("\n%s\n", header)
		if !runGit(repo, args) {
			ok = false
		}
	}
	return ok
}

// RepoResult is one repository's outcome from RunAllAgent.
type RepoResult struct {
	Repo          string `json:"repo"`
	Success       bool   `json:"success"`
	Blocked       bool   `json:"blocked,omitempty"`
	BlockedBranch string `json:"blocked_branch,omitempty"`
	Stdout        string `json:"stdout,omitempty"`
	Stderr        string `json:"stderr,omitempty"`
}

// RunAllAgent is RunAll's agent-mode counterpart: instead of streaming
// output to the terminal and aborting the overall exit status on any
// per-repo failure, it captures every repository's outcome (success,
// blocked, or failed) and returns them all. A partial failure never hides
// the results of repos that succeeded — see docs/work-20260713-2.md.
func RunAllAgent(repos []string, args []string, protectedBranches []string) []RepoResult {
	cwd, _ := os.Getwd()
	protected := toSet(protectedBranches)
	results := make([]RepoResult, 0, len(repos))
	for _, repo := range repos {
		lbl := label(cwd, repo)
		if blocked, branch := blockedByPushGuard(repo, args, protected); blocked {
			results = append(results, RepoResult{
				Repo: lbl, Blocked: true, BlockedBranch: branch,
				Stderr: fmt.Sprintf("%s 브랜치로의 강제/삭제 push는 git-cli로 실행할 수 없습니다 — 해당 저장소에서 직접 git을 실행하세요", branch),
			})
			continue
		}
		if blocked, branch := blockedByLocalGuard(repo, args, protected); blocked {
			results = append(results, RepoResult{
				Repo: lbl, Blocked: true, BlockedBranch: branch,
				Stderr: fmt.Sprintf("%s 브랜치를 대상으로 한 위험한 로컬 명령(reset --hard/clean -f/branch -D)은 git-cli로 실행할 수 없습니다 — 해당 저장소에서 직접 git을 실행하세요", branch),
			})
			continue
		}
		stdout, stderr, success := runGitCaptured(repo, args)
		results = append(results, RepoResult{Repo: lbl, Success: success, Stdout: stdout, Stderr: stderr})
	}
	return results
}

func toSet(list []string) map[string]bool {
	m := make(map[string]bool, len(list))
	for _, b := range list {
		m[b] = true
	}
	return m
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

// CloneResult is one project's outcome from CloneAgent.
type CloneResult struct {
	Group        string `json:"group,omitempty"`
	Project      string `json:"project"`
	Cloned       bool   `json:"cloned"`
	Skipped      bool   `json:"skipped,omitempty"`
	PushDisabled bool   `json:"push_disabled,omitempty"`
	Stderr       string `json:"stderr,omitempty"`
}

// CloneAgent is Clone's agent-mode counterpart: captures each project's
// outcome instead of streaming to the terminal.
func CloneAgent(groups []config.Group) []CloneResult {
	var results []CloneResult
	for _, g := range groups {
		for _, project := range g.Projects {
			dir := filepath.Join(g.Workspace, project)
			if discover.IsGitRepo(dir) {
				results = append(results, CloneResult{Group: g.Name, Project: project, Skipped: true})
				continue
			}
			url := g.BaseURL + project + ".git"
			_, stderr, success := runGitCaptured(g.Workspace, []string{"clone", url, project})
			if !success {
				results = append(results, CloneResult{Group: g.Name, Project: project, Stderr: stderr})
				continue
			}
			result := CloneResult{Group: g.Name, Project: project, Cloned: true}
			if g.DisablePush {
				runGitCaptured(dir, []string{"remote", "set-url", "--push", "origin", "no_push"})
				result.PushDisabled = true
			}
			results = append(results, result)
		}
	}
	return results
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

// repoHeader formats RunAll's per-repo terminal header: the repo's path
// (relative to cwd when possible) and its current branch. Agent mode
// (RunAllAgent) doesn't use this — its RepoResult carries no path/branch
// fields, only the "repo" label used today.
func repoHeader(cwd, repo string) string {
	return fmt.Sprintf("📁 %s | ⎇ %s", label(cwd, repo), branchLabel(repo))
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

// runGitCaptured runs git <args> in dir like runGit, but captures
// stdout/stderr instead of streaming them to the terminal — used by the
// agent-mode counterparts (RunAllAgent, CloneAgent) to return results as
// structured data.
func runGitCaptured(dir string, args []string) (stdout, stderr string, success bool) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	return outBuf.String(), errBuf.String(), err == nil
}
