// @author Seok Kyun. Choi.
// @since 2026-10-17
package cliutil

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

func TestExitCode_UnknownProfile(t *testing.T) {
	err := fmt.Errorf("wrap: %w", &config.ProfileError{Name: "x", Available: []string{"a"}})
	if got := ExitCode(err); got != 5 {
		t.Errorf("ExitCode = %d, want 5", got)
	}
	if code, _ := classify(err); code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", code)
	}
	var buf bytes.Buffer
	PrintAgentError(&buf, err)
	if !strings.Contains(buf.String(), `"code": 400`) || !strings.Contains(buf.String(), `프로필 \"x\"`) {
		t.Errorf("agent error = %s", buf.String())
	}
}
