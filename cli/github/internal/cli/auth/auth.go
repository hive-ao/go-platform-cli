// @author Seok Kyun. Choi.
// @since 2026-12-22

// Package auth is the `auth` command: login, status, export, refresh and
// logout. Token values appear only in the results of export, refresh and
// login --print-refresh-token.
package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/github/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/github/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// NewCommand returns the `auth` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "auth", Short: "GitHub 계정 로그인(OAuth 기기 코드)을 관리한다"}
	cmd.AddCommand(newLoginCmd(), newStatusCmd(), newExportCmd(), newRefreshCmd(), newLogoutCmd())
	return cmd
}

type statusResult struct {
	Profile string `json:"profile" yaml:"profile"`
	Host    string `json:"host,omitempty" yaml:"host,omitempty"`
	// BuiltinClientReady is true when this build carries an OAuth client.
	BuiltinClientReady bool `json:"builtinClientReady" yaml:"builtinClientReady"`
	// ClientSource is config, file:<path>, builtin or "".
	ClientSource string `json:"clientSource" yaml:"clientSource"`
	// TokenSource is config, file or none.
	TokenSource string `json:"tokenSource" yaml:"tokenSource"`
	ExpiresAt   string `json:"expiresAt,omitempty" yaml:"expiresAt,omitempty"`
}

func (s statusResult) Header() []string {
	return []string{"PROFILE", "HOST", "BUILTIN_CLIENT_READY", "CLIENT_SOURCE", "TOKEN_SOURCE", "EXPIRES_AT"}
}

func (s statusResult) Rows() [][]string {
	host := s.Host
	if host == "" {
		host = "github.com"
	}
	return [][]string{{s.Profile, host, fmt.Sprint(s.BuiltinClientReady), s.ClientSource, s.TokenSource, s.ExpiresAt}}
}

// tokenResult is the output of export, refresh and login --print-refresh-token.
// It holds secrets.
type tokenResult struct {
	AccessToken   string `json:"access_token" yaml:"access_token"`
	RefreshToken  string `json:"refresh_token" yaml:"refresh_token"`
	ExpiresAt     string `json:"expires_at" yaml:"expires_at"`
	Fingerprint   string `json:"fingerprint" yaml:"fingerprint"`
	BuiltinClient bool   `json:"builtin_client" yaml:"builtin_client"`
}

func (t tokenResult) Header() []string {
	return []string{"ACCESS_TOKEN", "REFRESH_TOKEN", "EXPIRES_AT", "FINGERPRINT", "BUILTIN_CLIENT"}
}

func (t tokenResult) Rows() [][]string {
	return [][]string{{t.AccessToken, t.RefreshToken, t.ExpiresAt, t.Fingerprint, fmt.Sprint(t.BuiltinClient)}}
}

func newTokenResult(access, refresh string, expires time.Time, builtin bool) tokenResult {
	res := tokenResult{AccessToken: access, RefreshToken: refresh, BuiltinClient: builtin}
	if !expires.IsZero() {
		res.ExpiresAt = expires.Format(time.RFC3339)
	}
	// fingerprint는 갱신 토큰(없으면 접근 토큰)이 바뀌었는지 값 없이 견주는 표지다.
	secret := refresh
	if secret == "" {
		secret = access
	}
	sum := sha256.Sum256([]byte(secret))
	res.Fingerprint = hex.EncodeToString(sum[:])[:12]
	return res
}

// status reports the profile's login state without the network.
func status(cfg *config.Config) (statusResult, error) {
	res := statusResult{Profile: cfg.Active, Host: cfg.Default.Host,
		BuiltinClientReady: config.BuiltinClientID != "", TokenSource: cfg.TokenSource}
	switch cfg.TokenSource {
	case config.SourceFile:
		f, s, err := cfg.Login()
		if err != nil {
			return res, &config.AuthError{Err: err}
		}
		res.ClientSource = "file:" + f.Path
		if s.BuiltinClient {
			res.ClientSource = config.ClientBuiltin
		}
		if !s.ExpiresAt.IsZero() {
			res.ExpiresAt = s.ExpiresAt.Format(time.RFC3339)
		}
		return res, nil
	case config.SourceConfig:
		if cfg.FromOAuthToken {
			exp, err := cfg.ExpiresAt()
			if err != nil {
				return res, err
			}
			if !exp.IsZero() {
				res.ExpiresAt = exp.Format(time.RFC3339)
			}
		}
	}
	if c, err := cfg.ChooseClient("", false); err == nil {
		res.ClientSource = c.Source
	}
	return res, nil
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "로그인 상태를 보여준다 (네트워크를 쓰지 않는다, 토큰 값은 보이지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadForLogin(cmd.Flags())
			if err != nil {
				return err
			}
			res, err := status(cfg)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, nil)
		},
	}
}

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "기기 코드로 로그인하고 토큰을 저장한다",
		Long: `출력되는 주소를 브라우저로 열고 사용자 코드를 넣어 승인한다(브라우저가 다른 기기여도 된다).
토큰은 ~/.github-cli/tokens/<프로필>.json(0600)에 저장되고, 프로필에 token·oauth_token이
없을 때 쓰인다. 만료형 토큰은 쓸 때 알아서 갱신한다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			printToken, _ := cmd.Flags().GetBool("print-refresh-token")
			// 설정이 환경변수로 오면 토큰을 파일에 쓰지 않는다 — 결과로 받아 가야 한다.
			if config.FromConfigData() && !printToken {
				return &config.InputError{Err: fmt.Errorf("%w: --print-refresh-token으로 결과를 받으세요", configsrc.CheckWritable(config.ConfigDataEnv))}
			}
			cfg, err := config.LoadForLogin(cmd.Flags())
			if err != nil {
				return err
			}
			clientID, _ := cmd.Flags().GetString("client-id")
			builtin, _ := cmd.Flags().GetBool("builtin-client")
			choice, err := cfg.ChooseClient(clientID, builtin)
			if err != nil {
				return err
			}
			scopes, _ := cmd.Flags().GetStringSlice("scopes")
			noBrowser, _ := cmd.Flags().GetBool("no-browser")
			timeout, _ := cmd.Flags().GetDuration("timeout")
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			stderr := cmd.ErrOrStderr()
			tok, err := cfg.OAuthClient(choice.ID).Device(ctx, scopes, func(d oauthlogin.DeviceCode) {
				fmt.Fprintf(stderr, "브라우저에서 %s 를 열고 코드 %s 를 입력하세요.\n", d.VerificationURI, d.UserCode)
				if !noBrowser && strings.HasPrefix(d.VerificationURI, "https://") {
					if err := openBrowser(d.VerificationURI); err != nil {
						fmt.Fprintln(stderr, "브라우저를 열지 못했습니다 — 위 주소를 직접 여세요.")
					}
				}
			})
			if err != nil {
				return &config.AuthError{Err: err}
			}
			warnShadowed(stderr, cfg)

			if !config.FromConfigData() {
				f, err := config.TokenFile(cfg.Active)
				if err != nil {
					return err
				}
				stored := oauthlogin.Stored{ClientID: choice.ID, BuiltinClient: choice.Builtin, Host: config.HostKey(cfg.Default.Host)}.With(tok)
				if err := f.Lock(ctx, func() error { return f.Save(stored) }); err != nil {
					return err
				}
			}
			if printToken {
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTokenResult(tok.AccessToken, tok.RefreshToken, tok.ExpiresAt, choice.Builtin), nil)
			}
			cfg, err = config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			res, err := status(cfg)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, nil)
		},
	}
	cmd.Flags().StringSlice("scopes", []string{"repo", "workflow", "read:org"}, "요청할 권한 범위")
	cmd.Flags().String("client-id", "", "내 OAuth 앱의 client_id (설정 client_id·GITHUB_CLI_CLIENT_ID를 덮는다)")
	cmd.Flags().Bool("builtin-client", false, "내장 OAuth 클라이언트로 로그인한다")
	cmd.Flags().Bool("no-browser", false, "브라우저를 열지 않고 주소와 코드만 출력")
	cmd.Flags().Duration("timeout", 15*time.Minute, "승인을 기다리는 시간")
	cmd.Flags().Bool("print-refresh-token", false, "발급받은 토큰을 결과로 출력한다 (비밀 값이 출력된다)")
	return cmd
}

// warnShadowed는 방금 로그인한 토큰보다 먼저 쓰이는 값이 있으면 알린다.
func warnShadowed(w io.Writer, cfg *config.Config) {
	if cfg.TokenSource == config.SourceConfig {
		fmt.Fprintln(w, "주의: 이 프로필에는 --token·GITHUB_CLI_TOKEN·token·oauth_token으로 받은 토큰이 있어 그쪽이 로그인 토큰보다 먼저 쓰입니다.")
	}
}

func newExportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "export",
		Short: "지금 쓰는 토큰을 내보낸다 (네트워크를 쓰지 않는다 — 비밀 값이 출력된다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			var res tokenResult
			switch cfg.TokenSource {
			case config.SourceFile:
				_, s, err := cfg.Login()
				if err != nil {
					return &config.AuthError{Err: err}
				}
				res = newTokenResult(s.AccessToken, s.RefreshToken, s.ExpiresAt, s.BuiltinClient)
			case config.SourceConfig:
				if !cfg.FromOAuthToken {
					res = newTokenResult(cfg.Default.Token, "", time.Time{}, false)
					break
				}
				exp, err := cfg.ExpiresAt()
				if err != nil {
					return err
				}
				choice, _ := cfg.ChooseClient("", false)
				res = newTokenResult(cfg.Default.Token, cfg.Default.OAuthRefreshToken, exp, choice.Builtin)
			default:
				return &config.AuthError{Err: errors.New("내보낼 토큰이 없습니다. auth login으로 로그인하세요")}
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, res, nil)
		},
	}
}

func newRefreshCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "refresh",
		Short: "토큰을 한 번 갱신하고 새 쌍을 출력한다 (비밀 값이 출력된다)",
		Long: `설정에 oauth_refresh_token이 있으면 그것으로 갱신하고 저장하지 않는다 — 출력한 새 쌍을 부른
쪽이 보관한다(옛 쌍은 죽는다). 없으면 로그인 토큰 파일을 갱신해 저장한다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			if rt := cfg.Default.OAuthRefreshToken; rt != "" {
				choice, err := cfg.ChooseClient("", false)
				if err != nil {
					return err
				}
				tok, err := cfg.OAuthClient(choice.ID).Refresh(ctx, rt)
				if err != nil {
					return &config.AuthError{Err: err}
				}
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTokenResult(tok.AccessToken, tok.RefreshToken, tok.ExpiresAt, choice.Builtin), nil)
			}

			f, s, err := cfg.Login()
			if err != nil {
				return &config.AuthError{Err: err}
			}
			if s.RefreshToken == "" {
				return &config.AuthError{Err: errors.New("갱신 토큰이 없습니다(만료하지 않는 토큰)")}
			}
			s, err = f.Rotate(ctx, cfg.StoredClient)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, newTokenResult(s.AccessToken, s.RefreshToken, s.ExpiresAt, s.BuiltinClient), nil)
		},
	}
}

type logoutResult struct {
	Profile string `json:"profile" yaml:"profile"`
	Removed bool   `json:"removed" yaml:"removed"`
}

func (r logoutResult) Header() []string { return []string{"PROFILE", "REMOVED"} }

func (r logoutResult) Rows() [][]string { return [][]string{{r.Profile, fmt.Sprint(r.Removed)}} }

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "이 프로필의 로그인 토큰 파일을 지운다 (GitHub의 승인은 남는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadForLogin(cmd.Flags())
			if err != nil {
				return err
			}
			f, err := config.TokenFile(cfg.Active)
			if err != nil {
				return err
			}
			removed, err := f.Remove()
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, logoutResult{Profile: cfg.Active, Removed: removed}, nil)
		},
	}
}

// openBrowser는 OS 기본 브라우저로 주소를 연다.
func openBrowser(url string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "linux":
		c = exec.Command("xdg-open", url)
	default:
		return fmt.Errorf("지원하지 않는 OS입니다: %s", runtime.GOOS)
	}
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}
