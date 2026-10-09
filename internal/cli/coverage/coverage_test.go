// @author Seok Kyun. Choi.
// @since 2026-10-09
package coverage

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, args ...string) string {
	t.Helper()
	cmd := NewCommand()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return out.String()
}

// newRepo builds a Go module with a committed base, a committed change, an
// uncommitted change and an untracked file, plus a coverprofile that skips
// some of the changed lines.
func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	write(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.25\n")
	write(t, filepath.Join(dir, "a.go"), "package m\n\nfunc A() int {\n\treturn 1\n}\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-qm", "base")
	git(t, dir, "tag", "base")
	write(t, filepath.Join(dir, "a.go"), "package m\n\nfunc A() int {\n\treturn 1\n}\n\nfunc B() int {\n\treturn 2\n}\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-qm", "add B")
	write(t, filepath.Join(dir, "a.go"), "package m\n\nfunc A() int {\n\treturn 1\n}\n\nfunc B() int {\n\treturn 2\n}\n\nfunc C() int {\n\treturn 3\n}\n")
	write(t, filepath.Join(dir, "n.go"), "package m\n\nfunc N() int {\n\treturn 4\n}\n")
	write(t, filepath.Join(dir, "cover.out"), strings.Join([]string{
		"mode: set",
		"example.com/m/a.go:3.14,5.2 1 1",
		"example.com/m/a.go:7.14,9.2 1 0",
		"example.com/m/a.go:11.14,13.2 1 0",
		"example.com/m/n.go:3.14,5.2 1 0",
		"",
	}, "\n"))
	return dir
}

func TestSummary(t *testing.T) {
	dir := newRepo(t)
	out := run(t, "summary", "--path", dir)
	if !strings.Contains(out, "전체 줄 커버리지") || !strings.Contains(out, "a.go") {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestUncoveredCombinesCommittedUncommittedAndUntracked(t *testing.T) {
	dir := newRepo(t)
	out := run(t, "uncovered", "--path", dir, "--base", "base", "--json")
	var got struct {
		Uncovered int `json:"uncovered"`
		Files     []struct {
			Path   string `json:"path"`
			Ranges string `json:"ranges"`
		} `json:"files"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	ranges := map[string]string{}
	for _, f := range got.Files {
		ranges[f.Path] = f.Ranges
	}
	// B (committed) and C (uncommitted) are in a.go; N is untracked; profile blocks span whole functions.
	if ranges["a.go"] != "7-9, 11-13" || ranges["n.go"] != "3-5" {
		t.Fatalf("ranges = %v", ranges)
	}
}

func TestUncoveredUnknownBase(t *testing.T) {
	dir := newRepo(t)
	cmd := NewCommand()
	cmd.SetArgs([]string{"uncovered", "--path", dir, "--base", "origin/nope"})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "--base") {
		t.Fatalf("err = %v", err)
	}
}

func TestNoReportHint(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	cmd := NewCommand()
	cmd.SetArgs([]string{"summary", "--path", dir})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "먼저 만든다") {
		t.Fatalf("err = %v", err)
	}
}
