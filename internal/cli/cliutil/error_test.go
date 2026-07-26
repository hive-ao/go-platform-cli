// @author Seok Kyun. Choi.
// @since 2026-07-26
package cliutil

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/xanzy/go-gitlab"
)

func gitlabErrorResponse(statusCode int) error {
	return &gitlab.ErrorResponse{
		Response: &http.Response{
			StatusCode: statusCode,
			Request: &http.Request{
				Method: "GET",
				URL:    &url.URL{Scheme: "https", Host: "gitlab.example.com", Path: "/api/v4/projects/1"},
			},
		},
		Message: "test failure",
	}
}

func TestFormatError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantSuffix string
		wantSame   bool
	}{
		{
			name:     "non-GitLab error is unchanged",
			err:      fmt.Errorf("boom"),
			wantSame: true,
		},
		{
			name:       "401 gets token-missing guidance appended",
			err:        fmt.Errorf("MR을 조회할 수 없습니다: %w", gitlabErrorResponse(http.StatusUnauthorized)),
			wantSuffix: tokenLocationHint,
		},
		{
			name:       "403 gets token-scope guidance appended",
			err:        fmt.Errorf("MR을 생성할 수 없습니다: %w", gitlabErrorResponse(http.StatusForbidden)),
			wantSuffix: tokenLocationHint,
		},
		{
			name:     "404 is unchanged",
			err:      fmt.Errorf("MR을 찾을 수 없습니다: %w", gitlabErrorResponse(http.StatusNotFound)),
			wantSame: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatError(tt.err)
			if tt.wantSame {
				if got != tt.err.Error() {
					t.Errorf("FormatError() = %q, want unchanged %q", got, tt.err.Error())
				}
				return
			}
			if !strings.HasSuffix(got, tt.wantSuffix) {
				t.Errorf("FormatError() = %q, want suffix %q", got, tt.wantSuffix)
			}
		})
	}
}
