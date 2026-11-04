// @author Seok Kyun. Choi.
// @since 2026-08-23
package cliutil

import (
	"context"
	"fmt"
	"testing"

	"github.com/hive-ao/go-platform-cli/cli/slack/internal/config"
)

// fakeNetError implements net.Error for classify's timeout/network split,
// standing in for a real dial failure (e.g. connection refused, which
// implements net.Error but reports Timeout() == false).
type fakeNetError struct {
	timeout bool
}

func (e *fakeNetError) Error() string   { return "fake net error" }
func (e *fakeNetError) Timeout() bool   { return e.timeout }
func (e *fakeNetError) Temporary() bool { return false }

func TestClassify(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode string
		wantExit int
	}{
		{name: "deadline exceeded", err: context.DeadlineExceeded, wantCode: "timeout", wantExit: 6},
		{name: "wrapped deadline exceeded", err: fmt.Errorf("kafka fetch: %w", context.DeadlineExceeded), wantCode: "timeout", wantExit: 6},
		{name: "net error reporting timeout", err: &fakeNetError{timeout: true}, wantCode: "timeout", wantExit: 6},
		{name: "net error not a timeout (e.g. connection refused)", err: &fakeNetError{timeout: false}, wantCode: "network", wantExit: 6},
		{name: "unknown profile", err: fmt.Errorf("load: %w", &config.ProfileError{Name: "x"}), wantCode: "invalid_argument", wantExit: 5},
		{name: "plain error", err: fmt.Errorf("topic을 찾을 수 없습니다"), wantCode: "error", wantExit: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, exit := classify(tt.err)
			if code != tt.wantCode {
				t.Errorf("classify() code = %q, want %q", code, tt.wantCode)
			}
			if exit != tt.wantExit {
				t.Errorf("classify() exit = %d, want %d", exit, tt.wantExit)
			}
		})
	}
}
