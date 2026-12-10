// @author Seok Kyun. Choi.
// @since 2026-12-10
package gmail

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/google"
)

func newMessageCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "message", Aliases: []string{"msg"}, Short: "메일(메시지)을 다룬다"}
	cmd.AddCommand(newMessageList(), newMessageView(), newMessageModify(), newMessageTrash(true), newMessageTrash(false),
		newAttachmentsCmd(), newAttachmentCmd(),
		cliutil.NewDelete(cliutil.DeleteSpec{
			Use: "delete <messageId>", Short: "메일을 휴지통을 거치지 않고 영구 삭제한다", Reason: "메일이 영구히 사라진다(휴지통에도 남지 않는다)", Prompt: "%s 메일을 영구 삭제하시겠습니까?",
			API: google.Gmail, Args: cobra.ExactArgs(1),
			Path: func(a []string) (string, error) { return "users/me/messages/" + cliutil.Esc(a[0]), nil },
		}))
	return cmd
}

// summary는 목록에 보이는 메일 한 줄이다.
type summary struct {
	ID       string   `json:"id"`
	ThreadID string   `json:"threadId"`
	From     string   `json:"from,omitempty"`
	To       string   `json:"to,omitempty"`
	Subject  string   `json:"subject,omitempty"`
	Date     string   `json:"date,omitempty"`
	Snippet  string   `json:"snippet,omitempty"`
	LabelIDs []string `json:"labelIds,omitempty"`
}

func newMessageList() *cobra.Command {
	var o google.ListOpts
	var details bool
	cmd := &cobra.Command{
		Use: "list", Short: "메일 목록 (--details로 보낸 사람·제목·날짜까지)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				l, err := c.ListMessages(ctx, o)
				if err != nil {
					return nil, nil, err
				}
				items := make([]summary, 0, len(l.Messages))
				for _, r := range l.Messages {
					s := summary{ID: r.ID, ThreadID: r.ThreadID}
					if details {
						m, err := c.GetMessage(ctx, r.ID, "metadata", []string{"From", "To", "Subject", "Date"})
						if err != nil {
							return nil, nil, err
						}
						s = summary{ID: m.ID, ThreadID: m.ThreadID, From: header(m, "From"), To: header(m, "To"), Subject: header(m, "Subject"),
							Date: header(m, "Date"), Snippet: m.Snippet, LabelIDs: m.LabelIDs}
					}
					items = append(items, s)
				}
				rows := make([][]string, len(items))
				for i, s := range items {
					rows[i] = []string{s.ID, cliutil.Cell(s.From, 30), cliutil.Cell(s.Subject, 50), s.Date}
				}
				meta := &cliutil.Meta{Total: len(items), Truncated: l.NextPageToken != ""}
				return cliutil.ListPage("messages", items, l.NextPageToken, []string{"ID", "FROM", "SUBJECT", "DATE"}, rows), meta, nil
			})
		},
	}
	listFlags(cmd, &o)
	cmd.Flags().BoolVar(&details, "details", false, "메일마다 헤더(보낸 사람·제목·날짜)를 더 가져온다 (메일 수만큼 호출)")
	return cmd
}

// messageView는 메일 한 통의 사람·에이전트용 요약이다.
type messageView struct {
	ID          string                  `json:"id"`
	ThreadID    string                  `json:"threadId"`
	LabelIDs    []string                `json:"labelIds,omitempty"`
	Snippet     string                  `json:"snippet,omitempty"`
	From        string                  `json:"from,omitempty"`
	To          string                  `json:"to,omitempty"`
	Cc          string                  `json:"cc,omitempty"`
	Subject     string                  `json:"subject,omitempty"`
	Date        string                  `json:"date,omitempty"`
	MessageID   string                  `json:"messageId,omitempty"`
	Text        string                  `json:"text,omitempty"`
	Attachments []google.AttachmentInfo `json:"attachments,omitempty"`
}

func toView(m *google.Message) messageView {
	return messageView{ID: m.ID, ThreadID: m.ThreadID, LabelIDs: m.LabelIDs, Snippet: m.Snippet,
		From: header(m, "From"), To: header(m, "To"), Cc: header(m, "Cc"), Subject: header(m, "Subject"), Date: header(m, "Date"),
		MessageID: header(m, "Message-ID"), Text: m.Text(), Attachments: m.Attachments()}
}

func newMessageView() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use: "view <messageId>", Short: "메일 한 통 — 헤더·본문 글·첨부 목록", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch format {
			case "full", "metadata", "minimal", "raw":
			default:
				return cliutil.Args("--format은 full, metadata, minimal, raw 중 하나여야 합니다: %q", format)
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				m, err := c.GetMessage(ctx, args[0], format, nil)
				if err != nil {
					return nil, nil, err
				}
				if format == "raw" || format == "minimal" {
					return cliutil.View(m, "ID", m.ID, "THREAD", m.ThreadID, "LABELS", strings.Join(m.LabelIDs, ","), "SNIPPET", m.Snippet), nil, nil
				}
				v := toView(m)
				return cliutil.View(v, "ID", v.ID, "THREAD", v.ThreadID, "FROM", v.From, "TO", v.To, "CC", v.Cc, "SUBJECT", v.Subject,
					"DATE", v.Date, "LABELS", strings.Join(v.LabelIDs, ","), "ATTACHMENTS", fmt.Sprint(len(v.Attachments)),
					"TEXT", cliutil.Cell(v.Text, 2000)), nil, nil
			})
		},
	}
	cmd.Flags().StringVar(&format, "format", "full", "full(본문 포함) | metadata(헤더만) | minimal | raw(원문 RFC 822)")
	return cmd
}

func newMessageModify() *cobra.Command {
	cmd := &cobra.Command{Use: "modify <messageId>", Short: "라벨을 붙이고 뗀다 (읽음·보관·별표)", Args: cobra.ExactArgs(1)}
	add, remove := labelOps(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(*add)+len(*remove) == 0 {
			return cliutil.Args("--add-label이나 --remove-label이 필요합니다")
		}
		return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
			m, err := c.ModifyMessage(ctx, args[0], *add, *remove)
			if err != nil {
				return nil, nil, err
			}
			return cliutil.View(m, "ID", m.ID, "THREAD", m.ThreadID, "LABELS", strings.Join(m.LabelIDs, ",")), nil, nil
		})
	}
	return cmd
}

func newMessageTrash(trash bool) *cobra.Command {
	use, short := "untrash <messageId>", "휴지통의 메일을 되살린다"
	if trash {
		use, short = "trash <messageId>", "메일을 휴지통으로 옮긴다 (30일 안에 되살릴 수 있다)"
	}
	return &cobra.Command{
		Use: use, Short: short, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				var m *google.Message
				var err error
				if trash {
					m, err = c.TrashMessage(ctx, args[0])
				} else {
					m, err = c.UntrashMessage(ctx, args[0])
				}
				if err != nil {
					return nil, nil, err
				}
				return cliutil.View(m, "ID", m.ID, "LABELS", strings.Join(m.LabelIDs, ",")), nil, nil
			})
		},
	}
}

func newAttachmentsCmd() *cobra.Command {
	return &cobra.Command{
		Use: "attachments <messageId>", Short: "메일의 첨부 목록", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				m, err := c.GetMessage(ctx, args[0], "full", nil)
				if err != nil {
					return nil, nil, err
				}
				as := m.Attachments()
				rows := make([][]string, len(as))
				for i, a := range as {
					rows[i] = []string{a.AttachmentID, a.Filename, a.MimeType, fmt.Sprint(a.Size)}
				}
				return cliutil.List("attachments", as, []string{"ATTACHMENT_ID", "FILENAME", "TYPE", "SIZE"}, rows), &cliutil.Meta{Total: len(as)}, nil
			})
		},
	}
}

func newAttachmentCmd() *cobra.Command {
	var out string
	cmd := &cobra.Command{
		Use: "attachment <messageId> <attachmentId> --output <파일>", Short: "첨부 하나를 내려받는다", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if out == "" {
				return cliutil.Args("--output이 필요합니다 (-면 표준 출력)")
			}
			return cliutil.RunLong(cmd, func(ctx context.Context, c *google.Client) (any, *cliutil.Meta, error) {
				data, err := c.GetAttachment(ctx, args[0], args[1])
				if err != nil {
					return nil, nil, err
				}
				return saveBytes(cmd, out, data)
			})
		},
	}
	cmd.Flags().StringVarP(&out, "output", "o", "", "저장할 파일 (-면 표준 출력, --agent와는 함께 쓸 수 없다)")
	return cmd
}

func saveBytes(cmd *cobra.Command, out string, data []byte) (any, *cliutil.Meta, error) {
	if out == "-" {
		if agent, _ := cmd.Flags().GetBool("agent"); agent {
			return nil, nil, cliutil.Args("--agent에서는 --output -를 쓸 수 없습니다 (JSON 봉투와 섞인다)")
		}
		_, err := cmd.OutOrStdout().Write(data)
		return nil, nil, err
	}
	if err := os.WriteFile(out, data, 0o600); err != nil {
		return nil, nil, fmt.Errorf("파일을 쓸 수 없습니다 (%s): %w", out, err)
	}
	return cliutil.Ack("saved", fmt.Sprintf("%s (%d bytes)", out, len(data))), nil, nil
}
