// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-integrations-sdk/pkg/youtube"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/tokenstore"
)

// NewClient builds the SDK client for cfg. Tests replace it to point the
// commands at a fake server; it is not otherwise a configuration point.
var NewClient = func(ctx context.Context, cfg *config.Config) (*youtube.Client, error) {
	secretPath, err := cfg.ClientSecretPath()
	if err != nil {
		return nil, err
	}
	secret, err := os.ReadFile(secretPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, &AuthError{Err: fmt.Errorf("OAuth 클라이언트 파일이 없습니다 (%s) — Google Cloud에서 데스크톱 앱 OAuth 클라이언트를 만들어 이 경로에 두거나 `youtube-cli config init --client-secret-file <경로>`로 지정하세요", secretPath), NoHint: true}
		}
		return nil, fmt.Errorf("OAuth 클라이언트 파일을 읽을 수 없습니다 (%s): %w", secretPath, err)
	}
	oauthCfg, err := youtube.OAuthConfig(secret, "http://127.0.0.1")
	if err != nil {
		return nil, &AuthError{Err: fmt.Errorf("OAuth 클라이언트 파일 형식이 잘못됐습니다 (%s): %w", secretPath, err)}
	}
	tokenPath, err := cfg.TokenPath()
	if err != nil {
		return nil, err
	}
	c, err := youtube.NewClient(ctx, youtube.Options{OAuth: oauthCfg, Store: tokenstore.File{Path: tokenPath}})
	if errors.Is(err, youtube.ErrNoToken) {
		profile, _ := cfg.ResolveProfile()
		return nil, &AuthError{Err: fmt.Errorf("로그인되어 있지 않습니다 (프로필 %s)", profile)}
	}
	return c, err
}

// Run is the shared body of every API command: load config, build the client,
// run fn under the configured timeout and print its result. fn returns the
// data and optional meta for WriteResult.
func Run(cmd *cobra.Command, fn func(ctx context.Context, c *youtube.Client) (any, *Meta, error)) error {
	return run(cmd, true, fn)
}

// RunLong is Run without the request timeout, for uploads that may take
// minutes; the user ends it with Ctrl-C.
func RunLong(cmd *cobra.Command, fn func(ctx context.Context, c *youtube.Client) (any, *Meta, error)) error {
	return run(cmd, false, fn)
}

func run(cmd *cobra.Command, bounded bool, fn func(ctx context.Context, c *youtube.Client) (any, *Meta, error)) error {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	if bounded {
		d := time.Duration(cfg.Default.Timeout) * time.Second
		if d <= 0 {
			d = 30 * time.Second
		}
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d)
		defer cancel()
	}
	client, err := NewClient(ctx, cfg)
	if err != nil {
		return err
	}
	data, meta, err := fn(ctx, client)
	if err != nil {
		return err
	}
	return WriteResult(cmd.OutOrStdout(), cfg, data, meta)
}

// Split splits a comma-separated flag value, trimming blanks.
func Split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Args builds an ArgError from a format.
func Args(format string, a ...any) error { return &ArgError{Err: fmt.Errorf(format, a...)} }

// ParseTime parses an RFC 3339 flag value (e.g. 2026-10-20T09:00:00+09:00).
func ParseTime(flag, v string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, Args("--%s는 RFC 3339 형식이어야 합니다 (예: 2026-10-20T09:00:00+09:00): %q", flag, v)
	}
	return t, nil
}

// CheckPrivacy validates a --privacy value.
func CheckPrivacy(v string) error {
	switch v {
	case youtube.PrivacyPrivate, youtube.PrivacyUnlisted, youtube.PrivacyPublic:
		return nil
	}
	return Args("--privacy는 private, unlisted, public 중 하나여야 합니다: %q", v)
}
