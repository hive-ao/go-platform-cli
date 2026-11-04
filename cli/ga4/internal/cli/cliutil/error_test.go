// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"cloud.google.com/go/auth"
	"golang.org/x/oauth2"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/ga4"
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
		{"credentials load failure", &AuthError{Err: errors.New("no key")}, "auth", 2},
		{"oauth token failure", fmt.Errorf("get: %w", &oauth2.RetrieveError{}), "auth", 2},
		{"token endpoint rejection wrapped in url.Error-like net error", fmt.Errorf("Get x: %w", &auth.Error{Err: errors.New("cannot fetch token")}), "auth", 2},
		{"401", &ga4.APIError{StatusCode: 401}, "auth", 2},
		{"403", fmt.Errorf("w: %w", &ga4.APIError{StatusCode: 403}), "auth", 2},
		{"404", &ga4.APIError{StatusCode: 404}, "not_found", 4},
		{"429", &ga4.APIError{StatusCode: 429}, "quota", 5},
		{"400", &ga4.APIError{StatusCode: 400}, "invalid_argument", 3},
		{"500", &ga4.APIError{StatusCode: 500}, "error", 1},
		{"arg error", &ArgError{Err: errors.New("bad filter")}, "invalid_argument", 3},
		{"unknown profile", fmt.Errorf("load: %w", &config.ProfileError{Name: "x"}), "invalid_argument", 3},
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
