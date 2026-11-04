// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/aws/smithy-go"

	"github.com/hive-ao/go-platform-cli/cli/aws/internal/config"
)

type fakeNetError struct{ timeout bool }

func (e *fakeNetError) Error() string   { return "fake net error" }
func (e *fakeNetError) Timeout() bool   { return e.timeout }
func (e *fakeNetError) Temporary() bool { return false }

func apiErr(code string) error {
	return &smithy.GenericAPIError{Code: code, Message: "m"}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode string
		wantExit int
	}{
		{"no credentials", errors.New("operation error STS: GetCallerIdentity, failed to retrieve credentials: no providers"), "auth", 2},
		{"config profile missing", &config.ProfileError{Name: "dev", Path: "/x"}, "auth", 2},
		{"expired token", fmt.Errorf("w: %w", apiErr("ExpiredToken")), "auth", 2},
		{"access denied", apiErr("AccessDenied"), "auth", 2},
		{"unauthorized", apiErr("UnauthorizedOperation"), "auth", 2},
		{"s3 no such bucket", apiErr("NoSuchBucket"), "not_found", 4},
		{"log group missing", apiErr("ResourceNotFoundException"), "not_found", 4},
		{"throttling", apiErr("ThrottlingException"), "quota", 5},
		{"validation", apiErr("ValidationException"), "invalid_argument", 3},
		{"arg error", &ArgError{Err: errors.New("bad tag")}, "invalid_argument", 3},
		{"missing region", errors.New("failed to resolve service endpoint, an AWS region is required, but was not found"), "invalid_argument", 3},
		{"missing region endpoint rule", errors.New("failed to resolve service endpoint, endpoint rule error, Invalid Configuration: Missing Region"), "invalid_argument", 3},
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
