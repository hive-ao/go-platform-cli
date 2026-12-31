// @author Seok Kyun. Choi.
// @since 2026-10-09
package auth

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/oauth2"

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/login"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/tokenstore"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

// NewCommand returns the `auth` command with login, status, export, builtin and logout.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "YouTube OAuth 로그인 상태를 관리한다",
	}

	cmd.AddCommand(newLoginCmd())
	cmd.AddCommand(newStatusCmd())
	cmd.AddCommand(newExportCmd())
	cmd.AddCommand(newBuiltinCmd())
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
	// BuiltinClientReady reports that this build has the hive cloud login
	// (always true); whether it is open now is what auth builtin asks.
	BuiltinClientReady bool `json:"builtinClientReady"`
	// ClientSource is config, file:<path>, builtin or empty.
	ClientSource string `json:"clientSource"`
	// TokenSource is config, file or none.
	TokenSource string `json:"tokenSource"`
	// RefreshTokenRotated means the config's refresh_token is out of date and
	// auth export gives the new value.
	RefreshTokenRotated bool `json:"refreshTokenRotated"`
	// GrantedScopes are the scopes a cloud login was given; MissingScopes are
	// the ones this CLI needs that were left out.
	GrantedScopes []string `json:"grantedScopes,omitempty"`
	MissingScopes []string `json:"missingScopes,omitempty"`
	// RefreshToken is filled only by login --print-refresh-token.
	RefreshToken string `json:"refreshToken,omitempty"`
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
		Long: `브라우저 동의(PKCE)로 리프레시 토큰을 받아 토큰 파일에 저장한다. 내 OAuth 클라이언트가 없으면
하이브 클라우드를 거쳐 로그인한다 — 키·클라이언트 ID가 필요 없다.
YOUTUBE_CLI_CONFIG_DATA로 설정을 받는 중이면 파일에 저장하지 않으므로 --print-refresh-token으로
토큰을 받아 설정에 넣는다.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, profile, secretPath, tokenPath, err := resolve(cmd)
			if err != nil {
				return err
			}
			returnTo, _ := cmd.Flags().GetString("return-to")
			if cmd.Flags().Changed("return-to") {
				if err := oauthlogin.CheckReturnTo(returnTo); err != nil {
					return cliutil.Args("%v", err)
				}
			}
			printRT, _ := cmd.Flags().GetBool("print-refresh-token")
			readOnly := configsrc.CheckWritable(config.ConfigDataEnv)
			if readOnly != nil && !printRT {
				return cliutil.Args("%v — 로그인 결과를 파일에 저장할 수 없으니 --print-refresh-token으로 토큰을 받아 설정에 넣으세요", readOnly)
			}
			builtin, _ := cmd.Flags().GetBool("builtin-client")
			client, err := cfg.OAuthClient(builtin || cfg.Default.BuiltinClient)
			if errors.Is(err, config.ErrNoClient) {
				return &cliutil.AuthError{Err: fmt.Errorf("OAuth 클라이언트 파일이 없습니다 (%s) — README의 'OAuth 클라이언트 준비'를 먼저 하세요", secretPath)}
			}
			if err != nil {
				return cliutil.ClientError(cfg, err)
			}

			if returnTo != "" && !client.Builtin() {
				return cliutil.Args("--return-to는 하이브 로그인에서만 씁니다 — 내 OAuth 클라이언트가 있으면 --builtin-client를 함께 주세요")
			}

			noBrowser, _ := cmd.Flags().GetBool("no-browser")
			timeout, _ := cmd.Flags().GetDuration("timeout")
			opts := login.Options{Out: cmd.ErrOrStderr(), Timeout: timeout, ReturnTo: returnTo}
			if !noBrowser {
				opts.OpenBrowser = login.OpenBrowser
			}
			// The new token beats the config's refresh_token until that value changes.
			seed := tokenstore.Fingerprint(cfg.Default.RefreshToken)
			var store login.Store
			var tok *oauth2.Token
			var granted []string
			if client.Builtin() {
				if tok, granted, err = login.Cloud(cmd.Context(), opts); err != nil {
					return err
				}
				if readOnly == nil {
					store = tokenstore.File{Path: tokenPath, Builtin: true, Granted: granted, Seed: seed}
					if err := store.Save(cmd.Context(), tok); err != nil {
						return fmt.Errorf("토큰을 저장할 수 없습니다: %w", err)
					}
				}
			} else {
				if readOnly == nil {
					store = tokenstore.File{Path: tokenPath, Seed: seed}
				}
				if tok, err = login.WithConfig(cmd.Context(), client.OAuth, store, opts); err != nil {
					return err
				}
			}
			missing := missingScopes(granted)
			if len(missing) > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "허락되지 않은 범위가 있습니다: %s\n", strings.Join(missing, " "))
			}
			if cfg.Default.RefreshToken != "" {
				msg := "설정의 refresh_token 대신 새 로그인을 씁니다(설정 값을 바꾸면 다시 설정이 쓰입니다) — 설정에 넣을 값은 auth export입니다."
				if store == nil {
					msg = "새 로그인은 파일에 저장하지 않았습니다 — 설정의 refresh_token을 바꾸세요."
				}
				fmt.Fprintln(cmd.ErrOrStderr(), msg)
			}

			res := statusResult{Profile: profile, ClientSecretFile: secretPath, ClientSecretFound: fileExists(secretPath),
				LoggedIn: true, AccessTokenExpiry: expiry(tok.Expiry), BuiltinClientReady: true,
				ClientSource: client.Source, TokenSource: "none", GrantedScopes: granted, MissingScopes: missing}
			if store != nil {
				res.TokenFile, res.TokenSource = tokenPath, "file"
			}
			row := []string{"PROFILE", profile, "TOKEN_FILE", res.TokenFile, "LOGGED_IN", "true"}
			if printRT {
				res.RefreshToken = tok.RefreshToken
				row = append(row, "REFRESH_TOKEN", tok.RefreshToken)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res, row...), nil)
		},
	}
	cmd.Flags().Bool("no-browser", false, "브라우저를 열지 않고 동의 URL만 출력")
	cmd.Flags().Duration("timeout", 5*time.Minute, "브라우저 응답을 기다리는 시간")
	cmd.Flags().Bool("builtin-client", false, "내 OAuth 클라이언트가 있어도 하이브 클라우드로 로그인")
	cmd.Flags().Bool("print-refresh-token", false, "결과에 리프레시 토큰을 싣는다 (비밀 값 — 키 저장소에 넣을 때만)")
	cmd.Flags().String("return-to", "", "다른 기기의 브라우저에서 동의를 끝낼 때 돌아올 https 주소 (하이브 로그인만. 브라우저를 열지 않고 stderr에 web_login JSON 한 줄을 쓴다)")
	return cmd
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "클라이언트와 토큰이 어디서 오는지 보여준다 (네트워크를 쓰지 않는다)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, profile, secretPath, tokenPath, err := resolve(cmd)
			if err != nil {
				return err
			}
			res := statusResult{Profile: profile, ClientSecretFile: secretPath, ClientSecretFound: fileExists(secretPath),
				TokenFile: tokenPath, BuiltinClientReady: true, TokenSource: "none"}
			cred, err := cliutil.Resolve(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			builtin := cred.Builtin
			res.LoggedIn, res.TokenSource, res.RefreshTokenRotated = cred.Source != "none", cred.Source, cred.Rotated
			if cred.Source == "file" {
				res.AccessTokenExpiry = expiry(cred.Expiry)
				res.GrantedScopes = cred.File.Granted
				res.MissingScopes = missingScopes(res.GrantedScopes)
			}
			// A missing or broken client leaves clientSource empty.
			pick := cfg.OAuthClient
			if res.LoggedIn {
				pick = cfg.TokenClient
			}
			if client, err := pick(builtin); err == nil {
				res.ClientSource = client.Source
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"PROFILE", res.Profile,
				"CLIENT_SECRET", fmt.Sprintf("%s (found=%t)", res.ClientSecretFile, res.ClientSecretFound),
				"CLIENT_SOURCE", res.ClientSource,
				"BUILTIN_CLIENT_READY", fmt.Sprint(res.BuiltinClientReady),
				"TOKEN_FILE", res.TokenFile,
				"TOKEN_SOURCE", res.TokenSource,
				"ROTATED", fmt.Sprint(res.RefreshTokenRotated),
				"LOGGED_IN", fmt.Sprint(res.LoggedIn),
				"ACCESS_TOKEN_EXPIRY", res.AccessTokenExpiry), nil)
		},
	}
}

type exportResult struct {
	RefreshToken  string `json:"refresh_token"`
	Fingerprint   string `json:"fingerprint"`
	BuiltinClient bool   `json:"builtin_client"`
}

func newExportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "export",
		Short: "지금 쓰는 리프레시 토큰을 내보낸다 (비밀 값이 출력된다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, profile, _, _, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := cfg.CheckProfile(); err != nil {
				return &cliutil.ArgError{Err: err}
			}
			cred, err := cliutil.Resolve(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			if cred.Err != nil {
				return cred.Err
			}
			if cred.RefreshToken == "" {
				return &cliutil.AuthError{Err: fmt.Errorf("내보낼 리프레시 토큰이 없습니다 (프로필 %s)", profile)}
			}
			res := exportResult{RefreshToken: cred.RefreshToken, BuiltinClient: cred.Builtin}
			if cred.Source == "config" {
				if client, err := cfg.TokenClient(cred.Builtin); err == nil {
					res.BuiltinClient = client.Builtin()
				}
			}
			res.Fingerprint = tokenstore.Fingerprint(res.RefreshToken)
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"FINGERPRINT", res.Fingerprint,
				"BUILTIN_CLIENT", fmt.Sprint(res.BuiltinClient),
				"REFRESH_TOKEN", res.RefreshToken), nil)
		},
	}
}

// newBuiltinCmd answers whether the hive cloud login can be used now, without
// reading any configuration.
func newBuiltinCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "builtin",
		Short: "하이브 로그인을 쓸 수 있는지와 켜진 서비스를 답한다 (설정은 읽지 않는다)",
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
			if v, err := strconv.ParseBool(os.Getenv("YOUTUBE_CLI_AGENT_MODE")); err == nil && v {
				cfg.Agent.Enabled = true
			}
			st := oauthlogin.Cloud{}.Readiness(cmd.Context(), "youtube")
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(struct {
				BuiltinClientReady bool     `json:"builtinClientReady"`
				ReadyServices      []string `json:"readyServices"`
				NotReadyReason     string   `json:"notReadyReason,omitempty"`
				WebReturn          bool     `json:"webReturn"`
			}{st.Ready, st.Services, st.Reason, true}, "BUILTIN_CLIENT_READY", fmt.Sprint(st.Ready),
				"READY_SERVICES", strings.Join(st.Services, " "), "NOT_READY_REASON", st.Reason, "WEB_RETURN", "true"), nil)
		},
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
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

// missingScopes are the scopes this CLI uses that a cloud login did not get.
func missingScopes(granted []string) []string {
	if len(granted) == 0 {
		return nil
	}
	var out []string
	for _, want := range []string{"https://www.googleapis.com/auth/youtube.force-ssl", "https://www.googleapis.com/auth/yt-analytics.readonly"} {
		if !slices.Contains(granted, want) {
			out = append(out, want)
		}
	}
	return out
}
