// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package auth는 로그인(토큰 저장)·상태·로그아웃 명령이다.
package auth

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/notion/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
)

// NewCommand는 auth 명령이다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "내부 통합 토큰 로그인·상태·로그아웃",
		Long: `노션에서 만든 내부 통합(integration) 토큰을 프로필에 저장·확인·지운다.
토큰은 노션 › 설정 › 연결 › 통합 개발(또는 notion.so/profile/integrations)에서 만든 통합의
'내부 통합 시크릿'이다. 통합이 읽을 페이지·데이터베이스는 노션에서 그 통합에 공유(연결)해야 보인다.
토큰을 설정 파일 없이 쓰려면 NOTION_CLI_TOKEN 또는 NOTION_CLI_CONFIG_DATA를 쓴다.`,
	}
	cmd.AddCommand(newLoginCmd(), newStatusCmd(), newLogoutCmd())
	return cmd
}

type statusData struct {
	LoggedIn  bool   `json:"logged_in"`
	Profile   string `json:"profile"`
	Source    string `json:"source,omitempty"`
	Bot       string `json:"bot,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	Message   string `json:"message,omitempty"`
}

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "토큰을 확인하고 프로필에 저장한다",
		Long: `--token-stdin이면 표준 입력 한 줄을, --token이면 그 값을, 둘 다 없고 터미널이면
화면에 보이지 않게 입력받는다. 저장 전에 users/me로 토큰을 확인한다(--no-verify로 건너뜀).
설정 파일은 권한 600이다. NOTION_CLI_CONFIG_DATA가 있으면 파일에 저장할 수 없어 거절한다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			f := cmd.Flags()
			path, err := config.ResolvePath(f)
			if err != nil {
				return err
			}
			name, _ := f.GetString("profile")
			if name == "" {
				name = config.DefaultProfile
			}
			token, _ := f.GetString("token")
			fromStdin, _ := f.GetBool("token-stdin")
			switch {
			case token != "" && fromStdin:
				return &cliutil.ArgError{Err: errors.New("--token과 --token-stdin은 함께 쓸 수 없습니다")}
			case fromStdin:
				line, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				if err != nil && err != io.EOF {
					return fmt.Errorf("표준 입력을 읽을 수 없습니다: %w", err)
				}
				token = strings.TrimSpace(line)
			case token == "":
				in, ok := cmd.InOrStdin().(*os.File)
				if !ok || !term.IsTerminal(int(in.Fd())) {
					return &cliutil.ArgError{Err: errors.New("--token·--token-stdin을 주거나 대화형 터미널에서 실행해야 합니다")}
				}
				fmt.Fprint(cmd.ErrOrStderr(), "내부 통합 토큰 (입력은 보이지 않습니다): ")
				b, err := term.ReadPassword(int(in.Fd()))
				fmt.Fprintln(cmd.ErrOrStderr())
				if err != nil {
					return fmt.Errorf("토큰을 읽을 수 없습니다: %w", err)
				}
				token = strings.TrimSpace(string(b))
			}
			if token == "" {
				return &cliutil.ArgError{Err: errors.New("토큰이 비어 있습니다")}
			}

			cfg, err := config.Load(f)
			if err != nil {
				return err
			}
			p := config.Profile{Token: token}
			if f.Changed("url") {
				p.URL, _ = f.GetString("url")
			}
			if v, _ := f.GetString("notion-version"); v != "" {
				p.Version = v
			}
			data := statusData{Profile: name, Source: path}
			if noVerify, _ := f.GetBool("no-verify"); !noVerify {
				url := cfg.Profile.URL
				if p.URL != "" {
					url = p.URL
				}
				ver := cfg.Profile.Version
				if p.Version != "" {
					ver = p.Version
				}
				c, err := notion.New(notion.Options{BaseURL: url, Token: token, Version: ver})
				if err != nil {
					return &cliutil.ArgError{Err: err}
				}
				ctx, cancel := cliutil.Timeout(cfg, cmd.Context())
				defer cancel()
				raw, err := c.Me(ctx)
				if err != nil {
					return fmt.Errorf("토큰을 확인하지 못해 저장하지 않았습니다: %w", err)
				}
				data.Bot, data.Workspace = botInfo(raw)
			}
			if err := config.SaveProfile(path, name, p); err != nil {
				return err
			}
			data.LoggedIn = true
			data.Message = fmt.Sprintf("프로필 %q에 토큰을 저장했습니다", name)
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, data, nil)
		},
	}
	cmd.Flags().String("token", "", "내부 통합 토큰 (셸 기록에 남으므로 --token-stdin 권장)")
	cmd.Flags().Bool("token-stdin", false, "표준 입력 한 줄을 토큰으로 읽는다")
	cmd.Flags().Bool("no-verify", false, "저장 전에 users/me로 확인하지 않는다")
	cmd.Flags().String("notion-version", "", "Notion-Version 헤더 값을 프로필에 저장한다")
	return cmd
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "토큰이 있고 통하는지 확인한다 (users/me)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			data := statusData{Profile: cfg.ProfileName}
			if cfg.Profile.Token == "" {
				data.Message = "토큰이 없습니다 — notion-cli auth login"
				return cliutil.WriteResult(cmd.OutOrStdout(), cfg, data, nil)
			}
			data.Source = tokenSource(cmd)
			return cliutil.Run(cmd, func(ctx context.Context, c *notion.Client) (any, *cliutil.Meta, error) {
				raw, err := c.Me(ctx)
				if err != nil {
					return nil, nil, err
				}
				data.LoggedIn = true
				data.Bot, data.Workspace = botInfo(raw)
				return data, nil, nil
			})
		},
	}
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "프로필의 토큰을 설정 파일에서 지운다",
		Long: `프로필의 토큰만 지운다(다른 값·프로필은 그대로). 노션 쪽 통합 토큰은 폐기되지 않는다 —
폐기는 노션의 통합 설정에서 한다. NOTION_CLI_TOKEN 환경변수는 지우지 않는다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			f := cmd.Flags()
			cfg, err := config.Load(f)
			if err != nil {
				return err
			}
			path, err := config.ResolvePath(f)
			if err != nil {
				return err
			}
			cleared, err := config.ClearToken(path, cfg.ProfileName)
			if err != nil {
				return err
			}
			data := statusData{Profile: cfg.ProfileName, Source: path}
			if cleared {
				data.Message = fmt.Sprintf("프로필 %q의 토큰을 지웠습니다", cfg.ProfileName)
			} else {
				data.Message = fmt.Sprintf("프로필 %q에 저장된 토큰이 없습니다", cfg.ProfileName)
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, data, nil)
		},
	}
}

func tokenSource(cmd *cobra.Command) string {
	if os.Getenv("NOTION_CLI_TOKEN") != "" {
		return "NOTION_CLI_TOKEN"
	}
	if configsrc.Active(config.ConfigDataEnv) {
		return config.ConfigDataEnv
	}
	p, _ := config.ResolvePath(cmd.Flags())
	return p
}

// botInfo는 users/me 응답에서 봇 이름과 워크스페이스 이름을 뽑는다.
func botInfo(raw []byte) (bot, workspace string) {
	var u struct {
		Name string `json:"name"`
		Bot  struct {
			WorkspaceName string `json:"workspace_name"`
		} `json:"bot"`
	}
	_ = json.Unmarshal(raw, &u)
	return u.Name, u.Bot.WorkspaceName
}
