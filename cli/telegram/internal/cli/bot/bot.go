// Package bot은 봇 API(봇 토큰)로 하는 `telegram-cli bot ...` 명령들이다.
package bot

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/telegram"
)

// NewCommand는 `bot` 명령과 그 하위 명령을 만든다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bot",
		Short: "봇 API — 메시지 받기·보내기·편집, 파일, 채팅 정보, 웹훅",
		Long: `봇 토큰(@BotFather)으로 텔레그램 봇 API를 부른다. 토큰은 설정의 bot_token,
TELEGRAM_CLI_BOT_TOKEN 또는 --bot-token으로 준다.
<chat>은 숫자 id(그룹·채널은 -100…으로 시작하는 음수), @채널이름이다. 음수 id는 플래그로 읽히므로
"--" 뒤에 쓴다: telegram-cli bot send --silent -- -1001234567890 "안녕". 받은 메시지는 getUpdates(bot updates)로 읽는다 —
웹훅이 설정돼 있으면 getUpdates는 동작하지 않는다(bot webhook info로 확인).`,
	}
	cmd.AddCommand(
		newMeCmd(), newSendCmd(), newSendFileCmd(), newEditCmd(), newForwardCmd(), newActionCmd(),
		newPinCmd(), newUnpinCmd(), newDeleteCmd(), newUpdatesCmd(), newWebhookCmd(), newChatCmd(), newFileCmd(),
	)
	return cmd
}

func messageTable(m telegram.Message) cliutil.Table {
	from := ""
	if m.From != nil {
		from = fromName(m.From)
	}
	return cliutil.KV(
		"message_id", strconv.FormatInt(m.MessageID, 10),
		"chat", chatLabel(m.Chat),
		"from", from,
		"date", cliutil.Time(m.Date),
		"text", cliutil.Clip(firstNonEmpty(m.Text, m.Caption), 200),
	)
}

func fromName(u *telegram.User) string {
	if u.Username != "" {
		return "@" + u.Username
	}
	return strings.TrimSpace(u.FirstName + " " + u.LastName)
}

func chatLabel(c telegram.Chat) string {
	name := firstNonEmpty(c.Title, strings.TrimSpace(c.First+" "+c.Last))
	if c.Username != "" {
		name = firstNonEmpty(name, "@"+c.Username)
	}
	return fmt.Sprintf("%d %s", c.ID, name)
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

func parseMsgID(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("message id는 양의 정수여야 합니다: %q", s)
	}
	return n, nil
}

// textArg는 args의 텍스트 부분이다 — 여러 낱말은 공백으로 잇고, 하나뿐인 "-"는 표준 입력을 읽는다.
func textArg(cmd *cobra.Command, args []string) (string, error) {
	if len(args) == 1 && args[0] == "-" {
		b, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return "", err
		}
		return strings.TrimRight(string(b), "\n"), nil
	}
	return strings.Join(args, " "), nil
}

func newMeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "me",
		Short: "봇 자신의 정보 (getMe) — 토큰 확인에도 쓴다",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			u, err := b.GetMe(cmd.Context())
			if err != nil {
				return err
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, u, nil, cliutil.KV(
				"id", strconv.FormatInt(u.ID, 10), "username", u.Username, "name", fromName(&u), "is_bot", strconv.FormatBool(u.IsBot)))
		},
	}
}

func newSendCmd() *cobra.Command {
	var p telegram.SendMessageParams
	cmd := &cobra.Command{
		Use:   "send <chat> <text...|->",
		Short: "텍스트 메시지를 보낸다 (sendMessage)",
		Long: `채팅에 텍스트를 보낸다. 텍스트가 "-"면 표준 입력을 읽는다.
보내기 사이에는 최소 1초 간격을 두고, 서버가 429를 주면 30초까지는 기다렸다 다시 보낸다.`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			text, err := textArg(cmd, args[1:])
			if err != nil {
				return err
			}
			p.ChatID, p.Text = args[0], text
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			m, err := b.SendMessage(cmd.Context(), p)
			if err != nil {
				return err
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, m, nil, messageTable(m))
		},
	}
	f := cmd.Flags()
	f.StringVar(&p.ParseMode, "parse-mode", "", "HTML 또는 MarkdownV2")
	f.Int64Var(&p.ReplyToMessageID, "reply-to", 0, "답장할 message id")
	f.Int64Var(&p.ThreadID, "thread", 0, "포럼 토픽 message_thread_id")
	f.BoolVar(&p.Silent, "silent", false, "알림 없이 보낸다")
	f.BoolVar(&p.DisableLinkPreview, "no-preview", false, "링크 미리보기를 끈다")
	f.BoolVar(&p.ProtectContent, "protect", false, "전달·저장을 막는다")
	f.StringVar(&p.ReplyMarkupJSON, "reply-markup", "", "reply_markup JSON (인라인 키보드 등)")
	return cmd
}

func newSendFileCmd() *cobra.Command {
	var p telegram.SendFileParams
	cmd := &cobra.Command{
		Use:   "send-file <chat> <파일경로|file_id|URL>",
		Short: "파일을 보낸다 (sendDocument·sendPhoto·sendVideo·sendAudio·sendVoice·sendAnimation)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			p.ChatID, p.Source = args[0], args[1]
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			m, err := b.SendFile(cmd.Context(), p)
			if err != nil {
				return err
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, m, nil, messageTable(m))
		},
	}
	f := cmd.Flags()
	f.StringVar(&p.Kind, "kind", "document", "document·photo·video·audio·voice·animation")
	f.StringVar(&p.Caption, "caption", "", "설명")
	f.StringVar(&p.ParseMode, "parse-mode", "", "HTML 또는 MarkdownV2")
	f.BoolVar(&p.Silent, "silent", false, "알림 없이 보낸다")
	f.Int64Var(&p.ReplyTo, "reply-to", 0, "답장할 message id")
	return cmd
}

func newEditCmd() *cobra.Command {
	var parseMode string
	cmd := &cobra.Command{
		Use:   "edit <chat> <message_id> <text...|->",
		Short: "봇이 보낸 메시지의 텍스트를 고친다 (editMessageText)",
		Args:  cobra.MinimumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseMsgID(args[1])
			if err != nil {
				return err
			}
			text, err := textArg(cmd, args[2:])
			if err != nil {
				return err
			}
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			m, err := b.EditMessageText(cmd.Context(), args[0], id, text, parseMode)
			if err != nil {
				return err
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, m, nil, messageTable(m))
		},
	}
	cmd.Flags().StringVar(&parseMode, "parse-mode", "", "HTML 또는 MarkdownV2")
	return cmd
}

func newForwardCmd() *cobra.Command {
	var silent bool
	cmd := &cobra.Command{
		Use:   "forward <to_chat> <from_chat> <message_id>",
		Short: "메시지를 다른 채팅으로 전달한다 (forwardMessage)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseMsgID(args[2])
			if err != nil {
				return err
			}
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			m, err := b.ForwardMessage(cmd.Context(), args[0], args[1], id, silent)
			if err != nil {
				return err
			}
			return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, m, nil, messageTable(m))
		},
	}
	cmd.Flags().BoolVar(&silent, "silent", false, "알림 없이 전달한다")
	return cmd
}

func newActionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "action <chat> <typing|upload_photo|record_video|upload_video|record_voice|upload_voice|upload_document|find_location|choose_sticker>",
		Short: `"입력 중…" 같은 표시를 보낸다 (sendChatAction)`,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			if err := b.SendChatAction(cmd.Context(), args[0], args[1]); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, map[string]any{"chat": args[0], "action": args[1], "sent": true}, nil)
		},
	}
}

func newPinCmd() *cobra.Command {
	var silent bool
	cmd := &cobra.Command{
		Use:   "pin <chat> <message_id>",
		Short: "메시지를 고정한다 (pinChatMessage)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseMsgID(args[1])
			if err != nil {
				return err
			}
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			if err := b.PinChatMessage(cmd.Context(), args[0], id, silent); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, map[string]any{"chat": args[0], "message_id": id, "pinned": true}, nil)
		},
	}
	cmd.Flags().BoolVar(&silent, "silent", false, "알림 없이 고정한다")
	return cmd
}

func newUnpinCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unpin <chat> [message_id]",
		Short: "고정을 푼다 (unpinChatMessage). message_id를 생략하면 가장 최근 고정이다",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			var id int64
			if len(args) == 2 {
				var err error
				if id, err = parseMsgID(args[1]); err != nil {
					return err
				}
			}
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			if err := b.UnpinChatMessage(cmd.Context(), args[0], id); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, map[string]any{"chat": args[0], "message_id": id, "pinned": false}, nil)
		},
	}
}

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <chat> <message_id>",
		Short: "메시지를 지운다 (deleteMessage) — 되돌릴 수 없어 허용 목록(bot delete)이 있어야 한다",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "지운 메시지는 되돌릴 수 없습니다"); err != nil {
				return err
			}
			id, err := parseMsgID(args[1])
			if err != nil {
				return err
			}
			cfg, b, err := cliutil.ConnectBot(cmd.Flags(), 0)
			if err != nil {
				return err
			}
			// 클라이언트에는 삭제 메서드를 두지 않는다 — 허용 목록으로 연 이 명령이 Call로 직접 부른다.
			if _, err := b.Call(cmd.Context(), "deleteMessage", map[string][]string{"chat_id": {args[0]}, "message_id": {strconv.FormatInt(id, 10)}}); err != nil {
				return err
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), cfg, map[string]any{"chat": args[0], "message_id": id, "deleted": true}, nil)
		},
	}
}
