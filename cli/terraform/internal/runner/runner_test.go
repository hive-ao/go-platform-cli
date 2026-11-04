// @author Seok Kyun. Choi.
// @since 2026-11-04
package runner

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestArgv(t *testing.T) {
	r := &Runner{Bin: "terraform", Dir: "infra"}
	got := strings.Join(r.Argv(Spec{Sub: []string{"plan"}, Input: true, JSON: true, Args: []string{"-out=p", "-var=a=1"}}), " ")
	if want := "-chdir=infra plan -no-color -input=false -json -out=p -var=a=1"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	r.Dir = ""
	got = strings.Join(r.Argv(Spec{Sub: []string{"state", "list"}}), " ")
	if want := "state list -no-color"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestResolve(t *testing.T) {
	t.Setenv(EnvBin, filepath.Join(t.TempDir(), "missing"))
	_, err := Resolve("")
	var nf *NotFoundError
	if !errors.As(err, &nf) || !strings.Contains(nf.Bin, "missing") {
		t.Errorf("환경변수 경로가 없으면 NotFoundError: %v", err)
	}
	_, err = Resolve("/nonexistent/tf")
	if !errors.As(err, &nf) || nf.Bin != "/nonexistent/tf" {
		t.Errorf("플래그가 환경변수보다 앞선다: %v", err)
	}
	t.Setenv(EnvBin, "")
	t.Setenv("PATH", t.TempDir())
	if _, err := Resolve(""); !errors.As(err, &nf) || nf.Bin != DefaultBin {
		t.Errorf("PATH에 없으면 NotFoundError(terraform): %v", err)
	}
}
