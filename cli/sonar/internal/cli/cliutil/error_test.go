// @author Seok Kyun. Choi.
// @since 2026-10-10
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/hive-ao/go-integrations-sdk/pkg/sonarqube"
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
		{"401", &sonarqube.APIError{StatusCode: 401}, "auth", 2},
		{"403 wrapped", fmt.Errorf("w: %w", &sonarqube.APIError{StatusCode: 403}), "auth", 2},
		{"404", &sonarqube.APIError{StatusCode: 404}, "not_found", 4},
		{"429", &sonarqube.APIError{StatusCode: 429}, "quota", 5},
		{"400", &sonarqube.APIError{StatusCode: 400}, "invalid_argument", 3},
		{"500", &sonarqube.APIError{StatusCode: 500}, "error", 1},
		{"arg error", &ArgError{Err: sonarqube.ErrOrganizationRequired}, "invalid_argument", 3},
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
