// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"os"
	"time"

	"github.com/spf13/pflag"

	"github.com/hive-ao/go-platform-cli/cli/cloudflare/internal/config"
	"github.com/hive-ao/go-integrations-sdk/pkg/cloudflare"
)

// BaseURLEnv overrides the Cloudflare API base URL (tests only).
const BaseURLEnv = "CLOUDFLARE_CLI_BASE_URL"

// Connect loads the config from flags and builds the SDK client in one
// step — every command in this CLI needs exactly this pair. A missing API
// token is returned as *AuthError.
func Connect(flags *pflag.FlagSet) (*config.Config, *cloudflare.Client, error) {
	cfg, err := config.Load(flags)
	if err != nil {
		return nil, nil, err
	}

	prof, err := cfg.ActiveProfile(os.Getenv)
	if err != nil {
		return nil, nil, &AuthError{Err: err}
	}

	client, err := cloudflare.New(cloudflare.Options{
		APIToken:  prof.APIToken,
		AccountID: prof.AccountID,
		BaseURL:   os.Getenv(BaseURLEnv),
		Timeout:   timeout(cfg),
	})
	if err != nil {
		return nil, nil, &AuthError{Err: err}
	}
	return cfg, client, nil
}

func timeout(cfg *config.Config) time.Duration {
	d := time.Duration(cfg.Default.Timeout) * time.Second
	if d <= 0 {
		d = 30 * time.Second
	}
	return d
}

// Timeout derives a context bounded by default.timeout seconds.
func Timeout(cfg *config.Config) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout(cfg))
}
