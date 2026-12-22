// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package auth is the `auth` command: login, status, logout, export and builtin.
package auth

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/login"
	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/tokenstore"
)

// NewCommand returns the `auth` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "auth", Short: "Microsoft 계정 로그인 상태를 관리한다"}
	cmd.AddCommand(newLoginCmd(), newStatusCmd(), newLogoutCmd(), newExportCmd(), newBuiltinCmd())
	return cmd
}

type statusResult struct {
	Profile       string `json:"profile"`
	ClientID      string `json:"clientId"`
	Tenant        string `json:"tenant"`
	ConfigFromEnv bool   `json:"configFromEnv"`
	TokenFile     string `json:"tokenFile"`
	LoggedIn      bool   `json:"loggedIn"`
	// AccessTokenExpiry is when the cached access token lapses; it is
	// refreshed automatically while the refresh token is valid.
	AccessTokenExpiry string `json:"accessTokenExpiry,omitempty"`
	// RefreshTokenFingerprint is a short tag of the refresh token in use, so a
	// caller can tell whether it changed without ever seeing the token.
	RefreshTokenFingerprint string `json:"refreshTokenFingerprint,omitempty"`
	// RefreshTokenRotated is true when Microsoft rotated the refresh token
	// after the one in the config (auth.refresh_token): the config copy is
	// stale and `auth export` returns the current one to store back.
	RefreshTokenRotated bool `json:"refreshTokenRotated"`
	// BuiltinClientReady says a client is built into this CLI.
	BuiltinClientReady bool `json:"builtinClientReady"`
	// ClientSource is config, builtin or empty.
	ClientSource string `json:"clientSource"`
	// TokenSource is config, file or none.
	TokenSource string `json:"tokenSource"`
}

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "브라우저로 로그인·동의하고 리프레시 토큰을 저장한다",
		Long: `루프백 리디렉트 + PKCE로 동의를 받고 리프레시 토큰을 ~/.m365-cli/token(-프로필).json에 저장한다.
--builtin-client는 내 client_id가 설정돼 있어도 CLI에 내장된 클라이언트로 로그인한다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			if b, _ := cmd.Flags().GetBool("builtin-client"); b {
				cfg.Default.BuiltinClient = true
			}
			oc, err := cliutil.OAuth(cfg)
			if err != nil {
				return err
			}
			cl, err := cfg.OAuthClient()
			if err != nil {
				return err
			}
			builtin := cl.Source == config.SourceBuiltin
			path, err := cfg.TokenPath()
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			noBrowser, _ := cmd.Flags().GetBool("no-browser")
			timeout, _ := cmd.Flags().GetDuration("timeout")
			opts := login.Options{Out: cmd.ErrOrStderr(), Timeout: timeout}
			if !noBrowser && !cfg.Agent.Enabled {
				opts.OpenBrowser = login.OpenBrowser
			}
			tok, err := login.Login(cmd.Context(), oc, opts)
			if err != nil {
				return err
			}
			// The new login must beat a config refresh_token seeded earlier.
			err = tokenstore.File{Path: path}.Save(&tokenstore.Stored{Token: *tok, Seed: tokenstore.Fingerprint(cfg.Auth.RefreshToken), BuiltinClient: builtin})
			if err != nil {
				return fmt.Errorf("토큰을 저장할 수 없습니다: %w", err)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, statusView(cfg, path, cliutil.Credential{Token: tok, Source: "file", Client: cl, BuiltinClient: builtin}), nil)
		},
	}
	cmd.Flags().Bool("no-browser", false, "브라우저를 열지 않고 로그인 주소만 출력")
	cmd.Flags().Duration("timeout", 5*time.Minute, "브라우저 응답을 기다리는 시간")
	cmd.Flags().Bool("builtin-client", false, "CLI에 내장된 클라이언트로 로그인한다 (설정의 builtin_client와 같다)")
	return cmd
}

func statusView(cfg *config.Config, path string, cred cliutil.Credential) any {
	profile, _ := cfg.ResolveProfile()
	res := statusResult{Profile: profile, ClientID: cred.Client.ID, Tenant: cfg.OAuthTenant(),
		ConfigFromEnv: cfg.FromEnv, TokenFile: path, LoggedIn: cred.Token != nil,
		BuiltinClientReady: config.BuiltinClientID != "", ClientSource: cred.Client.Source, TokenSource: cred.Source}
	if st := cred.Token; st != nil {
		if !st.Expiry.IsZero() {
			res.AccessTokenExpiry = st.Expiry.Format(time.RFC3339)
		}
		res.RefreshTokenFingerprint = tokenstore.Fingerprint(st.RefreshToken)
		seed := tokenstore.Fingerprint(cfg.Auth.RefreshToken)
		res.RefreshTokenRotated = seed != "" && cred.Seed == seed && res.RefreshTokenFingerprint != seed
	}
	return cliutil.View(res,
		"PROFILE", res.Profile, "CLIENT_ID", res.ClientID, "CLIENT_SOURCE", res.ClientSource,
		"BUILTIN_CLIENT_READY", fmt.Sprint(res.BuiltinClientReady), "TOKEN_SOURCE", res.TokenSource, "TENANT", res.Tenant,
		"TOKEN_FILE", res.TokenFile, "LOGGED_IN", fmt.Sprint(res.LoggedIn),
		"ACCESS_TOKEN_EXPIRY", res.AccessTokenExpiry, "ROTATED", fmt.Sprint(res.RefreshTokenRotated))
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "설정·토큰 상태를 보여준다 (네트워크를 쓰지 않는다, 토큰 값은 보이지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			path, err := cfg.TokenPath()
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			stored, err := tokenstore.File{Path: path}.Load()
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, statusView(cfg, path, cliutil.Current(cfg, stored)), nil)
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
			path, err := cfg.TokenPath()
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			removed, err := tokenstore.File{Path: path}.Remove()
			if err != nil {
				return fmt.Errorf("토큰 파일을 지울 수 없습니다 (%s): %w", path, err)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.Done("logout", "tokenFile", path, "removed", fmt.Sprint(removed)), nil)
		},
	}
}

type exportResult struct {
	RefreshToken  string `json:"refresh_token" yaml:"refresh_token"`
	Fingerprint   string `json:"fingerprint" yaml:"fingerprint"`
	BuiltinClient bool   `json:"builtin_client" yaml:"builtin_client"`
}

func newExportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "export",
		Short: "지금 쓰는 리프레시 토큰을 내보낸다 (키 저장소에 다시 넣을 때 — 비밀 값이 출력된다)",
		Long: `Microsoft는 토큰을 갱신할 때 새 리프레시 토큰을 줄 수 있다. 설정(auth.refresh_token)에 넣어 둔
값은 그러면 낡은 것이 된다. 'auth status'의 refreshTokenRotated가 true이면 이 명령으로 현재 값을
받아 키 저장소의 정본에 다시 넣는다. 출력에 비밀이 들어 있으니 로그에 남기지 않는다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			if err := cfg.CheckProfile(); err != nil {
				return &cliutil.ArgError{Err: err}
			}
			path, err := cfg.TokenPath()
			if err != nil {
				return &cliutil.ArgError{Err: err}
			}
			stored, err := tokenstore.File{Path: path}.Load()
			if err != nil {
				return err
			}
			cred := cliutil.Current(cfg, stored)
			start := cred.Token
			if start == nil || start.RefreshToken == "" {
				return &cliutil.AuthError{Err: fmt.Errorf("내보낼 리프레시 토큰이 없습니다")}
			}
			res := exportResult{RefreshToken: start.RefreshToken, Fingerprint: tokenstore.Fingerprint(start.RefreshToken), BuiltinClient: cred.BuiltinClient}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res, "FINGERPRINT", res.Fingerprint,
				"BUILTIN_CLIENT", fmt.Sprint(res.BuiltinClient), "REFRESH_TOKEN", res.RefreshToken), nil)
		},
	}
}

// newBuiltinCmd answers whether the built-in client can be used without
// reading any configuration.
func newBuiltinCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "builtin",
		Short: "내장 클라이언트가 준비됐는지 답한다 (네트워크·설정을 읽지 않는다)",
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
			if v := os.Getenv("M365_CLI_AGENT_MODE"); v == "1" || strings.EqualFold(v, "true") {
				cfg.Agent.Enabled = true
			}
			ready := config.BuiltinClientID != ""
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(struct {
				BuiltinClientReady bool `json:"builtinClientReady" yaml:"builtinClientReady"`
			}{ready}, "BUILTIN_CLIENT_READY", fmt.Sprint(ready)), nil)
		},
	}
}
