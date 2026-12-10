// @author Seok Kyun. Choi.
// @since 2026-12-10
package chat

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

const sendReason = "보낸 챗 메시지는 받은 사람에게 바로 보이고 취소할 수 없다"

// NewCommand는 `chat` 명령이다. 챗 API는 워크스페이스 계정에서만 되는 것으로 알려져 있다.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "chat",
		Short: "구글 챗 — 스페이스·멤버·메시지 (워크스페이스 계정 전용으로 알려져 있다)",
	}
	cmd.AddCommand(newSpaceCmd(), newMemberCmd(), newMessageCmd())
	return cmd
}

func pageFlags(cmd *cobra.Command, o *google.ChatListOpts) {
	cmd.Flags().IntVar(&o.PageSize, "max", 25, "가져올 최대 개수")
	cmd.Flags().StringVar(&o.PageToken, "page-token", "", "다음 쪽 토큰")
}

// ---- 스페이스 ----

func newSpaceCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "space", Short: "스페이스(방·DM)를 다룬다"}
	cmd.AddCommand(newSpaceList(), newSpaceView(), newSpaceCreate())
	return cmd
}

func newSpaceList() *cobra.Command {
	var o google.ChatListOpts
	cmd := &cobra.Command{
		Use: "list", Short: "내가 속한 스페이스", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListSpaces(ctx, o)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Spaces))
				for i, s := range l.Spaces {
					rows[i] = []string{s.Name, s.SpaceType, s.DisplayName}
				}
				return cliutil.ListPage("spaces", l.Spaces, l.NextPageToken, []string{"NAME", "TYPE", "DISPLAY_NAME"}, rows), &cliutil.Meta{Total: len(l.Spaces), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	pageFlags(cmd, &o)
	cmd.Flags().StringVar(&o.Filter, "filter", "", `거르기 (예: spaceType = "SPACE")`)
	return cmd
}

func spaceView(s *google.Space) any {
	return cliutil.View(s, "NAME", s.Name, "TYPE", s.SpaceType, "DISPLAY_NAME", s.DisplayName, "URI", s.SpaceURI, "CREATED", s.CreateTime)
}

func newSpaceView() *cobra.Command {
	return &cobra.Command{
		Use: "view <space>", Short: "스페이스 하나 (spaces/ID 또는 ID)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				s, err := c.GetSpace(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return spaceView(s), nil, nil
			})
		},
	}
}

func newSpaceCreate() *cobra.Command {
	return &cobra.Command{
		Use: "create <이름>", Short: "이름 있는 스페이스를 만든다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				s, err := c.CreateSpace(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return spaceView(s), nil, nil
			})
		},
	}
}

// ---- 멤버 ----

func newMemberCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "member", Short: "스페이스 멤버를 본다"}
	var o google.ChatListOpts
	list := &cobra.Command{
		Use: "list <space>", Short: "스페이스의 멤버", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				ms, next, err := c.ListMembers(ctx, args[0], o)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(ms))
				for i, m := range ms {
					name, typ := "", ""
					if m.Member != nil {
						name, typ = m.Member.DisplayName, m.Member.Type
					}
					rows[i] = []string{m.Name, name, typ, m.Role, m.State}
				}
				return cliutil.ListPage("members", ms, next, []string{"NAME", "DISPLAY_NAME", "TYPE", "ROLE", "STATE"}, rows), &cliutil.Meta{Total: len(ms), Truncated: next != ""}, nil
			})
		},
	}
	pageFlags(list, &o)
	cmd.AddCommand(list)
	return cmd
}

// ---- 메시지 ----

func newMessageCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "message", Aliases: []string{"msg"}, Short: "메시지를 다룬다"}
	cmd.AddCommand(newMsgList(), newMsgView(), newMsgSend(), newMsgUpdate(),
		cliutil.NewDelete(cliutil.DeleteSpec{
			Use: "delete <spaces/ID/messages/ID>", Short: "내가 보낸 메시지를 지운다", Reason: "메시지가 스페이스에서 사라진다", Prompt: "%s 메시지를 지우시겠습니까?",
			API: google.Chat, Args: cobra.ExactArgs(1),
			Path: func(a []string) (string, error) { return google.MessageName(a[0]) },
		}))
	return cmd
}

func msgRow(m google.ChatMessage) []string {
	who := ""
	if m.Sender != nil {
		who = m.Sender.DisplayName
		if who == "" {
			who = m.Sender.Name
		}
	}
	return []string{m.Name, m.CreateTime, cliutil.Cell(who, 24), cliutil.Cell(m.Text, 80)}
}

func newMsgList() *cobra.Command {
	var o google.ChatListOpts
	var since string
	var desc bool
	cmd := &cobra.Command{
		Use: "list <space>", Short: "스페이스의 메시지 (기본 오래된 순)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if since != "" {
				t, err := cliutil.ParseTime("since", since)
				if err != nil {
					return err
				}
				o.Filter = fmt.Sprintf(`createTime > "%s"`, t.UTC().Format(time.RFC3339))
			}
			if desc {
				o.OrderBy = "createTime desc"
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListChatMessages(ctx, args[0], o)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Messages))
				for i, m := range l.Messages {
					rows[i] = msgRow(m)
				}
				return cliutil.ListPage("messages", l.Messages, l.NextPageToken, []string{"NAME", "CREATED", "SENDER", "TEXT"}, rows), &cliutil.Meta{Total: len(l.Messages), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	pageFlags(cmd, &o)
	cmd.Flags().StringVar(&since, "since", "", "이 시각 이후 메시지만 (RFC 3339)")
	cmd.Flags().BoolVar(&desc, "desc", false, "최신 순")
	return cmd
}

func newMsgView() *cobra.Command {
	return &cobra.Command{
		Use: "view <spaces/ID/messages/ID>", Short: "메시지 하나", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				m, err := c.GetChatMessage(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				r := msgRow(*m)
				return cliutil.View(m, "NAME", r[0], "CREATED", r[1], "SENDER", r[2], "THREAD", threadName(m), "TEXT", m.Text), nil, nil
			})
		},
	}
}

func threadName(m *google.ChatMessage) string {
	if m.Thread == nil {
		return ""
	}
	return m.Thread.Name
}

func newMsgSend() *cobra.Command {
	var text, file, thread, threadKey string
	cmd := &cobra.Command{
		Use: "send <space>", Short: "스페이스에 메시지를 보낸다 (취소할 수 없다 — 허용 목록에 사람이 넣어야 열린다)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, sendReason); err != nil {
				return err
			}
			body, err := cliutil.ReadText(cmd, text, file, "text", "text-file")
			if err != nil {
				return err
			}
			if body == "" {
				return cliutil.Args("--text나 --text-file로 본문을 주세요")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				m, err := c.CreateChatMessage(ctx, args[0], body, thread, threadKey)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(m, "NAME", m.Name, "THREAD", threadName(m)), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&text, "text", "", "본문")
	cmd.Flags().StringVar(&file, "text-file", "", "본문을 읽을 파일 (-면 표준 입력)")
	cmd.Flags().StringVar(&thread, "thread", "", "이 스레드(spaces/ID/threads/ID)에 답한다")
	cmd.Flags().StringVar(&threadKey, "thread-key", "", "스레드 키 (같은 키면 같은 스레드)")
	return cmd
}

func newMsgUpdate() *cobra.Command {
	var text, file string
	cmd := &cobra.Command{
		Use: "update <spaces/ID/messages/ID>", Short: "내가 보낸 메시지의 본문을 고친다 (허용 목록에 사람이 넣어야 열린다)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "고친 메시지가 받은 사람에게 바로 보이고 되돌릴 수 없다"); err != nil {
				return err
			}
			body, err := cliutil.ReadText(cmd, text, file, "text", "text-file")
			if err != nil {
				return err
			}
			if body == "" {
				return cliutil.Args("--text나 --text-file로 새 본문을 주세요")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				m, err := c.UpdateChatMessage(ctx, args[0], body)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(m, "NAME", m.Name, "TEXT", m.Text), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&text, "text", "", "새 본문")
	cmd.Flags().StringVar(&file, "text-file", "", "새 본문을 읽을 파일 (-면 표준 입력)")
	return cmd
}
