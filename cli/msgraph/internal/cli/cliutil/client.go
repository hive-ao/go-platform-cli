// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/tokenstore"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

// OAuth builds the OAuth settings from cfg.
func OAuth(cfg *config.Config) (msgraph.OAuthConfig, error) {
	if cfg.Default.ClientID == "" {
		return msgraph.OAuthConfig{}, &ArgError{Err: errors.New("클라이언트 ID가 없습니다 — Azure 앱을 등록하고 `m365-cli config init --client-id <ID>`로 저장하거나 M365_CLI_CLIENT_ID·M365_CLI_CONFIG_DATA로 주세요 (README 참고)")}
	}
	return msgraph.OAuthConfig{
		ClientID:     cfg.Default.ClientID,
		ClientSecret: cfg.Default.ClientSecret,
		Tenant:       cfg.Default.Tenant,
		Scopes:       cfg.Default.Scopes,
	}, nil
}

// StartToken picks the token to start from. A config refresh_token whose
// fingerprint differs from the one the token file was seeded with is newer
// news (a login imported later) and wins; otherwise the file — which holds
// any rotated token — wins. seed is the fingerprint to store alongside.
func StartToken(cfg *config.Config, stored *tokenstore.Stored) (tok *msgraph.Token, seed string) {
	fp := tokenstore.Fingerprint(cfg.Auth.RefreshToken)
	switch {
	case fp != "" && (stored == nil || stored.Seed != fp):
		return &msgraph.Token{RefreshToken: cfg.Auth.RefreshToken}, fp
	case stored != nil:
		t := stored.Token
		return &t, stored.Seed
	}
	return nil, ""
}

// NewClient builds the Graph client for cfg. Tests replace it to point the
// commands at a fake server; it is not otherwise a configuration point.
var NewClient = func(ctx context.Context, cfg *config.Config) (*msgraph.Client, error) {
	oc, err := OAuth(cfg)
	if err != nil {
		return nil, err
	}
	path, err := cfg.TokenPath()
	if err != nil {
		return nil, &ArgError{Err: err}
	}
	file := tokenstore.File{Path: path}
	stored, err := file.Load()
	if err != nil {
		return nil, err
	}
	start, seed := StartToken(cfg, stored)
	if start == nil {
		profile, _ := cfg.ResolveProfile()
		return nil, &AuthError{Err: fmt.Errorf("로그인되어 있지 않습니다 (프로필 %s)", profile)}
	}
	src := msgraph.NewRefreshSource(oc, start, func(t *msgraph.Token) error {
		return file.Save(&tokenstore.Stored{Token: *t, Seed: seed})
	})
	return msgraph.NewClient(msgraph.Options{Tokens: src})
}

// Run is the shared body of every API command: load config, build the
// client, run fn under the configured timeout and print its result.
func Run(cmd *cobra.Command, fn func(ctx context.Context, c *msgraph.Client) (any, *Meta, error)) error {
	return run(cmd, true, fn)
}

// RunLong is Run without the request timeout (uploads and downloads).
func RunLong(cmd *cobra.Command, fn func(ctx context.Context, c *msgraph.Client) (any, *Meta, error)) error {
	return run(cmd, false, fn)
}

func run(cmd *cobra.Command, bounded bool, fn func(ctx context.Context, c *msgraph.Client) (any, *Meta, error)) error {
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

// Args builds an ArgError from a format.
func Args(format string, a ...any) error { return &ArgError{Err: fmt.Errorf(format, a...)} }

// Split splits a comma-separated value, trimming blanks.
func Split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Addrs collects repeatable and comma-separated address flags.
func Addrs(vals []string) []string {
	var out []string
	for _, v := range vals {
		out = append(out, Split(v)...)
	}
	return out
}

// ParseTime parses an RFC 3339 flag value.
func ParseTime(flag, v string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, Args("--%s는 RFC 3339 형식이어야 합니다 (예: 2026-12-10T09:00:00+09:00): %q", flag, v)
	}
	return t, nil
}

// ReadBody returns the text from --body or, when --body-file is set, from
// that file ("-" is stdin).
func ReadBody(cmd *cobra.Command, in io.Reader) (string, error) {
	body, _ := cmd.Flags().GetString("body")
	file, _ := cmd.Flags().GetString("body-file")
	if body != "" && file != "" {
		return "", Args("--body와 --body-file은 함께 쓸 수 없습니다")
	}
	if file == "" {
		return body, nil
	}
	var b []byte
	var err error
	if file == "-" {
		b, err = io.ReadAll(in)
	} else {
		b, err = os.ReadFile(file)
	}
	if err != nil {
		return "", Args("본문 파일을 읽을 수 없습니다: %v", err)
	}
	return string(b), nil
}
