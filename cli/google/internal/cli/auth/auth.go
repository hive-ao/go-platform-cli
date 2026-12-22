// @author Seok Kyun. Choi.
// @since 2026-12-10
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/login"
	"github.com/hive-ao/go-platform-cli/cli/google/internal/tokenstore"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

// loginHook은 테스트가 브라우저·토큰 엔드포인트(cfg.TokenURL)를 바꿔 끼우는 자리다.
var loginHook = func(cfg *google.OAuthConfig) login.Options { return login.Options{} }

// NewCommand는 `auth` 명령(login·status·export·builtin·logout)이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "auth", Short: "구글 OAuth 로그인 상태를 관리한다"}
	cmd.AddCommand(newLoginCmd(), newStatusCmd(), newExportCmd(), newBuiltinCmd(), newLogoutCmd())
	return cmd
}

type statusResult struct {
	Profile          string `json:"profile"`
	ClientConfigured bool   `json:"clientConfigured"`
	ClientSource     string `json:"clientSource,omitempty"`
	// BuiltinClientReady는 내장 클라이언트 id가 있는지다(설정·네트워크와 무관).
	BuiltinClientReady bool   `json:"builtinClientReady"`
	TokenSource        string `json:"tokenSource"` // config | file | none
	TokenFile          string `json:"tokenFile"`
	LoggedIn           bool   `json:"loggedIn"`
	// RefreshTokenRotated가 true면 설정의 refresh_token은 낡았고 auth export가 새 값을 낸다.
	RefreshTokenRotated bool     `json:"refreshTokenRotated"`
	Verified            *bool    `json:"verified,omitempty"`
	AccessExpiry        string   `json:"accessTokenExpiry,omitempty"`
	Scopes              []string `json:"scopes,omitempty"`
	// RefreshToken은 login --print-refresh-token일 때만 채워진다.
	RefreshToken string `json:"refreshToken,omitempty"`
}

func status(cfg *config.Config) (statusResult, error) {
	profile, err := cfg.ResolveProfile()
	if err != nil {
		return statusResult{}, cliutil.Args("%v", err)
	}
	cred, err := cliutil.Resolve(cfg)
	if err != nil {
		return statusResult{}, err
	}
	res := statusResult{Profile: profile, ClientConfigured: cred.Client.Source != "", ClientSource: cred.Client.Source,
		BuiltinClientReady: config.BuiltinClientID != "", TokenFile: cred.TokenPath, TokenSource: cred.Source, LoggedIn: cred.Source != "none", RefreshTokenRotated: cred.Rotated}
	if !cred.Expiry.IsZero() {
		res.AccessExpiry = cred.Expiry.Format(time.RFC3339)
	}
	if prof, err := cfg.LoginProfile(nil, cred.BuiltinClient); err == nil {
		res.Scopes, _ = google.ScopesFor(prof)
	}
	return res, nil
}

func view(res statusResult) any {
	return cliutil.View(res,
		"PROFILE", res.Profile,
		"CLIENT", fmt.Sprintf("%s (configured=%t)", res.ClientSource, res.ClientConfigured),
		"BUILTIN_CLIENT_READY", fmt.Sprint(res.BuiltinClientReady),
		"TOKEN", fmt.Sprintf("%s (%s)", res.TokenSource, res.TokenFile),
		"LOGGED_IN", fmt.Sprint(res.LoggedIn),
		"ROTATED", fmt.Sprint(res.RefreshTokenRotated),
		"ACCESS_TOKEN_EXPIRY", res.AccessExpiry)
}

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "브라우저로 동의하고 리프레시 토큰을 저장한다",
		Long: `루프백 리디렉트 + PKCE로 동의를 받고 리프레시 토큰을 ~/.google-cli/token(-프로필).json에 저장한다.
--services로 이번에 동의할 서비스·수준을 고른다("gmail:readonly,drive,calendar:write"). 수준은
readonly, write(기본), gmail은 compose·modify, drive는 file(이 앱이 만든 파일만)도 된다.
--builtin-client는 내 OAuth 클라이언트가 설정돼 있어도 CLI에 내장된 클라이언트로 로그인한다. 내장
클라이언트는 캘린더·지메일·챗만 동의를 받는다(범위를 고르지 않으면 calendar:write).
설정에 refresh_token이 있는 프로필에서 다시 로그인하면, 설정의 값이 바뀌기 전까지 새 토큰이 먼저 쓰인다.
설정을 GOOGLE_CLI_CONFIG_DATA로 받는 중이면 파일에 저장하지 않으므로 --print-refresh-token으로 토큰을 받아
키 저장소 같은 곳에 직접 넣어야 한다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			printRT, _ := cmd.Flags().GetBool("print-refresh-token")
			if b, _ := cmd.Flags().GetBool("builtin-client"); b {
				cfg.Default.BuiltinClient = true
			}
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil && !printRT {
				return cliutil.Args("%v — 로그인 결과를 파일에 저장할 수 없으니 --print-refresh-token으로 토큰을 받아 설정에 넣으세요", err)
			}
			cl, err := cfg.OAuthClient()
			if errors.Is(err, config.ErrNoBuiltin) {
				return cliutil.Args("%v", err)
			}
			if err != nil {
				return err
			}
			if cl.Source == "" {
				return &cliutil.AuthError{Err: fmt.Errorf("OAuth 클라이언트가 설정되지 않았습니다 — client_id·client_secret(또는 client_secret_file)을 먼저 넣으세요 (README의 'OAuth 클라이언트 준비')"), NoHint: true}
			}
			services, _ := cmd.Flags().GetString("services")
			builtin := cl.Source == config.SourceBuiltin
			prof, err := cfg.LoginProfile(cliutil.Split(services), builtin)
			if err != nil {
				return cliutil.Args("%v", err)
			}
			scopes, err := google.ScopesFor(prof)
			if err != nil {
				return cliutil.Args("%v", err)
			}
			oc := google.OAuthConfig{ClientID: cl.ID, ClientSecret: cl.Secret, Scopes: scopes}

			noBrowser, _ := cmd.Flags().GetBool("no-browser")
			timeout, _ := cmd.Flags().GetDuration("timeout")
			opts := loginHook(&oc)
			opts.Out = cmd.ErrOrStderr()
			opts.Timeout = timeout
			if !noBrowser && opts.OpenBrowser == nil {
				opts.OpenBrowser = login.OpenBrowser
			}
			if opts.HTTP == nil {
				opts.HTTP = &http.Client{Timeout: 30 * time.Second}
			}
			tok, err := login.Login(cmd.Context(), oc, opts)
			if err != nil {
				return err
			}
			path, err := cfg.TokenPath()
			if err != nil {
				return err
			}
			if configsrc.Active(config.ConfigDataEnv) {
				// 저장하지 않는다 — 아래 결과로 토큰을 내보낸다.
			} else if err := (tokenstore.File{Path: path}).Save(&tokenstore.Stored{Token: *tok, BuiltinClient: builtin, Seed: tokenstore.Fingerprint(cfg.Default.RefreshToken)}); err != nil {
				return fmt.Errorf("토큰을 저장할 수 없습니다: %w", err)
			}
			res, err := status(cfg)
			if err != nil {
				return err
			}
			res.LoggedIn = true
			res.ClientConfigured, res.ClientSource = true, cl.Source
			res.Scopes = scopes
			if configsrc.Active(config.ConfigDataEnv) {
				res.TokenSource = "none"
			} else {
				res.TokenSource = "file"
			}
			if !tok.Expiry.IsZero() {
				res.AccessExpiry = tok.Expiry.Format(time.RFC3339)
			}
			if printRT {
				res.RefreshToken = tok.RefreshToken
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, view(res), nil)
		},
	}
	cmd.Flags().String("services", "", `동의할 서비스[:수준] 목록 (예: "gmail:readonly,drive"). 비우면 설정의 scopes, 그것도 없으면 전부 write`)
	cmd.Flags().Bool("no-browser", false, "브라우저를 열지 않고 동의 URL만 출력")
	cmd.Flags().Duration("timeout", 5*time.Minute, "브라우저 응답을 기다리는 시간")
	cmd.Flags().Bool("print-refresh-token", false, "결과에 리프레시 토큰을 싣는다 (비밀 값 — 키 저장소에 넣을 때만)")
	cmd.Flags().Bool("builtin-client", false, "CLI에 내장된 OAuth 클라이언트로 로그인한다 (설정의 builtin_client와 같다)")
	return cmd
}

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "클라이언트·토큰 설정 여부를 보여 준다 (기본은 네트워크를 쓰지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			res, err := status(cfg)
			if err != nil {
				return err
			}
			if verify, _ := cmd.Flags().GetBool("verify"); verify {
				if err := verifyToken(cmd, cfg); err != nil {
					return err
				}
				ok := true
				res.Verified = &ok
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, view(res), nil)
		},
	}
	cmd.Flags().Bool("verify", false, "리프레시 토큰으로 액세스 토큰을 실제로 받아 본다 (네트워크 사용)")
	return cmd
}

// verifyToken은 동의한 범위와 무관하게 리프레시 토큰으로 액세스 토큰이 나오는지만 본다.
func verifyToken(cmd *cobra.Command, cfg *config.Config) error {
	src, err := cliutil.TokenSource(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(cfg.Default.Timeout)*time.Second)
	defer cancel()
	if _, err := src.Token(ctx); err != nil {
		var te *google.TokenError
		if errors.As(err, &te) {
			return &cliutil.AuthError{Err: err}
		}
		return err
	}
	return nil
}

type exportResult struct {
	RefreshToken  string `json:"refresh_token" yaml:"refresh_token"`
	Fingerprint   string `json:"fingerprint" yaml:"fingerprint"`
	BuiltinClient bool   `json:"builtin_client" yaml:"builtin_client"`
}

func newExportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "export",
		Short: "지금 쓰는 리프레시 토큰을 내보낸다 (키 저장소에 넣을 때 — 비밀 값이 출력된다)",
		Long: `설정의 refresh_token(그 위에서 다시 로그인했으면 토큰 파일), 없으면 토큰 파일의 값을 낸다. builtin_client가 true이면 내장 클라이언트의
토큰이니 옮긴 설정에도 builtin_client: true를 함께 넣는다. 출력에 비밀이 들어 있으니 로그에 남기지 않는다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			if err := cfg.CheckProfile(); err != nil {
				return cliutil.Args("%v", err)
			}
			cred, err := cliutil.Resolve(cfg)
			if err != nil {
				return err
			}
			if cred.TokenErr != nil {
				return cred.TokenErr
			}
			if cred.RefreshToken == "" {
				return &cliutil.AuthError{Err: errors.New("내보낼 리프레시 토큰이 없습니다")}
			}
			res := exportResult{RefreshToken: cred.RefreshToken, Fingerprint: tokenstore.Fingerprint(cred.RefreshToken), BuiltinClient: cred.BuiltinClient}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"FINGERPRINT", res.Fingerprint, "BUILTIN_CLIENT", fmt.Sprint(res.BuiltinClient), "REFRESH_TOKEN", res.RefreshToken), nil)
		},
	}
}

// newBuiltinCmd는 설정을 읽지 않고 내장 클라이언트 준비 여부만 답한다.
func newBuiltinCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "builtin",
		Short: "내장 OAuth 클라이언트가 준비됐는지 답한다 (네트워크·설정을 읽지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := &config.Config{Output: config.Output{Format: "human"}}
			flags := cmd.Flags()
			if v, _ := flags.GetBool("json"); v {
				cfg.Output.Format = "json"
			}
			if v, _ := flags.GetBool("yaml"); v {
				cfg.Output.Format = "yaml"
			}
			cfg.Agent.Enabled, _ = flags.GetBool("agent")
			if v, err := strconv.ParseBool(os.Getenv("GOOGLE_CLI_AGENT_MODE")); err == nil && v {
				cfg.Agent.Enabled = true
			}
			ready := config.BuiltinClientID != ""
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(struct {
				BuiltinClientReady bool `json:"builtinClientReady" yaml:"builtinClientReady"`
			}{ready}, "BUILTIN_CLIENT_READY", fmt.Sprint(ready)), nil)
		},
	}
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "이 프로필의 로컬 토큰 파일을 지운다 (다시 쓰려면 auth login)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			profile, err := cfg.ResolveProfile()
			if err != nil {
				return cliutil.Args("%v", err)
			}
			path, err := cfg.TokenPath()
			if err != nil {
				return err
			}
			removed, err := (tokenstore.File{Path: path}).Remove()
			if err != nil {
				return fmt.Errorf("토큰 파일을 지울 수 없습니다 (%s): %w", path, err)
			}
			res := struct {
				Profile   string `json:"profile"`
				TokenFile string `json:"tokenFile"`
				Removed   bool   `json:"removed"`
			}{profile, path, removed}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"PROFILE", profile, "TOKEN_FILE", path, "REMOVED", fmt.Sprint(removed)), nil)
		},
	}
}
