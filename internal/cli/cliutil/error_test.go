// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/hive-ao/go-integrations-sdk/pkg/cloudflare"
)

type fakeNetError struct{ timeout bool }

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
		{"missing token", &AuthError{Err: errors.New("no token")}, "auth", 2},
		{"401", &cloudflare.APIError{StatusCode: 401}, "auth", 2},
		{"403", fmt.Errorf("w: %w", &cloudflare.APIError{StatusCode: 403}), "auth", 2},
		{"404", &cloudflare.APIError{StatusCode: 404}, "not_found", 4},
		{"429", &cloudflare.APIError{StatusCode: 429}, "quota", 5},
		{"400", &cloudflare.APIError{StatusCode: 400}, "invalid_argument", 3},
		{"400 malformed token", &cloudflare.APIError{StatusCode: 400, Message: "Invalid request headers"}, "auth", 2},
		{"500", &cloudflare.APIError{StatusCode: 500}, "error", 1},
		{"duplicate record", fmt.Errorf("%w: A x", cloudflare.ErrDNSRecordExists), "conflict", 7},
		{"arg error", &ArgError{Err: errors.New("bad")}, "invalid_argument", 3},
		{"deadline", context.DeadlineExceeded, "timeout", 6},
		{"net timeout", &fakeNetError{timeout: true}, "timeout", 6},
		{"net refused", &fakeNetError{}, "network", 6},
		{"plain", errors.New("boom"), "error", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, exit := classify(tt.err)
			if code != tt.wantCode || exit != tt.wantExit {
				t.Errorf("classify() = (%q, %d), want (%q, %d)", code, exit, tt.wantCode, tt.wantExit)
			}
		})
	}
}
