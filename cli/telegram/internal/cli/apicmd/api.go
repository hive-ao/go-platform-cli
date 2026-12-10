// Package apicmd는 봇 API로 가는 범용 호출 `api` 명령이다. 이름이 get으로 시작하는 읽기 메서드는
// 그대로 보내고, 그 밖의 메서드는 허용 목록에 "api <메서드>"가 있을 때만 보낸다.
// delete*·logOut·close는 허용 목록으로도 열리지 않는다.
package apicmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/rawapi"
)

var policy = rawapi.Policy{Bin: cliutil.BinName}

// IsRead는 봇 API 메서드가 읽기뿐인지 알려 준다 — get으로 시작하는 것이다(getMe·getChat·getUpdates …).
func IsRead(name string) bool { return strings.HasPrefix(name, "get") && len(name) > 3 }

// neverOpen은 허용 목록으로도 열 수 없는 메서드다.
func neverOpen(name string) bool {
	l := strings.ToLower(name)
	return strings.HasPrefix(l, "delete") || l == "logout" || l == "close"
}

// ValidName은 봇 API 메서드 이름 모양(영숫자)인지 본다.
func ValidName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// NewCommand는 `api` 명령을 만든다.
func NewCommand() *cobra.Command {
	var fields []string
	var input string
	cmd := &cobra.Command{
		Use:   "api <봇 API 메서드>",
		Short: "텔레그램 봇 API 메서드를 직접 부른다 (get* 그대로, 그 밖은 허용 목록)",
		Long: `텔레그램 봇 API 메서드를 이름으로 부르고 result JSON을 그대로 돌려준다(--agent면 data에).
예: telegram-cli api getChat -f chat_id=@mychannel
-f key=value는 메서드 매개변수다(반복 가능). 중첩 값은 JSON 문자열로 넣는다. --input <파일|->는 매개변수를
JSON 객체로 준다. get으로 시작하는 읽기 메서드는 그대로 보낸다. 그 밖의 메서드(sendMessage 등)는
~/.config/hive-cli/allow.yaml의 telegram-cli에 "api sendMessage"처럼 사람이 적어 둔 것만 보낸다.
delete*·logOut·close는 허용 목록으로도 열리지 않는다. 타입이 있는 명령(bot send 등)은 허용 목록 없이 쓴다.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if !ValidName(name) {
				return fmt.Errorf("봇 API 메서드 이름 형식이 아닙니다(예: getMe): %q", name)
			}
			if neverOpen(name) {
				return &rawapi.BlockedError{Msg: cliutil.BinName + " api " + name + "는 열 수 없습니다 — 삭제·로그아웃은 이 명령으로 하지 않습니다"}
			}
			if err := policy.CheckName(name, IsRead); err != nil {
				return err
			}
			params, err := parseParams(fields, input, cmd)
			if err != nil {
				return err
			}
			cfg, bot, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			raw, err := bot.Call(cmd.Context(), name, params)
			if err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, rawapi.Data(raw), nil)
		},
	}
	cmd.Flags().StringArrayVarP(&fields, "field", "f", nil, "메서드 매개변수 key=value (반복 가능)")
	cmd.Flags().StringVar(&input, "input", "", "매개변수를 JSON 객체로 읽을 파일 (-면 표준 입력)")
	return cmd
}

func parseParams(fields []string, input string, cmd *cobra.Command) (url.Values, error) {
	v := url.Values{}
	if input != "" {
		var b []byte
		var err error
		if input == "-" {
			b, err = readAll(cmd)
		} else {
			b, err = os.ReadFile(input)
		}
		if err != nil {
			return nil, fmt.Errorf("--input을 읽지 못했습니다: %w", err)
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(b, &obj); err != nil {
			return nil, fmt.Errorf("--input은 JSON 객체여야 합니다: %w", err)
		}
		for k, raw := range obj {
			var s string
			if json.Unmarshal(raw, &s) == nil {
				v.Set(k, s)
			} else {
				v.Set(k, strings.TrimSpace(string(raw)))
			}
		}
	}
	for _, f := range fields {
		k, val, ok := strings.Cut(f, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("-f는 key=value 형식이어야 합니다: %q", f)
		}
		v.Add(k, val)
	}
	return v, nil
}

func readAll(cmd *cobra.Command) ([]byte, error) { return io.ReadAll(cmd.InOrStdin()) }
