// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package auth is the `auth` command: login, status, logout and export.
package auth

import (
	"fmt"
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
	cmd.AddCommand(newLoginCmd(), newStatusCmd(), newLogoutCmd(), newExportCmd())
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
}

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "브라우저로 로그인·동의하고 리프레시 토큰을 저장한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			oc, err := cliutil.OAuth(cfg)
			if err != nil {
				return err
			}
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
			err = tokenstore.File{Path: path}.Save(&tokenstore.Stored{Token: *tok, Seed: tokenstore.Fingerprint(cfg.Auth.RefreshToken)})
			if err != nil {
				return fmt.Errorf("토큰을 저장할 수 없습니다: %w", err)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, statusView(cfg, path, tokenstore.Stored{Token: *tok}, true), nil)
		},
	}
	cmd.Flags().Bool("no-browser", false, "브라우저를 열지 않고 로그인 주소만 출력")
	cmd.Flags().Duration("timeout", 5*time.Minute, "브라우저 응답을 기다리는 시간")
	return cmd
}

func statusView(cfg *config.Config, path string, st tokenstore.Stored, loggedIn bool) any {
	profile, _ := cfg.ResolveProfile()
	res := statusResult{Profile: profile, ClientID: cfg.Default.ClientID, Tenant: cfg.OAuthTenant(),
		ConfigFromEnv: cfg.FromEnv, TokenFile: path, LoggedIn: loggedIn}
	if loggedIn {
		if !st.Expiry.IsZero() {
			res.AccessTokenExpiry = st.Expiry.Format(time.RFC3339)
		}
		res.RefreshTokenFingerprint = tokenstore.Fingerprint(st.RefreshToken)
		seed := tokenstore.Fingerprint(cfg.Auth.RefreshToken)
		res.RefreshTokenRotated = seed != "" && st.Seed == seed && res.RefreshTokenFingerprint != seed
	}
	return cliutil.View(res,
		"PROFILE", res.Profile, "CLIENT_ID", res.ClientID, "TENANT", res.Tenant,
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
			start, seed := cliutil.StartToken(cfg, stored)
			st := tokenstore.Stored{}
			if start != nil {
				st = tokenstore.Stored{Token: *start, Seed: seed}
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, statusView(cfg, path, st, start != nil), nil)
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

func newExportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "export",
		Short: "지금 쓰는 리프레시 토큰을 내보낸다 (하이브 키 저장소에 다시 넣을 때 — 비밀 값이 출력된다)",
		Long: `Microsoft는 토큰을 갱신할 때 새 리프레시 토큰을 줄 수 있다. 설정(auth.refresh_token)에 넣어 둔
값은 그러면 낡은 것이 된다. 'auth status'의 refreshTokenRotated가 true이면 이 명령으로 현재 값을
받아 키 저장소의 정본에 다시 넣는다. 출력에 비밀이 들어 있으니 로그에 남기지 않는다.`,
		Args: cobra.NoArgs,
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
			start, _ := cliutil.StartToken(cfg, stored)
			if start == nil || start.RefreshToken == "" {
				return &cliutil.AuthError{Err: fmt.Errorf("내보낼 리프레시 토큰이 없습니다")}
			}
			res := map[string]string{"refresh_token": start.RefreshToken, "fingerprint": tokenstore.Fingerprint(start.RefreshToken)}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res, "FINGERPRINT", res["fingerprint"], "REFRESH_TOKEN", start.RefreshToken), nil)
		},
	}
}
