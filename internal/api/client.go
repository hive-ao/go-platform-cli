// @author Seok Kyun. Choi.
// @since 2026-07-02
package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/xanzy/go-gitlab"
)

// NewClient builds a GitLab API client authenticated with token against
// host. timeoutSeconds sets the HTTP client timeout, and requests are
// retried up to twice on transient failures.
func NewClient(host, token string, timeoutSeconds int) (*gitlab.Client, error) {
	httpClient := &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second}

	client, err := gitlab.NewClient(token,
		gitlab.WithBaseURL(host),
		gitlab.WithHTTPClient(httpClient),
		gitlab.WithCustomRetryMax(2),
	)
	if err != nil {
		return nil, fmt.Errorf("GitLab 클라이언트를 생성할 수 없습니다: %w", err)
	}

	return client, nil
}
