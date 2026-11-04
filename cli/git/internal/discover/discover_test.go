// @author Seok Kyun. Choi.
// @since 2026-10-30
package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func mkdirs(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestIsGitTarget(t *testing.T) {
	root := t.TempDir()
	dirRepo := filepath.Join(root, "dir")
	fileRepo := filepath.Join(root, "file")
	badFile := filepath.Join(root, "bad")
	plain := filepath.Join(root, "plain")
	mkdirs(t, filepath.Join(dirRepo, ".git"), fileRepo, badFile, plain)
	writeFile(t, filepath.Join(fileRepo, ".git"), "gitdir: ../.git/modules/x\n")
	writeFile(t, filepath.Join(badFile, ".git"), "not a gitdir\n")

	cases := map[string]bool{dirRepo: true, fileRepo: true, badFile: false, plain: false}
	for dir, want := range cases {
		if got := IsGitTarget(dir); got != want {
			t.Errorf("IsGitTarget(%s) = %v, want %v", dir, got, want)
		}
	}
	if IsGitRepo(fileRepo) {
		t.Error("IsGitRepo must stay directory-only")
	}
}

func TestFind(t *testing.T) {
	t.Run("direct .git file path is a repo", func(t *testing.T) {
		sub := t.TempDir()
		writeFile(t, filepath.Join(sub, ".git"), "gitdir: ../.git/modules/x\n")
		repos, err := Find(sub)
		if err != nil || len(repos) != 1 || repos[0] != sub {
			t.Errorf("Find(%s) = %v, %v; want [%s]", sub, repos, err, sub)
		}
	})

	t.Run("subfolder scan ignores .git files", func(t *testing.T) {
		root := t.TempDir()
		real := filepath.Join(root, "real")
		nested := filepath.Join(root, "nested")
		mkdirs(t, filepath.Join(real, ".git"), nested)
		writeFile(t, filepath.Join(nested, ".git"), "gitdir: ../x\n")
		repos, err := Find(root)
		if err != nil || len(repos) != 1 || repos[0] != real {
			t.Errorf("Find(%s) = %v, %v; want [%s]", root, repos, err, real)
		}
	})
}
