// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"time"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/ga4"
)

// Connect loads the config from flags and builds the SDK client in one
// step — every command in this CLI needs exactly this pair. Credential
// failures are returned as *AuthError.
func Connect(ctx context.Context, flags *pflag.FlagSet) (*config.Config, *ga4.Client, error) {
	cfg, err := config.Load(flags)
	if err != nil {
		return nil, nil, err
	}

	client, err := ga4.NewClient(ctx, ga4.Options{CredentialsFile: cfg.Default.CredentialsFile})
	if err != nil {
		return nil, nil, &AuthError{Err: err}
	}
	return cfg, client, nil
}

// Timeout derives a context bounded by default.timeout seconds.
func Timeout(cfg *config.Config) (context.Context, context.CancelFunc) {
	d := time.Duration(cfg.Default.Timeout) * time.Second
	if d <= 0 {
		d = 30 * time.Second
	}
	return context.WithTimeout(context.Background(), d)
}
