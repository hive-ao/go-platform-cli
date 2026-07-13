// @author Seok Kyun. Choi.
// @since 2026-07-13
package runner

import (
	"os/exec"
	"testing"
)

func TestIsResetHard(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"reset --hard", []string{"reset", "--hard"}, true},
		{"reset --hard with commit", []string{"reset", "--hard", "HEAD~1"}, true},
		{"reset --soft", []string{"reset", "--soft"}, false},
		{"reset no flag", []string{"reset"}, false},
		{"not reset", []string{"status"}, false},
		{"empty args", []string{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isResetHard(c.args); got != c.want {
				t.Errorf("isResetHard(%v) = %v, want %v", c.args, got, c.want)
			}
		})
	}
}

func TestIsForceClean(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"clean -f", []string{"clean", "-f"}, true},
		{"clean -fd", []string{"clean", "-fd"}, true},
		{"clean -fdx", []string{"clean", "-fdx"}, true},
		{"clean --force", []string{"clean", "--force"}, true},
		{"clean no force", []string{"clean"}, false},
		{"clean -n dry run", []string{"clean", "-n"}, false},
		{"clean -d no force", []string{"clean", "-d"}, false},
		{"not clean", []string{"status"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isForceClean(c.args); got != c.want {
				t.Errorf("isForceClean(%v) = %v, want %v", c.args, got, c.want)
			}
		})
	}
}

func TestIsForceBranchDelete(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"branch -D single", []string{"branch", "-D", "main"}, true},
		{"branch -D multiple", []string{"branch", "-D", "main", "feature"}, true},
		{"branch --delete --force", []string{"branch", "--delete", "--force", "main"}, true},
		{"branch --delete no force", []string{"branch", "--delete", "main"}, false},
		{"branch -d lowercase", []string{"branch", "-d", "main"}, false},
		{"branch --force no delete", []string{"branch", "--force", "main"}, false},
		{"branch list", []string{"branch"}, false},
		{"not branch", []string{"status"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isForceBranchDelete(c.args); got != c.want {
				t.Errorf("isForceBranchDelete(%v) = %v, want %v", c.args, got, c.want)
			}
		})
	}
}

func TestBranchDeleteTargets(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"single target", []string{"branch", "-D", "main"}, []string{"main"}},
		{"multiple targets", []string{"branch", "-D", "main", "feature"}, []string{"main", "feature"}},
		{"no targets", []string{"branch", "-D"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := branchDeleteTargets(c.args)
			if len(got) != len(c.want) {
				t.Fatalf("branchDeleteTargets(%v) = %v, want %v", c.args, got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("branchDeleteTargets(%v) = %v, want %v", c.args, got, c.want)
				}
			}
		})
	}
}

// initTestRepo creates a git repository in a temp dir, checked out on
// branch, with a single empty commit so currentBranch() has a HEAD to
// resolve.
func initTestRepo(t *testing.T, branch string) string {
	t.Helper()
	dir := t.TempDir()
	runGitT(t, dir, "init", "-q", "-b", branch)
	runGitT(t, dir, "config", "user.email", "test@example.com")
	runGitT(t, dir, "config", "user.name", "test")
	runGitT(t, dir, "commit", "-q", "--allow-empty", "-m", "initial")
	return dir
}

func runGitT(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}

func TestBlockedByLocalGuard(t *testing.T) {
	protected := map[string]bool{"main": true, "develop": true}

	t.Run("reset --hard on protected branch is blocked", func(t *testing.T) {
		dir := initTestRepo(t, "main")
		blocked, branch := blockedByLocalGuard(dir, []string{"reset", "--hard"}, protected)
		if !blocked || branch != "main" {
			t.Errorf("blockedByLocalGuard() = (%v, %q), want (true, \"main\")", blocked, branch)
		}
	})

	t.Run("reset --hard on non-protected branch is allowed", func(t *testing.T) {
		dir := initTestRepo(t, "feature")
		blocked, _ := blockedByLocalGuard(dir, []string{"reset", "--hard"}, protected)
		if blocked {
			t.Errorf("blockedByLocalGuard() blocked = true, want false")
		}
	})

	t.Run("clean -fd on protected branch is blocked", func(t *testing.T) {
		dir := initTestRepo(t, "develop")
		blocked, branch := blockedByLocalGuard(dir, []string{"clean", "-fd"}, protected)
		if !blocked || branch != "develop" {
			t.Errorf("blockedByLocalGuard() = (%v, %q), want (true, \"develop\")", blocked, branch)
		}
	})

	t.Run("branch -D targeting a protected branch is blocked regardless of current branch", func(t *testing.T) {
		dir := initTestRepo(t, "feature")
		blocked, branch := blockedByLocalGuard(dir, []string{"branch", "-D", "main"}, protected)
		if !blocked || branch != "main" {
			t.Errorf("blockedByLocalGuard() = (%v, %q), want (true, \"main\")", blocked, branch)
		}
	})

	t.Run("branch -D targeting a non-protected branch is allowed", func(t *testing.T) {
		dir := initTestRepo(t, "feature")
		blocked, _ := blockedByLocalGuard(dir, []string{"branch", "-D", "featureX"}, protected)
		if blocked {
			t.Errorf("blockedByLocalGuard() blocked = true, want false")
		}
	})

	t.Run("non-dangerous command is never blocked", func(t *testing.T) {
		dir := initTestRepo(t, "main")
		blocked, _ := blockedByLocalGuard(dir, []string{"status"}, protected)
		if blocked {
			t.Errorf("blockedByLocalGuard() blocked = true, want false")
		}
	})

	t.Run("guard decisions are independent per repository", func(t *testing.T) {
		protectedDir := initTestRepo(t, "main")
		featureDir := initTestRepo(t, "feature")

		blocked, _ := blockedByLocalGuard(protectedDir, []string{"reset", "--hard"}, protected)
		if !blocked {
			t.Errorf("protected repo: blockedByLocalGuard() blocked = false, want true")
		}
		blocked, _ = blockedByLocalGuard(featureDir, []string{"reset", "--hard"}, protected)
		if blocked {
			t.Errorf("feature repo: blockedByLocalGuard() blocked = true, want false")
		}
	})
}
