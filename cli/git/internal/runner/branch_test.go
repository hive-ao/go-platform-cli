// @author Seok Kyun. Choi.
// @since 2026-08-03
package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBranchLabel(t *testing.T) {
	t.Run("branch checkout", func(t *testing.T) {
		dir := initTestRepo(t, "feature")
		if got := branchLabel(dir); got != "feature" {
			t.Errorf("branchLabel(%s) = %q, want %q", dir, got, "feature")
		}
	})

	t.Run("detached HEAD", func(t *testing.T) {
		dir := initTestRepo(t, "main")
		runGitT(t, dir, "checkout", "-q", "--detach", "HEAD")
		got := branchLabel(dir)
		if len(got) < 7 || got[7:] != " (detached)" {
			t.Errorf("branchLabel(%s) = %q, want a short hash suffixed with \" (detached)\"", dir, got)
		}
	})

	t.Run("not a git repository", func(t *testing.T) {
		dir := t.TempDir()
		if got := branchLabel(dir); got != "?" {
			t.Errorf("branchLabel(%s) = %q, want \"?\"", dir, got)
		}
	})

	t.Run("worktree .git file", func(t *testing.T) {
		main := initTestRepo(t, "main")
		wt := filepath.Join(t.TempDir(), "wt")
		runGitT(t, main, "worktree", "add", "-q", "-b", "wtbranch", wt)
		if got := branchLabel(wt); got != "wtbranch" {
			t.Errorf("branchLabel(%s) = %q, want wtbranch", wt, got)
		}
	})

	t.Run("submodule-style relative gitdir", func(t *testing.T) {
		dir := t.TempDir()
		gitdir := filepath.Join(dir, "meta")
		if err := os.MkdirAll(gitdir, 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(gitdir, "HEAD"), []byte("ref: refs/heads/sub\n"), 0o644)
		os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: meta\n"), 0o644)
		if got := branchLabel(dir); got != "sub" {
			t.Errorf("branchLabel = %q, want sub", got)
		}
	})

	t.Run("dangling gitdir", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: nowhere\n"), 0o644)
		if got := branchLabel(dir); got != "?" {
			t.Errorf("branchLabel = %q, want ?", got)
		}
	})
}

func TestCurrentBranchWorktree(t *testing.T) {
	main := initTestRepo(t, "main")
	wt := filepath.Join(t.TempDir(), "wt")
	runGitT(t, main, "worktree", "add", "-q", "-b", "wtbranch", wt)
	if got := currentBranch(wt); got != "wtbranch" {
		t.Errorf("currentBranch(%s) = %q, want wtbranch", wt, got)
	}
}
