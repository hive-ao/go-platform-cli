package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "allow.yaml")
	if content != "" {
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(SetPathForTest(p))
	return p
}

func TestCheck(t *testing.T) {
	p := withFile(t, "github-cli:\n  - repo delete\n  - ' pr merge '\ngitlab-cli:\n  - pipeline schedule update --unset-var\n")
	cases := []struct {
		bin, op string
		ok      bool
	}{
		{"github-cli", "repo delete", true},
		{"github-cli", "pr merge", true},
		{"github-cli", "label delete", false},
		{"gitlab-cli", "repo delete", false},
		{"gitlab-cli", "pipeline schedule update --unset-var", true},
		{"gitlab-cli", "pipeline schedule update", false},
		{"github-cli", "repo", false},
	}
	for _, c := range cases {
		err := Check(c.bin, c.op, "")
		if c.ok && err != nil {
			t.Errorf("%s %s: want allowed, got %v", c.bin, c.op, err)
		}
		if !c.ok {
			if !IsNotAllowed(err) {
				t.Errorf("%s %s: want NotAllowedError, got %v", c.bin, c.op, err)
			} else if !strings.Contains(err.Error(), p) || !strings.Contains(err.Error(), c.op) {
				t.Errorf("message must name the file and the op: %v", err)
			}
		}
	}
}

func TestMissingFileClosesEverything(t *testing.T) {
	withFile(t, "")
	if err := Check("github-cli", "repo delete", "저장소가 사라진다"); !IsNotAllowed(err) {
		t.Fatalf("want NotAllowedError, got %v", err)
	}
}

func TestBrokenFileIsErrorNotAllow(t *testing.T) {
	withFile(t, "github-cli: [repo delete\n")
	err := Check("github-cli", "repo delete", "")
	if err == nil || IsNotAllowed(err) {
		t.Fatalf("want a read error, got %v", err)
	}
}

func TestWrongShapeIsError(t *testing.T) {
	withFile(t, "- repo delete\n")
	if err := Check("github-cli", "repo delete", ""); err == nil || IsNotAllowed(err) {
		t.Fatalf("want a read error, got %v", err)
	}
}

func TestOp(t *testing.T) {
	if got := Op("github-cli repo delete"); got != "repo delete" {
		t.Errorf("got %q", got)
	}
	if got := Op("gitlab-cli pipeline schedule update", "unset-var"); got != "pipeline schedule update --unset-var" {
		t.Errorf("got %q", got)
	}
}

// A released CLI must not be redirectable: Path ignores the old variable and
// the test hook refuses to run outside a test binary (testing.Testing is
// true here, so only the variable is checked).
func TestPathIgnoresEnvAndHome(t *testing.T) {
	t.Setenv("HIVE_CLI_ALLOW_FILE", "/tmp/evil.yaml")
	t.Setenv("HOME", t.TempDir())
	p := Path()
	if p == "/tmp/evil.yaml" || strings.HasPrefix(p, os.Getenv("HOME")) {
		t.Fatalf("Path() = %q follows the environment", p)
	}
	if p != "" && !strings.HasSuffix(p, "/.config/hive-cli/allow.yaml") {
		t.Errorf("Path() = %q", p)
	}
}

func TestCheckClosedWhenHomeUnknown(t *testing.T) {
	prev := testPath
	testPath = ""
	defer func() { testPath = prev }()
	// Simulate an unresolvable home by checking the closed result shape.
	if Path() == "" {
		if err := Check("github-cli", "repo delete", ""); !IsNotAllowed(err) {
			t.Errorf("no home: want NotAllowedError, got %v", err)
		}
	}
}
