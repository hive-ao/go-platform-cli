// Package user는 사용자 계정 API(MTProto)로 하는 `telegram-cli user ...` 명령들이다.
// 세션은 `telegram-cli auth login`이 만든다.
package user

import (
	"context"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/telegram/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/telegram"
)

// NewCommand는 `user` 명령과 그 하위 명령을 만든다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "계정 API(MTProto) — 대화 목록·메시지 읽기·보내기·검색, 연락처",
		Long: `사용자 계정으로 텔레그램에 접속한다(api id·api hash·로그인 세션 필요 — 'auth login').
<peer>는 me, @이름, +전화번호(연락처에 있는 번호), 숫자 id(대화 목록에 있는 상대, 그룹은 -id,
채널·슈퍼그룹은 -100…)다. 음수 id는 플래그로 읽히므로 "--" 뒤에 쓴다(telegram-cli user history -- -100…).

주의: 계정 API를 자동화에 쓰면 텔레그램이 계정을 제한하거나 정지할 수 있다. 보내기 사이에는 최소 1초
간격을 두고 FLOOD_WAIT는 30초까지만 기다린다. 대량 전송·무작위 호출은 하지 않는다.`,
	}
	cmd.AddCommand(newMeCmd(), newDialogsCmd(), newHistoryCmd(), newSendCmd(), newSearchCmd(), newContactsCmd(), newResolveCmd())
	return cmd
}

// run은 계정 세션에 연결해 f를 부르고 결과를 쓰게 하는 공통 틀이다.
func run(cmd *cobra.Command, f func(ctx context.Context, cfg *config.Config, a *telegram.Account) error) error {
	return cliutil.RunAccount(cmd.Context(), cmd.Flags(), f)
}

func newMeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "me",
		Short: "로그인한 계정 정보",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, func(ctx context.Context, cfg *config.Config, a *telegram.Account) error {
				me, err := a.Me(ctx)
				if err != nil {
					return err
				}
				return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, me, nil, selfTable(me))
			})
		},
	}
}

func selfTable(me telegram.Self) cliutil.Table {
	return cliutil.KV("id", strconv.FormatInt(me.ID, 10), "name", me.Name, "username", me.Username, "phone", me.Phone)
}

type dialogsTable []telegram.Dialog

func (t dialogsTable) Header() []string {
	return []string{"ID", "KIND", "TITLE", "USERNAME", "UNREAD", "PIN", "LAST", "TEXT"}
}
func (t dialogsTable) Rows() [][]string {
	rows := make([][]string, 0, len(t))
	for _, d := range t {
		pin := ""
		if d.Pinned {
			pin = "*"
		}
		rows = append(rows, []string{strconv.FormatInt(d.ID, 10), d.Kind, cliutil.Clip(d.Title, 30), d.Username,
			strconv.Itoa(d.Unread), pin, cliutil.Time(d.LastDate), cliutil.Clip(d.LastText, 40)})
	}
	return rows
}

func newDialogsCmd() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "dialogs",
		Short: "대화 목록 (최근 순)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, func(ctx context.Context, cfg *config.Config, a *telegram.Account) error {
				ds, err := a.Dialogs(ctx, limit)
				if err != nil {
					return err
				}
				if ds == nil {
					ds = []telegram.Dialog{}
				}
				return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, ds, &cliutil.Meta{Total: len(ds)}, dialogsTable(ds))
			})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "최대 개수 (1~100)")
	return cmd
}

type messagesTable []telegram.AccountMessage

func (t messagesTable) Header() []string {
	return []string{"ID", "PEER", "DATE", "FROM", "OUT", "TEXT"}
}
func (t messagesTable) Rows() [][]string {
	rows := make([][]string, 0, len(t))
	for _, m := range t {
		out, peer := "", ""
		if m.Out {
			out = "→"
		}
		if m.Peer != 0 {
			peer = strconv.FormatInt(m.Peer, 10)
		}
		rows = append(rows, []string{strconv.Itoa(m.ID), peer, cliutil.Time(m.Date), cliutil.Clip(m.FromName, 20), out, cliutil.Clip(m.Text, 70)})
	}
	return rows
}

func writeMessages(cmd *cobra.Command, cfg *config.Config, ms []telegram.AccountMessage) error {
	if ms == nil {
		ms = []telegram.AccountMessage{}
	}
	return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, ms, &cliutil.Meta{Total: len(ms)}, messagesTable(ms))
}

func newHistoryCmd() *cobra.Command {
	var limit, before int
	cmd := &cobra.Command{
		Use:   "history <peer>",
		Short: "대화의 메시지를 최신부터 읽는다",
		Long:  "대화의 최근 메시지를 최신부터 --limit개 읽는다. 더 오래된 것은 마지막 id를 --before로 준다.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, func(ctx context.Context, cfg *config.Config, a *telegram.Account) error {
				p, err := a.ResolvePeer(ctx, args[0])
				if err != nil {
					return err
				}
				ms, err := a.History(ctx, p, limit, before)
				if err != nil {
					return err
				}
				return writeMessages(cmd, cfg, ms)
			})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "최대 개수 (1~100)")
	cmd.Flags().IntVar(&before, "before", 0, "이 message id보다 오래된 것부터")
	return cmd
}

func newSendCmd() *cobra.Command {
	var o telegram.SendOptions
	cmd := &cobra.Command{
		Use:   "send <peer> <text...|->",
		Short: "텍스트 메시지를 보낸다",
		Long:  "대화 상대에게 텍스트를 보낸다. 텍스트가 \"-\"면 표준 입력을 읽는다. 보내기 사이에는 최소 1초 간격을 둔다.",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			text := strings.Join(args[1:], " ")
			if len(args) == 2 && args[1] == "-" {
				b, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return err
				}
				text = strings.TrimRight(string(b), "\n")
			}
			return run(cmd, func(ctx context.Context, cfg *config.Config, a *telegram.Account) error {
				p, err := a.ResolvePeer(ctx, args[0])
				if err != nil {
					return err
				}
				r, err := a.Send(ctx, p, text, o)
				if err != nil {
					return err
				}
				return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, r, nil, cliutil.KV("peer", strconv.FormatInt(r.Peer, 10), "message_id", strconv.Itoa(r.ID)))
			})
		},
	}
	f := cmd.Flags()
	f.IntVar(&o.ReplyTo, "reply-to", 0, "답장할 message id")
	f.BoolVar(&o.Silent, "silent", false, "알림 없이 보낸다")
	f.BoolVar(&o.NoLinkPreview, "no-preview", false, "링크 미리보기를 끈다")
	return cmd
}

func newSearchCmd() *cobra.Command {
	var in string
	var limit int
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "메시지를 검색한다 (기본은 모든 대화, --in으로 한 대화 안에서)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := strings.Join(args, " ")
			return run(cmd, func(ctx context.Context, cfg *config.Config, a *telegram.Account) error {
				var peer *telegram.Peer
				if in != "" {
					p, err := a.ResolvePeer(ctx, in)
					if err != nil {
						return err
					}
					peer = &p
				}
				ms, err := a.Search(ctx, q, peer, limit)
				if err != nil {
					return err
				}
				return writeMessages(cmd, cfg, ms)
			})
		},
	}
	cmd.Flags().StringVar(&in, "in", "", "이 대화 안에서만 찾는다 (peer)")
	cmd.Flags().IntVar(&limit, "limit", 20, "최대 개수 (1~100)")
	return cmd
}

type contactsTable []telegram.Contact

func (t contactsTable) Header() []string { return []string{"ID", "NAME", "USERNAME", "PHONE"} }
func (t contactsTable) Rows() [][]string {
	rows := make([][]string, 0, len(t))
	for _, c := range t {
		rows = append(rows, []string{strconv.FormatInt(c.ID, 10), c.Name, c.Username, c.Phone})
	}
	return rows
}

func newContactsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "contacts",
		Short: "연락처 목록",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, func(ctx context.Context, cfg *config.Config, a *telegram.Account) error {
				cs, err := a.Contacts(ctx)
				if err != nil {
					return err
				}
				if cs == nil {
					cs = []telegram.Contact{}
				}
				return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, cs, &cliutil.Meta{Total: len(cs)}, contactsTable(cs))
			})
		},
	}
}

func newResolveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "resolve <peer>",
		Short: "@이름·전화번호·id를 대화 상대 정보(id·종류·이름)로 바꾼다",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, func(ctx context.Context, cfg *config.Config, a *telegram.Account) error {
				p, err := a.ResolvePeer(ctx, args[0])
				if err != nil {
					return err
				}
				return cliutil.WriteResultH(cmd.OutOrStdout(), cfg, p, nil, cliutil.KV(
					"id", strconv.FormatInt(p.ID, 10), "kind", p.Kind, "title", p.Title, "username", p.Username))
			})
		},
	}
}
