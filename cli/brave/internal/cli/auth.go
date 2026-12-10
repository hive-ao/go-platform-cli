// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/brave/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/brave"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Brave Search API 구독 토큰을 관리한다 (login·status·logout)",
		Long: `토큰은 Brave Search API 대시보드(https://api-dashboard.search.brave.com)의 구독 토큰이다.
하이브가 쓸 때는 키 저장소의 값을 BRAVE_CLI_TOKEN 환경변수로 넣는다 — 그 경우 login은 필요 없다.`,
	}
	cmd.AddCommand(newLoginCmd(), newStatusCmd(), newLogoutCmd())
	return cmd
}

// mask는 토큰을 끝 4자만 남기고 가린다.
func mask(tok string) string {
	if len(tok) <= 8 {
		return "****"
	}
	return "****" + tok[len(tok)-4:]
}

func isInteractive(in io.Reader) (*os.File, bool) {
	f, ok := in.(*os.File)
	return f, ok && term.IsTerminal(int(f.Fd()))
}

// probe는 토큰이 통하는지 한 번 불러 본다(웹 검색 1건). 429는 인증이 된 것이므로 통과로 본다.
func probe(ctx context.Context, c *brave.Client) (brave.RateLimit, error) {
	r, err := c.WebSearch(ctx, "brave", brave.SearchOptions{Count: 1})
	if err != nil {
		var ae *brave.APIError
		if errors.As(err, &ae) && ae.StatusCode == 429 {
			return ae.RateLimit, err
		}
		return brave.RateLimit{}, err
	}
	return r.RateLimit, nil
}

type loginResult struct {
	Saved    bool             `json:"saved" yaml:"saved"`
	Verified bool             `json:"verified" yaml:"verified"`
	Path     string           `json:"path" yaml:"path"`
	Token    string           `json:"token" yaml:"token"`
	Warning  string           `json:"warning,omitempty" yaml:"warning,omitempty"`
	Limit    *brave.RateLimit `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty"`
}

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "구독 토큰을 입력받아 확인하고 설정 파일에 저장한다",
		Long: `토큰을 한 번 호출해 확인한 뒤 ~/.brave-cli/config.yaml(권한 600)에 저장한다.
터미널이면 입력을 숨겨 묻고, 아니면 --token-stdin으로 표준 입력 첫 줄을 읽는다.
토큰을 플래그 값으로 받지 않는다(프로세스 목록에 남는다). 확인 없이 저장하려면 --no-verify.
BRAVE_CLI_CONFIG_DATA가 있으면 설정을 파일에 저장할 수 없어 거절한다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			var tok string
			stdin, _ := cmd.Flags().GetBool("token-stdin")
			switch {
			case stdin:
				line, rerr := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				if rerr != nil && rerr != io.EOF {
					return fmt.Errorf("입력을 읽을 수 없습니다: %w", rerr)
				}
				tok = strings.TrimSpace(line)
			default:
				f, ok := isInteractive(cmd.InOrStdin())
				if !ok {
					return argf("대화형 터미널이 아닙니다 — --token-stdin으로 표준 입력에 토큰을 주세요")
				}
				fmt.Fprint(cmd.ErrOrStderr(), "Brave Search API 구독 토큰(입력은 보이지 않습니다): ")
				b, rerr := term.ReadPassword(int(f.Fd()))
				fmt.Fprintln(cmd.ErrOrStderr())
				if rerr != nil {
					return fmt.Errorf("입력을 읽을 수 없습니다: %w", rerr)
				}
				tok = strings.TrimSpace(string(b))
			}
			if tok == "" {
				return argf("토큰이 비어 있습니다")
			}

			res := loginResult{Path: cfg.Path, Token: mask(tok)}
			noVerify, _ := cmd.Flags().GetBool("no-verify")
			if !noVerify {
				c, nerr := brave.New(brave.Options{Token: tok, BaseURL: cfg.BaseURL, Timeout: time.Duration(cfg.Timeout) * time.Second})
				if nerr != nil {
					return nerr
				}
				ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(cfg.Timeout)*time.Second)
				defer cancel()
				limit, perr := probe(ctx, c)
				res.Limit = rl(limit)
				if perr != nil {
					var ae *brave.APIError
					if errors.As(perr, &ae) && ae.StatusCode == 429 {
						res.Warning = "토큰은 유효하지만 지금 호출 한도에 걸려 있습니다: " + perr.Error()
					} else {
						return fmt.Errorf("토큰을 확인하지 못해 저장하지 않았습니다: %w", perr)
					}
				} else {
					res.Verified = true
				}
			}
			if err := config.SaveToken(cfg.Path, tok); err != nil {
				return err
			}
			res.Saved = true
			if !cfg.Agent.Enabled && cfg.Output.Format == "human" {
				fmt.Fprintf(cmd.OutOrStdout(), "토큰 %s 저장됨: %s%s\n", res.Token, res.Path, map[bool]string{true: " (확인됨)", false: ""}[res.Verified])
				if res.Warning != "" {
					fmt.Fprintln(cmd.OutOrStdout(), res.Warning)
				}
				return nil
			}
			return writeResult(cmd.OutOrStdout(), cfg, res, nil)
		},
	}
	cmd.Flags().Bool("token-stdin", false, "표준 입력 첫 줄을 토큰으로 읽는다")
	cmd.Flags().Bool("no-verify", false, "저장 전에 호출해 확인하지 않는다")
	return cmd
}

type statusResult struct {
	LoggedIn bool             `json:"logged_in" yaml:"logged_in"`
	Source   string           `json:"source,omitempty" yaml:"source,omitempty"`
	Token    string           `json:"token,omitempty" yaml:"token,omitempty"`
	Path     string           `json:"path" yaml:"path"`
	Verified *bool            `json:"verified,omitempty" yaml:"verified,omitempty"`
	Error    string           `json:"error,omitempty" yaml:"error,omitempty"`
	Limit    *brave.RateLimit `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty"`
}

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "토큰이 어디서 오는지 보이고, --verify면 호출해 확인한다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			res := statusResult{LoggedIn: cfg.Token != "", Source: cfg.TokenSource, Path: cfg.Path}
			if cfg.Token != "" {
				res.Token = mask(cfg.Token)
			}
			if v, _ := cmd.Flags().GetBool("verify"); v && cfg.Token != "" {
				c, nerr := brave.New(brave.Options{Token: cfg.Token, BaseURL: cfg.BaseURL, Timeout: time.Duration(cfg.Timeout) * time.Second})
				if nerr != nil {
					return nerr
				}
				ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(cfg.Timeout)*time.Second)
				defer cancel()
				limit, perr := probe(ctx, c)
				res.Limit = rl(limit)
				ok := perr == nil
				var ae *brave.APIError
				if errors.As(perr, &ae) && ae.StatusCode == 429 {
					ok = true
				}
				res.Verified = &ok
				if perr != nil {
					res.Error = perr.Error()
				}
			}
			if !cfg.Agent.Enabled && cfg.Output.Format == "human" {
				w := cmd.OutOrStdout()
				if !res.LoggedIn {
					fmt.Fprintln(w, "토큰 없음 — 'brave-cli auth login' 또는 BRAVE_CLI_TOKEN")
					return nil
				}
				fmt.Fprintf(w, "토큰 %s (출처: %s)\n", res.Token, res.Source)
				if res.Verified != nil {
					if *res.Verified {
						fmt.Fprintln(w, "확인됨")
					} else {
						fmt.Fprintln(w, "확인 실패: "+res.Error)
					}
				}
				return nil
			}
			return writeResult(cmd.OutOrStdout(), cfg, res, nil)
		},
	}
	cmd.Flags().Bool("verify", false, "한 번 호출해 토큰이 통하는지 확인(요금제 호출 1회 소모)")
	return cmd
}

type logoutResult struct {
	Removed bool   `json:"removed" yaml:"removed"`
	Path    string `json:"path" yaml:"path"`
	Note    string `json:"note,omitempty" yaml:"note,omitempty"`
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "설정 파일에서 토큰을 지운다 (환경변수 토큰은 건드리지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			res := logoutResult{Path: cfg.Path}
			if cfg.TokenSource == config.SourceFile {
				if err := config.SaveToken(cfg.Path, ""); err != nil {
					return err
				}
				res.Removed = true
			}
			if os.Getenv(config.TokenEnv) != "" {
				res.Note = config.TokenEnv + " 환경변수가 설정돼 있어 토큰이 계속 쓰입니다"
			}
			if !cfg.Agent.Enabled && cfg.Output.Format == "human" {
				if res.Removed {
					fmt.Fprintf(cmd.OutOrStdout(), "토큰을 지웠습니다: %s\n", res.Path)
				} else {
					fmt.Fprintln(cmd.OutOrStdout(), "설정 파일에 저장된 토큰이 없습니다")
				}
				if res.Note != "" {
					fmt.Fprintln(cmd.OutOrStdout(), res.Note)
				}
				return nil
			}
			return writeResult(cmd.OutOrStdout(), cfg, res, nil)
		},
	}
}
