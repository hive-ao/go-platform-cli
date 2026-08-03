// @author Seok Kyun. Choi.
// @since 2026-07-13
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSplitAgentFlags(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		wantAgent bool
		wantRest  []string
	}{
		{"no flags", []string{"status"}, false, []string{"status"}},
		{"agent at front", []string{"--agent", "status"}, true, []string{"status"}},
		{"agent and json at tail", []string{"status", "--agent", "--json"}, true, []string{"status"}},
		{"json without agent", []string{"status", "--json"}, false, []string{"status"}},
		{"mixed with other flags", []string{"log", "--oneline", "--agent", "-5", "--json"}, true, []string{"log", "--oneline", "-5"}},
		{"empty args", []string{}, false, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			agent, rest := splitAgentFlags(c.args)
			if agent != c.wantAgent {
				t.Errorf("splitAgentFlags(%v) agent = %v, want %v", c.args, agent, c.wantAgent)
			}
			if !reflect.DeepEqual(rest, c.wantRest) {
				t.Errorf("splitAgentFlags(%v) rest = %v, want %v", c.args, rest, c.wantRest)
			}
		})
	}
}

func TestResolveAgentMode(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"agent present", []string{"--path", ".", "status", "--agent"}, true},
		{"agent absent", []string{"--path", ".", "status"}, false},
		{"agent on clone subcommand", []string{"clone", "--agent"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resolveAgentMode(c.args); got != c.want {
				t.Errorf("resolveAgentMode(%v) = %v, want %v", c.args, got, c.want)
			}
		})
	}
}

func TestSplitPathFlag(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantPath string
		wantHas  bool
		wantRest []string
	}{
		{"no flag", []string{"status"}, "", false, []string{"status"}},
		{"empty args", []string{}, "", false, nil},
		{"path with space", []string{"--path", "./fe", "status"}, "./fe", true, []string{"status"}},
		{"path with equals", []string{"--path=./fe", "status"}, "./fe", true, []string{"status"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path, hasPath, rest, err := splitPathFlag(c.args)
			if err != nil {
				t.Fatalf("splitPathFlag(%v) error = %v", c.args, err)
			}
			if path != c.wantPath || hasPath != c.wantHas {
				t.Errorf("splitPathFlag(%v) = (%q, %v), want (%q, %v)", c.args, path, hasPath, c.wantPath, c.wantHas)
			}
			if !reflect.DeepEqual(rest, c.wantRest) {
				t.Errorf("splitPathFlag(%v) rest = %v, want %v", c.args, rest, c.wantRest)
			}
		})
	}

	t.Run("--path with no value is an error", func(t *testing.T) {
		if _, _, _, err := splitPathFlag([]string{"--path"}); err == nil {
			t.Error("splitPathFlag([--path]) error = nil, want error")
		}
	})
}

// initTestRepo creates a git repository in a temp dir with a single empty
// commit on branch "main".
func initTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGitT(t, dir, "init", "-q", "-b", "main")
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

func TestResolveTargets(t *testing.T) {
	t.Run("explicit --path behaves like discover.Find", func(t *testing.T) {
		repo := initTestRepo(t)
		repos, err := resolveTargets(repo, true)
		if err != nil {
			t.Fatalf("resolveTargets() error = %v", err)
		}
		if len(repos) != 1 || repos[0] != repo {
			t.Errorf("resolveTargets(%s, true) = %v, want [%s]", repo, repos, repo)
		}
	})

	t.Run("no --path and empty registry is an error", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		if _, err := resolveTargets("", false); err == nil {
			t.Error("resolveTargets(\"\", false) error = nil, want error (nothing registered)")
		}
	})

	t.Run("no --path falls back to the registry", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		repo := initTestRepo(t)

		regPath := filepath.Join(home, ".git-cli", "repos.yaml")
		if err := os.MkdirAll(filepath.Dir(regPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(regPath, []byte("repos:\n  - "+repo+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		repos, err := resolveTargets("", false)
		if err != nil {
			t.Fatalf("resolveTargets() error = %v", err)
		}
		if len(repos) != 1 || repos[0] != repo {
			t.Errorf("resolveTargets(\"\", false) = %v, want [%s]", repos, repo)
		}
	})

	t.Run("registry entries that no longer exist are skipped with a warning, not an error", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		repo := initTestRepo(t)
		gone := filepath.Join(home, "gone")

		regPath := filepath.Join(home, ".git-cli", "repos.yaml")
		if err := os.MkdirAll(filepath.Dir(regPath), 0o755); err != nil {
			t.Fatal(err)
		}
		content := "repos:\n  - " + repo + "\n  - " + gone + "\n"
		if err := os.WriteFile(regPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}

		repos, err := resolveTargets("", false)
		if err != nil {
			t.Fatalf("resolveTargets() error = %v", err)
		}
		if len(repos) != 1 || repos[0] != repo {
			t.Errorf("resolveTargets(\"\", false) = %v, want only [%s] (gone dir skipped)", repos, repo)
		}
	})
}
