// @author Seok Kyun. Choi.
// @since 2026-08-03
package runner

import "testing"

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
}
