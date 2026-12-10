// @author Seok Kyun. Choi.
// @since 2026-12-10
package gmail

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

const sendReason = "보낸 메일은 취소할 수 없다"

func newSendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "send",
		Short: "메일을 보낸다 (보낸 메일은 취소할 수 없다 — 허용 목록에 사람이 넣어야 열린다)",
		Long: `메일을 만들어 바로 보낸다. 먼저 'gmail draft create'로 초안을 만들어 확인한 뒤 'gmail draft send'로 보내는 길도 있다
(그것도 허용 목록이 필요하다). --reply-to-message <id>를 주면 원 메일의 스레드에 답장으로 붙는다.`,
		Args: cobra.NoArgs,
	}
	f := bindCompose(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if err := cliutil.Guard(cmd, sendReason); err != nil {
			return err
		}
		return cliutil.RunLong(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
			raw, thread, err := f.build(cmd, ctx, c)
			if err != nil {
				return nil, nil, err
			}
			m, err := c.SendMessage(ctx, raw, thread)
			if err != nil {
				return nil, nil, err
			}
			return cliutil.View(m, "ID", m.ID, "THREAD", m.ThreadID), nil, nil
		})
	}
	return cmd
}

func newThreadCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "thread", Short: "대화(스레드)를 다룬다"}
	cmd.AddCommand(newThreadList(), newThreadView(), newThreadModify())
	return cmd
}

func newThreadList() *cobra.Command {
	var o google.ListOpts
	cmd := &cobra.Command{
		Use: "list", Short: "대화 목록", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListThreads(ctx, o)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Threads))
				for i, t := range l.Threads {
					rows[i] = []string{t.ID, cliutil.Cell(t.Snippet, 80)}
				}
				return cliutil.ListPage("threads", l.Threads, l.NextPageToken, []string{"ID", "SNIPPET"}, rows), &cliutil.Meta{Total: len(l.Threads), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	listFlags(cmd, &o)
	return cmd
}

func newThreadView() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use: "view <threadId>", Short: "대화와 그 안의 메일들", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				t, err := c.GetThread(ctx, args[0], format)
				if err != nil {
					return nil, nil, err
				}
				views := make([]messageView, len(t.Messages))
				rows := make([][]string, len(t.Messages))
				for i := range t.Messages {
					views[i] = toView(&t.Messages[i])
					rows[i] = []string{views[i].ID, cliutil.Cell(views[i].From, 30), cliutil.Cell(views[i].Subject, 40), views[i].Date, cliutil.Cell(views[i].Text, 120)}
				}
				obj := struct {
					ID       string        `json:"id"`
					Messages []messageView `json:"messages"`
				}{t.ID, views}
				return cliutil.Table(obj, []string{"ID", "FROM", "SUBJECT", "DATE", "TEXT"}, rows), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&format, "format", "full", "full | metadata | minimal")
	return cmd
}

func newThreadModify() *cobra.Command {
	cmd := &cobra.Command{Use: "modify <threadId>", Short: "대화 안 모든 메일의 라벨을 붙이고 뗀다", Args: cobra.ExactArgs(1)}
	add, remove := labelOps(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(*add)+len(*remove) == 0 {
			return cliutil.Args("--add-label이나 --remove-label이 필요합니다")
		}
		return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
			t, err := c.ModifyThread(ctx, args[0], *add, *remove)
			if err != nil {
				return nil, nil, err
			}
			return cliutil.View(t, "ID", t.ID, "MESSAGES", fmt.Sprint(len(t.Messages))), nil, nil
		})
	}
	return cmd
}

func newDraftCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "draft", Short: "초안을 다룬다"}
	cmd.AddCommand(newDraftList(), newDraftView(), newDraftCreate(), newDraftUpdate(), newDraftSend(),
		cliutil.NewDelete(cliutil.DeleteSpec{
			Use: "delete <draftId>", Short: "초안을 지운다", Reason: "초안이 사라진다", Prompt: "%s 초안을 지우시겠습니까?",
			API: google.Gmail, Args: cobra.ExactArgs(1),
			Path: func(a []string) (string, error) { return "users/me/drafts/" + cliutil.Esc(a[0]), nil },
		}))
	return cmd
}

func newDraftList() *cobra.Command {
	var o google.ListOpts
	cmd := &cobra.Command{
		Use: "list", Short: "초안 목록", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListDrafts(ctx, o)
				if err != nil {
					return nil, nil, err
				}
				rows := make([][]string, len(l.Drafts))
				for i, d := range l.Drafts {
					msg := ""
					if d.Message != nil {
						msg = d.Message.ID
					}
					rows[i] = []string{d.ID, msg}
				}
				return cliutil.ListPage("drafts", l.Drafts, l.NextPageToken, []string{"DRAFT_ID", "MESSAGE_ID"}, rows), &cliutil.Meta{Total: len(l.Drafts), Truncated: l.NextPageToken != ""}, nil
			})
		},
	}
	listFlags(cmd, &o)
	return cmd
}

func newDraftView() *cobra.Command {
	return &cobra.Command{
		Use: "view <draftId>", Short: "초안 하나", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				d, err := c.GetDraft(ctx, args[0], "full")
				if err != nil {
					return nil, nil, err
				}
				v := messageView{}
				if d.Message != nil {
					v = toView(d.Message)
				}
				obj := struct {
					ID      string      `json:"id"`
					Message messageView `json:"message"`
				}{d.ID, v}
				return cliutil.View(obj, "DRAFT_ID", d.ID, "TO", v.To, "SUBJECT", v.Subject, "TEXT", cliutil.Cell(v.Text, 2000)), nil, nil
			})
		},
	}
}

func newDraftCreate() *cobra.Command {
	cmd := &cobra.Command{Use: "create", Short: "초안을 만든다 (보내지 않는다)", Args: cobra.NoArgs}
	f := bindCompose(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return cliutil.RunLong(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
			raw, thread, err := f.build(cmd, ctx, c)
			if err != nil {
				return nil, nil, err
			}
			d, err := c.CreateDraft(ctx, raw, thread)
			if err != nil {
				return nil, nil, err
			}
			return cliutil.View(d, "DRAFT_ID", d.ID), nil, nil
		})
	}
	return cmd
}

func newDraftUpdate() *cobra.Command {
	cmd := &cobra.Command{Use: "update <draftId>", Short: "초안의 내용을 통째로 바꾼다 (보내지 않는다)", Args: cobra.ExactArgs(1)}
	f := bindCompose(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return cliutil.RunLong(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
			raw, thread, err := f.build(cmd, ctx, c)
			if err != nil {
				return nil, nil, err
			}
			d, err := c.UpdateDraft(ctx, args[0], raw, thread)
			if err != nil {
				return nil, nil, err
			}
			return cliutil.View(d, "DRAFT_ID", d.ID), nil, nil
		})
	}
	return cmd
}

func newDraftSend() *cobra.Command {
	return &cobra.Command{
		Use: "send <draftId>", Short: "초안을 보낸다 (보낸 메일은 취소할 수 없다 — 허용 목록에 사람이 넣어야 열린다)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, sendReason); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				m, err := c.SendDraft(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(m, "ID", m.ID, "THREAD", m.ThreadID), nil, nil
			})
		},
	}
}
