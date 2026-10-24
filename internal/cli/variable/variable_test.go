// @author Seok Kyun. Choi.
// @since 2026-10-24
package variable

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-github/v69/github"
)

func TestValidateName(t *testing.T) {
	if got, err := validateName("  FOO "); err != nil || got != "FOO" {
		t.Errorf("validateName = (%q, %v), want (FOO, nil)", got, err)
	}
	if _, err := validateName("  "); err == nil {
		t.Error("validateName(blank) err = nil, want error")
	}
}

func TestIsNotFound(t *testing.T) {
	notFound := &github.ErrorResponse{Response: &http.Response{StatusCode: http.StatusNotFound}}
	forbidden := &github.ErrorResponse{Response: &http.Response{StatusCode: http.StatusForbidden}}
	if !isNotFound(fmt.Errorf("wrapped: %w", notFound)) {
		t.Error("isNotFound(404) = false")
	}
	if isNotFound(forbidden) || isNotFound(fmt.Errorf("x")) || isNotFound(nil) {
		t.Error("isNotFound true for non-404")
	}
}

func TestSetRequiresValue(t *testing.T) {
	cmd := newSetCmd()
	cmd.SetArgs([]string{"FOO"})
	if err := cmd.Execute(); err != errValueRequired {
		t.Errorf("set without --value err = %v, want errValueRequired", err)
	}
}

func TestVariableListResult(t *testing.T) {
	l := variableListResult{{Name: "A", Value: "1", UpdatedAt: "t"}}
	if h := l.Header(); len(h) != 3 {
		t.Errorf("Header = %v", h)
	}
	if rows := l.Rows(); len(rows) != 1 || rows[0][0] != "A" || rows[0][1] != "1" {
		t.Errorf("Rows = %v", rows)
	}
	if s := (variableDeleteResult{Name: "A", Value: "1", Deleted: true}).String(); !strings.Contains(s, "Deleted: true") {
		t.Errorf("delete String = %q", s)
	}
}
