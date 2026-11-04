// @author Seok Kyun. Choi.
// @since 2026-08-03
package registry

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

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

func TestListMissingFile(t *testing.T) {
	regPath := filepath.Join(t.TempDir(), "repos.yaml")
	repos, err := List(regPath)
	if err != nil {
		t.Fatalf("List() error = %v, want nil", err)
	}
	if repos != nil {
		t.Errorf("List() = %v, want nil (no file yet)", repos)
	}
}

func TestAddAndList(t *testing.T) {
	regPath := filepath.Join(t.TempDir(), "repos.yaml")
	repoA := initTestRepo(t)
	repoB := initTestRepo(t)

	added, err := Add(regPath, repoA)
	if err != nil {
		t.Fatalf("Add(repoA) error = %v", err)
	}
	if len(added) != 1 || added[0] != repoA {
		t.Errorf("Add(repoA) = %v, want [%s]", added, repoA)
	}

	added, err = Add(regPath, repoA)
	if err != nil {
		t.Fatalf("Add(repoA) again error = %v", err)
	}
	if len(added) != 0 {
		t.Errorf("Add(repoA) again = %v, want no new entries (already registered)", added)
	}

	added, err = Add(regPath, repoB)
	if err != nil {
		t.Fatalf("Add(repoB) error = %v", err)
	}
	if len(added) != 1 || added[0] != repoB {
		t.Errorf("Add(repoB) = %v, want [%s]", added, repoB)
	}

	repos, err := List(regPath)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(repos) != 2 {
		t.Fatalf("List() = %v, want 2 entries", repos)
	}
}

func TestAddGlob(t *testing.T) {
	parent := t.TempDir()
	repoA := filepath.Join(parent, "a")
	repoB := filepath.Join(parent, "b")
	if err := os.Mkdir(repoA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(repoB, 0o755); err != nil {
		t.Fatal(err)
	}
	runGitT(t, repoA, "init", "-q")
	runGitT(t, repoB, "init", "-q")

	regPath := filepath.Join(t.TempDir(), "repos.yaml")
	added, err := Add(regPath, filepath.Join(parent, "*"))
	if err != nil {
		t.Fatalf("Add(glob) error = %v", err)
	}
	if len(added) != 2 {
		t.Fatalf("Add(glob) = %v, want 2 entries", added)
	}
}

func TestRemove(t *testing.T) {
	regPath := filepath.Join(t.TempDir(), "repos.yaml")
	repoA := initTestRepo(t)

	if _, err := Add(regPath, repoA); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	removed, err := Remove(regPath, repoA)
	if err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	if !removed {
		t.Errorf("Remove(repoA) = false, want true")
	}

	repos, err := List(regPath)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(repos) != 0 {
		t.Errorf("List() after remove = %v, want empty", repos)
	}
}

func TestRemoveNotRegistered(t *testing.T) {
	regPath := filepath.Join(t.TempDir(), "repos.yaml")
	removed, err := Remove(regPath, t.TempDir())
	if err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	if removed {
		t.Errorf("Remove() of unregistered path = true, want false")
	}
}

func TestRemoveOfDeletedDirectory(t *testing.T) {
	regPath := filepath.Join(t.TempDir(), "repos.yaml")
	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	runGitT(t, gone, "init", "-q")

	if _, err := Add(regPath, gone); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}

	removed, err := Remove(regPath, gone)
	if err != nil {
		t.Fatalf("Remove() of a deleted directory should still succeed, got error = %v", err)
	}
	if !removed {
		t.Errorf("Remove() of a deleted (but registered) directory = false, want true")
	}
}

func TestFilterExisting(t *testing.T) {
	repoA := initTestRepo(t)
	missing := filepath.Join(t.TempDir(), "does-not-exist")

	existing, gone := FilterExisting([]string{repoA, missing})
	if len(existing) != 1 || existing[0] != repoA {
		t.Errorf("FilterExisting existing = %v, want [%s]", existing, repoA)
	}
	if len(gone) != 1 || gone[0] != missing {
		t.Errorf("FilterExisting missing = %v, want [%s]", gone, missing)
	}
}

func TestFilterExistingGitFile(t *testing.T) {
	sub := t.TempDir()
	if err := os.WriteFile(filepath.Join(sub, ".git"), []byte("gitdir: ../.git/modules/x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	existing, gone := FilterExisting([]string{sub})
	if len(existing) != 1 || len(gone) != 0 {
		t.Errorf("FilterExisting = %v, %v; want submodule path kept", existing, gone)
	}
}
