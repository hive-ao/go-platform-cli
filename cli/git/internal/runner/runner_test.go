// @author Seok Kyun. Choi.
// @since 2026-07-13
package runner

import (
	"path/filepath"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/git/internal/config"
)

func TestRunAllAgent(t *testing.T) {
	mainRepo := initTestRepo(t, "main")
	featureRepo := initTestRepo(t, "feature")
	protected := []string{"main"}

	t.Run("mixed success and blocked", func(t *testing.T) {
		results := RunAllAgent([]string{mainRepo, featureRepo}, []string{"reset", "--hard"}, protected)
		if len(results) != 2 {
			t.Fatalf("got %d results, want 2", len(results))
		}
		if !results[0].Blocked || results[0].BlockedBranch != "main" {
			t.Errorf("repo 0 (main) = %+v, want blocked on main", results[0])
		}
		if results[0].Success {
			t.Errorf("repo 0 (main) Success = true, want false (blocked)")
		}
		if !results[1].Success || results[1].Blocked {
			t.Errorf("repo 1 (feature) = %+v, want success and not blocked", results[1])
		}
	})

	t.Run("failing git command is captured without being blocked", func(t *testing.T) {
		results := RunAllAgent([]string{featureRepo}, []string{"this-is-not-a-git-command"}, protected)
		if len(results) != 1 {
			t.Fatalf("got %d results, want 1", len(results))
		}
		if results[0].Success {
			t.Errorf("Success = true, want false")
		}
		if results[0].Blocked {
			t.Errorf("Blocked = true, want false")
		}
		if results[0].Stderr == "" {
			t.Errorf("Stderr is empty, want git's error output")
		}
	})
}

func TestCloneAgent(t *testing.T) {
	parent := t.TempDir()
	runGitT(t, parent, "init", "-q", "--bare", "-b", "main", "proj.git")

	seedDir := t.TempDir()
	remoteBare := filepath.Join(parent, "proj.git")
	runGitT(t, seedDir, "clone", "-q", remoteBare, ".")
	runGitT(t, seedDir, "config", "user.email", "test@example.com")
	runGitT(t, seedDir, "config", "user.name", "test")
	runGitT(t, seedDir, "commit", "-q", "--allow-empty", "-m", "seed")
	runGitT(t, seedDir, "push", "-q", "origin", "main")

	workspace := t.TempDir()
	groups := []config.Group{{
		Name:        "test",
		BaseURL:     parent + string(filepath.Separator),
		Workspace:   workspace,
		DisablePush: true,
		Projects:    []string{"proj"},
	}}

	results := CloneAgent(groups)
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if r := results[0]; !r.Cloned || r.Skipped || !r.PushDisabled {
		t.Errorf("first clone = %+v, want Cloned=true Skipped=false PushDisabled=true", r)
	}

	results = CloneAgent(groups)
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if r := results[0]; r.Cloned || !r.Skipped {
		t.Errorf("second clone = %+v, want Cloned=false Skipped=true (already exists)", r)
	}
}
