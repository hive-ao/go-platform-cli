// @author Seok Kyun. Choi.
// @since 2026-10-09
package auth

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/login"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/tokenstore"
)

// NewCommand returns the `auth` command with login, status and logout.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "YouTube OAuth 로그인 상태를 관리한다",
	}

	cmd.AddCommand(newLoginCmd())
	cmd.AddCommand(newStatusCmd())
	cmd.AddCommand(newLogoutCmd())

	return cmd
}

type statusResult struct {
	Profile           string `json:"profile"`
	ClientSecretFile  string `json:"clientSecretFile"`
	ClientSecretFound bool   `json:"clientSecretFound"`
	TokenFile         string `json:"tokenFile"`
	LoggedIn          bool   `json:"loggedIn"`
	// AccessTokenExpiry is when the cached access token lapses; it is
	// refreshed automatically while the refresh token is valid.
	AccessTokenExpiry string `json:"accessTokenExpiry,omitempty"`
}

func resolve(cmd *cobra.Command) (*config.Config, string, string, string, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return nil, "", "", "", err
	}
	profile, err := cfg.ResolveProfile()
	if err != nil {
		return nil, "", "", "", &cliutil.ArgError{Err: err}
	}
	secretPath, err := cfg.ClientSecretPath()
	if err != nil {
		return nil, "", "", "", err
	}
	tokenPath, err := cfg.TokenPath()
	if err != nil {
		return nil, "", "", "", err
	}
	return cfg, profile, secretPath, tokenPath, nil
}

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "브라우저로 동의하고 리프레시 토큰을 저장한다",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, profile, secretPath, tokenPath, err := resolve(cmd)
			if err != nil {
				return err
			}
			secret, err := os.ReadFile(secretPath)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					return &cliutil.AuthError{Err: fmt.Errorf("OAuth 클라이언트 파일이 없습니다 (%s) — README의 'OAuth 클라이언트 준비'를 먼저 하세요", secretPath)}
				}
				return fmt.Errorf("OAuth 클라이언트 파일을 읽을 수 없습니다 (%s): %w", secretPath, err)
			}

			noBrowser, _ := cmd.Flags().GetBool("no-browser")
			timeout, _ := cmd.Flags().GetDuration("timeout")
			opts := login.Options{Out: cmd.ErrOrStderr(), Timeout: timeout}
			if !noBrowser {
				opts.OpenBrowser = login.OpenBrowser
			}
			tok, err := login.Login(cmd.Context(), secret, tokenstore.File{Path: tokenPath}, opts)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(
				statusResult{Profile: profile, ClientSecretFile: secretPath, ClientSecretFound: true, TokenFile: tokenPath, LoggedIn: true, AccessTokenExpiry: expiry(tok.Expiry)},
				"PROFILE", profile, "TOKEN_FILE", tokenPath, "LOGGED_IN", "true"), nil)
		},
	}
	cmd.Flags().Bool("no-browser", false, "브라우저를 열지 않고 동의 URL만 출력")
	cmd.Flags().Duration("timeout", 5*time.Minute, "브라우저 응답을 기다리는 시간")
	return cmd
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "클라이언트 파일과 토큰 존재 여부를 보여준다 (네트워크를 쓰지 않는다)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, profile, secretPath, tokenPath, err := resolve(cmd)
			if err != nil {
				return err
			}
			res := statusResult{Profile: profile, ClientSecretFile: secretPath, TokenFile: tokenPath}
			if _, err := os.Stat(secretPath); err == nil {
				res.ClientSecretFound = true
			}
			if tok, err := (tokenstore.File{Path: tokenPath}).Load(cmd.Context()); err == nil {
				res.LoggedIn = true
				res.AccessTokenExpiry = expiry(tok.Expiry)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"PROFILE", res.Profile,
				"CLIENT_SECRET", fmt.Sprintf("%s (found=%t)", res.ClientSecretFile, res.ClientSecretFound),
				"TOKEN_FILE", res.TokenFile,
				"LOGGED_IN", fmt.Sprint(res.LoggedIn),
				"ACCESS_TOKEN_EXPIRY", res.AccessTokenExpiry), nil)
		},
	}
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "이 프로필의 로컬 토큰 파일을 삭제한다 (다시 쓰려면 auth login)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, profile, _, tokenPath, err := resolve(cmd)
			if err != nil {
				return err
			}
			removed, err := (tokenstore.File{Path: tokenPath}).Remove()
			if err != nil {
				return fmt.Errorf("토큰 파일을 삭제할 수 없습니다 (%s): %w", tokenPath, err)
			}
			res := struct {
				Profile   string `json:"profile"`
				TokenFile string `json:"tokenFile"`
				Removed   bool   `json:"removed"`
			}{profile, tokenPath, removed}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"PROFILE", profile, "TOKEN_FILE", tokenPath, "REMOVED", fmt.Sprint(removed)), nil)
		},
	}
}

func expiry(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}
