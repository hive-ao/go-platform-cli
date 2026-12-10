// Package config는 `telegram-cli config ...` — 설정 저장과 프로필 조회다.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/configsrc"
)

// NewCommand는 `config` 명령을 만든다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "telegram-cli 설정을 관리한다"}
	profile := &cobra.Command{Use: "profile", Short: "연결 프로필을 조회한다"}
	profile.AddCommand(newProfileListCmd())
	cmd.AddCommand(newInitCmd(), profile)
	return cmd
}

// profileRow는 `config profile list` 한 줄이다. 값은 담지 않고 설정 여부만 보인다.
type profileRow struct {
	Name    string `json:"name" yaml:"name"`
	Default bool   `json:"default" yaml:"default"`
	Bot     bool   `json:"bot_token" yaml:"bot_token"`
	API     bool   `json:"api" yaml:"api"`
	Session bool   `json:"session" yaml:"session"`
}

type profileTable []profileRow

func (t profileTable) Header() []string { return []string{"NAME", "DEFAULT", "BOT", "API", "SESSION"} }
func (t profileTable) Rows() [][]string {
	mark := func(b bool) string {
		if b {
			return "*"
		}
		return ""
	}
	rows := make([][]string, 0, len(t))
	for _, r := range t {
		rows = append(rows, []string{r.Name, mark(r.Default), mark(r.Bot), mark(r.API), mark(r.Session)})
	}
	return rows
}

func newProfileListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "프로필 이름과 무엇이 설정돼 있는지(값은 출력하지 않는다)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			names, by, active, err := config.Profiles(cmd.Flags())
			if err != nil {
				return err
			}
			rows := make(profileTable, 0, len(names))
			for _, n := range names {
				p := by[n]
				rows = append(rows, profileRow{Name: n, Default: n == active, Bot: p.BotToken != "", API: p.APIID != 0 && p.APIHash != "", Session: p.Session != ""})
			}
			// 출력 설정만 — 모르는 --profile이어도 목록은 실패하지 않는다.
			out := &config.Config{}
			out.Output.Format = "human"
			if j, _ := cmd.Flags().GetBool("json"); j {
				out.Output.Format = "json"
			}
			if y, _ := cmd.Flags().GetBool("yaml"); y {
				out.Output.Format = "yaml"
			}
			if a, _ := cmd.Flags().GetBool("agent"); a || cliutil.ResolveAgentMode(os.Args[1:]) {
				out.Agent.Enabled = true
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), out, rows, nil)
		},
	}
}

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "봇 토큰·api id·api hash·세션을 선택한 프로필에 저장한다",
		Long: `준 값만 선택한 프로필(--profile, 기본 default)에 저장한다. 다른 값과 프로필은 그대로 둔다.
값을 하나도 주지 않으면 터미널에서 봇 토큰·api id·api hash를 차례로 묻는다(빈 입력은 건너뜀, 화면에 보이지 않음).
--session ""처럼 빈 값을 주면 그 항목을 비운다. 파일은 0600이다.
TELEGRAM_CLI_CONFIG_DATA가 있으면 설정이 환경변수로 주어진 것이라 파일에 저장하지 않고 거절한다.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := configsrc.CheckWritable(config.ConfigDataEnv); err != nil {
				return err
			}
			path, err := config.ResolvePath(cmd.Flags())
			if err != nil {
				return err
			}
			profile, err := config.ActiveName(cmd.Flags())
			if err != nil {
				return err
			}
			values := map[string]any{}
			f := cmd.Flags()
			if f.Changed("bot-token") {
				values["bot_token"], _ = f.GetString("bot-token")
			}
			if f.Changed("api-id") {
				id, _ := f.GetInt("api-id")
				if id < 0 {
					return errors.New("--api-id는 0 이상의 정수여야 합니다")
				}
				values["api_id"] = id
			}
			if f.Changed("api-hash") {
				values["api_hash"], _ = f.GetString("api-hash")
			}
			if f.Changed("session") {
				values["session"], _ = f.GetString("session")
			}
			if len(values) == 0 {
				in := cmd.InOrStdin()
				if fh, ok := in.(*os.File); !ok || !term.IsTerminal(int(fh.Fd())) {
					return errors.New("저장할 값이 없습니다 — --bot-token·--api-id·--api-hash·--session을 주거나 대화형 터미널에서 실행하세요")
				}
				if err := prompt(in, cmd.ErrOrStderr(), values); err != nil {
					return err
				}
				if len(values) == 0 {
					return errors.New("입력한 값이 없습니다")
				}
			}
			if err := config.Save(path, profile, values); err != nil {
				return err
			}
			keys := make([]string, 0, len(values))
			for k := range values {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			fmt.Fprintf(cmd.OutOrStdout(), "설정 저장됨: %s (프로필 %s, 항목: %s)\n", path, profile, strings.Join(keys, ", "))
			return nil
		},
	}
	f := cmd.Flags()
	f.String("bot-token", "", "봇 토큰 (@BotFather)")
	f.Int("api-id", 0, "계정 API id (my.telegram.org)")
	f.String("api-hash", "", "계정 API hash (my.telegram.org)")
	f.String("session", "", "로그인 세션 문자열 ('auth login'이 만든다)")
	return cmd
}

func prompt(in io.Reader, out io.Writer, values map[string]any) error {
	fh := in.(*os.File)
	ask := func(label string, secret bool) (string, error) {
		fmt.Fprint(out, label)
		if secret {
			b, err := term.ReadPassword(int(fh.Fd()))
			fmt.Fprintln(out)
			return strings.TrimSpace(string(b)), err
		}
		line, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && (err != io.EOF || line == "") {
			return "", err
		}
		return strings.TrimSpace(line), nil
	}
	if v, err := ask("봇 토큰 (건너뛰려면 Enter): ", true); err != nil {
		return err
	} else if v != "" {
		values["bot_token"] = v
	}
	if v, err := ask("api id (건너뛰려면 Enter): ", false); err != nil {
		return err
	} else if v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return errors.New("api id는 양의 정수여야 합니다")
		}
		values["api_id"] = n
	}
	if v, err := ask("api hash (건너뛰려면 Enter): ", true); err != nil {
		return err
	} else if v != "" {
		values["api_hash"] = v
	}
	return nil
}
