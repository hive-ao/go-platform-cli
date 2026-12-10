// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/apple/internal/cli/cliutil"
)

func newMailCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mail",
		Short: "Mail 앱: 메일함·메시지 읽기, 보내기",
		Long:  "Mail 앱을 osascript로 부른다. 처음 쓸 때 macOS가 Mail 제어 허용 창을 띄운다. Mail이 꺼져 있으면 실행된다.",
	}
	cmd.AddCommand(newMailMailboxesCmd(), newMailListCmd(), newMailGetCmd(), newMailSendCmd())
	return cmd
}

func newMailMailboxesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mailboxes",
		Short: "계정별 메일함과 안 읽은 수",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rows, err := scriptRows(cmd, "mail mailboxes", "Mail", mailMailboxesJS)
			if err != nil {
				return err
			}
			return emitRows(cmd, rows, []column{{"ACCOUNT", "account"}, {"MAILBOX", "mailbox"}, {"UNREAD", "unread"}})
		},
	}
}

func newMailListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "메일함의 메시지 목록 (최신 순)",
		Long:  "--account를 주지 않으면 통합 받은편지함을 읽는다. --account를 주면 그 계정의 --mailbox(기본 INBOX)를 읽는다.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			account, _ := cmd.Flags().GetString("account")
			mailbox, _ := cmd.Flags().GetString("mailbox")
			limit, _ := cmd.Flags().GetInt("limit")
			unread, _ := cmd.Flags().GetBool("unread")
			if err := checkLimit(limit); err != nil {
				return err
			}
			u := "0"
			if unread {
				u = "1"
			}
			rows, err := scriptRows(cmd, "mail list", "Mail", mailListJS, account, mailbox, strconv.Itoa(limit), u)
			if err != nil {
				return err
			}
			return emitRows(cmd, rows, []column{{"ID", "id"}, {"DATE", "date"}, {"FROM", "sender"}, {"SUBJECT", "subject"}})
		},
	}
	cmd.Flags().String("account", "", "계정 이름 (없으면 통합 받은편지함)")
	cmd.Flags().String("mailbox", "INBOX", "메일함 이름 (--account와 함께)")
	cmd.Flags().Int("limit", 20, "가져올 개수 (1~500)")
	cmd.Flags().Bool("unread", false, "안 읽은 메일만")
	return cmd
}

func newMailGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "메시지 한 통 (본문 포함)",
		Long:  "list가 돌려준 id의 메시지를 읽는다. list와 같은 --account·--mailbox를 줘야 한다.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			account, _ := cmd.Flags().GetString("account")
			mailbox, _ := cmd.Flags().GetString("mailbox")
			if _, err := strconv.Atoi(args[0]); err != nil {
				return cliutil.Usagef("메시지 id는 숫자여야 합니다: %q", args[0])
			}
			doc, err := scriptDoc(cmd, "mail get", "Mail", mailGetJS, account, mailbox, args[0])
			if err != nil {
				return err
			}
			text := fmt.Sprintf("From: %v\nTo: %v\nDate: %v\nSubject: %v\n\n%v", doc["sender"], joinAny(doc["to"]), doc["date"], doc["subject"], doc["content"])
			return emitText(cmd, text, doc)
		},
	}
	cmd.Flags().String("account", "", "계정 이름 (없으면 통합 받은편지함)")
	cmd.Flags().String("mailbox", "INBOX", "메일함 이름 (--account와 함께)")
	return cmd
}

func newMailSendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "send",
		Short: "메일을 보낸다 (기본으로 막힘 — 허용 목록 \"mail send\")",
		Long: `Mail 앱으로 메일을 보낸다. 보낸 메일은 취소할 수 없어 기본으로 막혀 있다.
사람이 ~/.config/hive-cli/allow.yaml의 apple-cli 목록에 "mail send"를 넣어야 열린다.
열려도 확인 프롬프트가 있다(--yes·--agent면 생략). 발신 계정은 Mail의 기본 계정이다.
본문은 --body, 또는 --body-file(- 는 stdin).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			to, _ := cmd.Flags().GetStringArray("to")
			cc, _ := cmd.Flags().GetStringArray("cc")
			subject, _ := cmd.Flags().GetString("subject")
			bodyText, _ := cmd.Flags().GetString("body")
			bodyFile, _ := cmd.Flags().GetString("body-file")
			if len(to) == 0 {
				return cliutil.Usagef("--to가 필요합니다")
			}
			for _, a := range append(append([]string{}, to...), cc...) {
				if err := checkAddress(a); err != nil {
					return err
				}
			}
			if strings.TrimSpace(subject) == "" {
				return cliutil.Usagef("--subject가 필요합니다")
			}
			ok, err := guarded(cmd, "보낸 메일은 취소할 수 없다", "받는 사람 "+strings.Join(to, ", ")+"에게 메일을 보내시겠습니까?")
			if err != nil || !ok {
				return err
			}
			body, err := readBody(cmd, bodyText, bodyFile)
			if err != nil {
				return err
			}
			toJSON, _ := json.Marshal(to)
			ccJSON, _ := json.Marshal(append([]string{}, cc...))
			doc, err := scriptDoc(cmd, "mail send", "Mail", mailSendJS, string(toJSON), string(ccJSON), subject, body)
			if err != nil {
				return err
			}
			return emitText(cmd, "보냈습니다: "+subject, doc)
		},
	}
	cmd.Flags().StringArray("to", nil, "받는 사람 주소 (반복 가능)")
	cmd.Flags().StringArray("cc", nil, "참조 주소 (반복 가능)")
	cmd.Flags().String("subject", "", "제목")
	cmd.Flags().String("body", "", "본문")
	cmd.Flags().String("body-file", "", "본문 파일 (- 는 stdin)")
	addYes(cmd)
	return cmd
}

// checkAddress accepts one plain address: no spaces, commas, angle brackets
// or control characters, exactly one "@".
func checkAddress(a string) error {
	if strings.Count(a, "@") != 1 || strings.ContainsAny(a, " \t\r\n,;<>\"") || strings.HasPrefix(a, "@") || strings.HasSuffix(a, "@") {
		return cliutil.Usagef("메일 주소가 올바르지 않습니다: %q", a)
	}
	return nil
}

func joinAny(v any) string {
	list, ok := v.([]any)
	if !ok {
		return fmt.Sprint(v)
	}
	parts := make([]string, len(list))
	for i, x := range list {
		parts[i] = fmt.Sprint(x)
	}
	return strings.Join(parts, ", ")
}
