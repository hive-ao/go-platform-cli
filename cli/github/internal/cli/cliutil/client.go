// @author Seok Kyun. Choi.
// @since 2026-12-22

package cliutil

import (
	"context"
	"time"

	"github.com/google/go-github/v69/github"

	api "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
)

// NewClient returns the API client of the selected profile, with the token
// picked by config.AccessToken (a login token file is refreshed first when it
// is about to expire).
func NewClient(cfg *config.Config) (*github.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Duration(max(cfg.Default.Timeout, 30))*time.Second)
	defer cancel()
	token, err := cfg.AccessToken(ctx)
	if err != nil {
		return nil, err
	}
	return api.NewClientWithBaseURL(token, cfg.Default.Timeout, cfg.Default.Host)
}
