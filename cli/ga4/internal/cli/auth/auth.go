// @author Seok Kyun. Choi.
// @since 2026-12-23

// Package auth is the `auth` command: the Google login through the hive cloud.
package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/ga4/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/oauthlogin"
)

const (
	service = "analytics"
	scope   = "https://www.googleapis.com/auth/analytics.readonly"
)

// OpenBrowser opens the consent URL. Tests replace it.
var OpenBrowser = oauthlogin.OpenBrowser

// NewCommand returns `auth` with login, status, export, builtin and logout.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "auth", Short: "구글 계정 로그인(하이브 클라우드)을 관리한다"}
	cmd.AddCommand(newLoginCmd(), newStatusCmd(), newExportCmd(), newBuiltinCmd(), newLogoutCmd())
	return cmd
}

type statusResult struct {
	Profile string `json:"profile"`
	// AuthMethod is what commands use now: service_account, login or adc.
	AuthMethod         string `json:"authMethod"`
	BuiltinClientReady bool   `json:"builtinClientReady"`
	ClientSource       string `json:"clientSource"`
	TokenSource        string `json:"tokenSource"`
	TokenFile          string `json:"tokenFile"`
	LoggedIn           bool   `json:"loggedIn"`
	Verified           *bool  `json:"verified,omitempty"`
	// GrantedScopes and MissingScopes are filled by login.
	GrantedScopes []string `json:"grantedScopes,omitempty"`
	MissingScopes []string `json:"missingScopes,omitempty"`
	// RefreshToken is filled only by login --print-refresh-token.
	RefreshToken string `json:"refreshToken,omitempty"`
}

func status(cfg *config.Config) (statusResult, error) {
	path, err := config.TokenPath(cfg.Active)
	if err != nil {
		return statusResult{}, err
	}
	res := statusResult{Profile: cfg.Active, AuthMethod: "adc", BuiltinClientReady: true, TokenSource: cliutil.TokenNone, TokenFile: path}
	switch {
	case cfg.Default.RefreshToken != "":
		res.TokenSource = cliutil.TokenConfig
	default:
		if _, err := (oauthlogin.File{Path: path}).Load(); err == nil {
			res.TokenSource = cliutil.TokenFile
		}
	}
	if res.LoggedIn = res.TokenSource != cliutil.TokenNone; res.LoggedIn {
		res.AuthMethod, res.ClientSource = "login", "builtin"
	}
	if cfg.Default.CredentialsFile != "" {
		res.AuthMethod = "service_account"
	}
	return res, nil
}

func view(res statusResult) any {
	row := []string{
		"PROFILE", res.Profile,
		"AUTH_METHOD", res.AuthMethod,
		"TOKEN_SOURCE", res.TokenSource,
		"TOKEN_FILE", res.TokenFile,
		"LOGGED_IN", fmt.Sprint(res.LoggedIn),
	}
	if res.RefreshToken != "" {
		row = append(row, "REFRESH_TOKEN", res.RefreshToken)
	}
	return cliutil.View(res, row...)
}

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "브라우저로 동의하고 이 프로필의 구글 계정을 저장한다",
		Long: `하이브 클라우드를 거쳐 조회 권한(analytics.readonly)에 동의한다 — 키·클라이언트 ID가 필요 없다.
토큰은 ~/.ga4-cli/token(-프로필).json에 저장한다. GA4_CLI_CONFIG_DATA로 설정을 받는 중이면 저장하지 않으므로
--print-refresh-token으로 받아 설정에 넣는다(refresh_token, builtin_client: true).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadLogin(cmd.Flags())
			if err != nil {
				return err
			}
			returnTo, _ := cmd.Flags().GetString("return-to")
			if cmd.Flags().Changed("return-to") {
				if err := oauthlogin.CheckReturnTo(returnTo); err != nil {
					return &cliutil.ArgError{Err: err}
				}
			}
			printRT, _ := cmd.Flags().GetBool("print-refresh-token")
			readOnly := configsrc.CheckWritable(config.ConfigDataEnv)
			if readOnly != nil && !printRT {
				return &cliutil.ArgError{Err: fmt.Errorf("%w — 로그인 결과를 파일에 저장할 수 없으니 --print-refresh-token으로 토큰을 받아 설정에 넣으세요", readOnly)}
			}
			noBrowser, _ := cmd.Flags().GetBool("no-browser")
			timeout, _ := cmd.Flags().GetDuration("timeout")
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			services := map[string]string{service: "readonly"}
			show := func(url string) {
				errOut := cmd.ErrOrStderr()
				fmt.Fprintf(errOut, "브라우저에서 아래 주소를 열어 동의하세요:\n%s\n", url)
				if !noBrowser {
					if err := OpenBrowser(url); err != nil {
						fmt.Fprintf(errOut, "브라우저를 자동으로 열지 못했습니다(%v) — 위 주소를 직접 여세요.\n", err)
					}
				}
			}
			var tok oauthlogin.CloudToken
			if returnTo != "" {
				tok, err = oauthlogin.Cloud{}.WebLogin(ctx, services, returnTo, cmd.ErrOrStderr())
			} else {
				tok, err = oauthlogin.Cloud{}.Login(ctx, services, show)
			}
			if err != nil {
				return err
			}
			res, err := status(cfg)
			if err != nil {
				return err
			}
			res.GrantedScopes = tok.Scopes
			if len(tok.Scopes) > 0 && !strings.Contains(" "+strings.Join(tok.Scopes, " ")+" ", " "+scope+" ") {
				res.MissingScopes = []string{scope}
				fmt.Fprintf(cmd.ErrOrStderr(), "허락되지 않은 범위가 있습니다: %s\n", scope)
			}
			res.LoggedIn, res.ClientSource = true, "builtin"
			if readOnly == nil {
				if err := (oauthlogin.File{Path: res.TokenFile}).Save(oauthlogin.Stored{BuiltinClient: true}.With(tok.Token)); err != nil {
					return err
				}
				res.TokenSource = cliutil.TokenFile
				if res.AuthMethod != "service_account" {
					res.AuthMethod = "login"
				}
			}
			if res.AuthMethod == "service_account" {
				fmt.Fprintln(cmd.ErrOrStderr(), "이 프로필은 credentials_file이 있어 서비스 계정이 로그인보다 먼저 쓰입니다.")
			}
			if cfg.Default.RefreshToken != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), "설정의 refresh_token이 토큰 파일보다 먼저 쓰입니다 — 새 로그인을 쓰려면 설정 값을 바꾸세요.")
			}
			if printRT {
				res.RefreshToken = tok.RefreshToken
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, view(res), nil)
		},
	}
	cmd.Flags().Bool("no-browser", false, "브라우저를 열지 않고 동의 URL만 출력")
	cmd.Flags().Duration("timeout", 5*time.Minute, "브라우저 응답을 기다리는 시간")
	cmd.Flags().Bool("print-refresh-token", false, "결과에 리프레시 토큰을 싣는다 (비밀 값 — 키 저장소에 넣을 때만)")
	cmd.Flags().Bool("builtin-client", false, "하이브 클라우드로 로그인한다 (이 CLI의 유일한 로그인 길)")
	cmd.Flags().String("return-to", "", "다른 기기의 브라우저에서 동의를 끝낼 때 돌아올 https 주소 (브라우저를 열지 않고 stderr에 web_login JSON 한 줄을 쓴다)")
	return cmd
}

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "이 프로필이 무엇으로 연결되는지 보여 준다 (기본은 네트워크를 쓰지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadLogin(cmd.Flags())
			if err != nil {
				return err
			}
			res, err := status(cfg)
			if err != nil {
				return err
			}
			if verify, _ := cmd.Flags().GetBool("verify"); verify {
				src, _, err := cliutil.LoginSource(cfg)
				if err != nil {
					return err
				}
				if src == nil {
					return &cliutil.AuthError{Err: errors.New("로그인되어 있지 않습니다. auth login을 실행하세요")}
				}
				src.Force = true
				ctx, cancel := cliutil.Timeout(cfg)
				defer cancel()
				if _, err := src.Token(ctx); err != nil {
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
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			src, _, err := cliutil.LoginSource(cfg)
			if err != nil {
				return err
			}
			if src == nil || src.RefreshToken == "" {
				return &cliutil.AuthError{Err: fmt.Errorf("내보낼 리프레시 토큰이 없습니다 (프로필 %s)", cfg.Active)}
			}
			sum := sha256.Sum256([]byte(src.RefreshToken))
			res := exportResult{RefreshToken: src.RefreshToken, Fingerprint: hex.EncodeToString(sum[:])[:12], BuiltinClient: true}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"FINGERPRINT", res.Fingerprint, "BUILTIN_CLIENT", "true", "REFRESH_TOKEN", res.RefreshToken), nil)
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
			if v, err := strconv.ParseBool(os.Getenv("GA4_CLI_AGENT_MODE")); err == nil && v {
				cfg.Agent.Enabled = true
			}
			st := oauthlogin.Cloud{}.Readiness(cmd.Context(), service)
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

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "이 프로필의 로컬 토큰 파일을 지운다 (다시 쓰려면 auth login)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadLogin(cmd.Flags())
			if err != nil {
				return err
			}
			path, err := config.TokenPath(cfg.Active)
			if err != nil {
				return err
			}
			removed, err := (oauthlogin.File{Path: path}).Remove()
			if err != nil {
				return err
			}
			res := struct {
				Profile   string `json:"profile"`
				TokenFile string `json:"tokenFile"`
				Removed   bool   `json:"removed"`
			}{cfg.Active, path, removed}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, cliutil.View(res,
				"PROFILE", cfg.Active, "TOKEN_FILE", path, "REMOVED", fmt.Sprint(removed)), nil)
		},
	}
}
