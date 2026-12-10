// Package auth는 계정 API 로그인 세션을 다루는 `telegram-cli auth ...` 명령들이다.
package auth

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
	"github.com/hive-ao/go-platform-cli/pkg/telegram"
)

// NewCommand는 `auth` 명령과 그 하위 명령을 만든다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "계정 API 로그인 — login·status·logout",
	}
	cmd.AddCommand(newLoginCmd(), newStatusCmd(), newLogoutCmd())
	return cmd
}

// prompter는 터미널에서 전화번호·코드·2단계 비밀번호를 받는다(비밀번호는 화면에 보이지 않는다).
type prompter struct {
	in    io.Reader
	out   io.Writer
	phone string
	rd    *bufio.Reader
}

func (p *prompter) line(label string) (string, error) {
	fmt.Fprint(p.out, label)
	if p.rd == nil {
		p.rd = bufio.NewReader(p.in)
	}
	s, err := p.rd.ReadString('\n')
	if err != nil && (err != io.EOF || s == "") {
		return "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
	}
	return strings.TrimSpace(s), nil
}

func (p *prompter) Phone(context.Context) (string, error) {
	if p.phone != "" {
		return p.phone, nil
	}
	return p.line("전화번호 (국가번호 포함, 예: +821012345678): ")
}

func (p *prompter) Code(context.Context) (string, error) {
	return p.line("텔레그램 앱·SMS로 받은 로그인 코드: ")
}

func (p *prompter) Password(context.Context) (string, error) {
	fmt.Fprint(p.out, "2단계 인증 비밀번호: ")
	if f, ok := p.in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(p.out)
		if err != nil {
			return "", fmt.Errorf("입력을 읽을 수 없습니다: %w", err)
		}
		return string(b), nil
	}
	return p.line("")
}

func interactive(in io.Reader) bool {
	f, ok := in.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func newLoginCmd() *cobra.Command {
	var phone string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "계정 API에 로그인하고 세션을 설정에 저장한다 (터미널에서 사람이 한 번)",
		Long: `전화번호 → 텔레그램이 보낸 코드 → (있으면) 2단계 인증 비밀번호 순으로 로그인하고, 만들어진
세션 문자열을 선택한 프로필의 session에 저장한다. 사람이 터미널에서 한 번만 하면 되고, 그 뒤로는
세션으로 접속한다 — 세션 문자열은 계정 비밀번호와 같으니 남에게 보이지 않는다.
api id·api hash는 my.telegram.org에서 받아 먼저 넣는다('config init --api-id --api-hash').
에이전트 모드(--agent)와 터미널이 아닌 입력에서는 실행하지 않는다.
설정이 TELEGRAM_CLI_CONFIG_DATA로 주어졌으면 파일에 저장할 수 없어 거절한다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			if cfg.Agent.Enabled || !interactive(cmd.InOrStdin()) {
				return errors.New("auth login은 대화형이라 사람이 터미널에서 실행해야 합니다 (에이전트 모드·파이프 입력 불가)")
			}
			ac, err := cliutil.AccountConfig(cfg)
			if err != nil {
				return err
			}
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}
			profile := cfg.Active
			p := &prompter{in: cmd.InOrStdin(), out: cmd.ErrOrStderr(), phone: phone}
			sess, me, err := telegram.Login(cmd.Context(), ac, p)
			if err != nil {
				return err
			}
			if err := config.Save(path, profile, map[string]any{"session": sess}); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, map[string]any{"logged_in": true, "profile": profile, "user": me, "config": path}, nil)
		},
	}
	cmd.Flags().StringVar(&phone, "phone", "", "전화번호 (생략하면 묻는다)")
	return cmd
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "설정의 세션이 로그인 상태인지 확인한다 (프로필별 설정 여부 포함)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			res := map[string]any{
				"profile":   cfg.Active,
				"bot_token": cfg.Default.BotToken != "",
				"api_id":    cfg.Default.APIID != 0,
				"api_hash":  cfg.Default.APIHash != "",
				"session":   cfg.Default.Session != "",
			}
			human := cliutil.KV("profile", cfg.Active, "bot_token", yn(cfg.Default.BotToken != ""),
				"api_id", yn(cfg.Default.APIID != 0), "api_hash", yn(cfg.Default.APIHash != ""), "session", yn(cfg.Default.Session != ""))
			if ac, err := cliutil.AccountConfig(cfg); err == nil && ac.Session != "" {
				ok, me, serr := telegram.Status(cmd.Context(), ac)
				if serr != nil {
					return serr
				}
				res["logged_in"] = ok
				human.Data = append(human.Data, []string{"logged_in", yn(ok)})
				if ok {
					res["user"] = me
					human.Data = append(human.Data, []string{"user", me.Name + " (" + strconv.FormatInt(me.ID, 10) + ")"})
				}
			} else {
				res["logged_in"] = false
				human.Data = append(human.Data, []string{"logged_in", "no"})
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, res, nil, human)
		},
	}
}

func yn(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "서버의 로그인 세션을 폐기한다 — 되돌릴 수 없어 허용 목록(auth logout)이 있어야 한다",
		Long: `텔레그램 서버에서 이 세션을 끝낸다(auth.logOut). 같은 세션 문자열은 다시 쓸 수 없고 다시 로그인해야 한다.
설정의 session 값은 지우지 않는다 — 'config init --session ""'로 비운다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "서버의 로그인 세션을 폐기하면 되돌릴 수 없습니다"); err != nil {
				return err
			}
			cfg, err := config.Load(cmd.Flags())
			if err != nil {
				return err
			}
			ac, err := cliutil.AccountConfig(cfg)
			if err != nil {
				return err
			}
			if err := telegram.LogOut(cmd.Context(), ac); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, map[string]any{"logged_out": true, "profile": cfg.Active}, nil)
		},
	}
}
