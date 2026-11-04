// @author Seok Kyun. Choi.
// @since 2026-10-14
package cliutil

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/dooray/internal/config"
)

func TestExitCode_UnknownProfile(t *testing.T) {
	err := fmt.Errorf("wrap: %w", &config.ProfileError{Name: "x", Available: []string{"a"}})
	if got := ExitCode(err); got != 5 {
		t.Errorf("ExitCode = %d, want 5", got)
	}
	if code, _ := classify(err); code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", code)
	}
}
