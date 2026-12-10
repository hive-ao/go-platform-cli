// @author Seok Kyun. Choi.
// @since 2026-12-10

// Package mail is the `mail` command: folders, messages, drafts and sending.
// There is no delete; sending is guarded.
package mail

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
)

var messageCols = []cliutil.Col{
	{Head: "ID", Path: "id", Width: 14}, {Head: "RECEIVED", Path: "receivedDateTime"},
	{Head: "FROM", Path: "from.emailAddress.address", Width: 28}, {Head: "SUBJECT", Path: "subject", Width: 50},
	{Head: "READ", Path: "isRead"},
}

// NewCommand returns the `mail` command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "mail", Short: "메일 — 폴더·메시지·초안·보내기 (삭제는 제공하지 않는다)"}
	cmd.AddCommand(newFoldersCmd(), newFolderCmd(), newListCmd(), newViewCmd(), newAttachmentsCmd(),
		newDraftCmd(), newReplyCmd(), newSendCmd(), newMarkCmd(), newMoveCmd())
	return cmd
}

func newFoldersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "folders", Short: "메일 폴더를 나열한다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			limit, _ := cmd.Flags().GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListMailFolders(ctx, limit)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("folders", items, []cliutil.Col{
					{Head: "ID", Path: "id", Width: 20}, {Head: "NAME", Path: "displayName"},
					{Head: "TOTAL", Path: "totalItemCount"}, {Head: "UNREAD", Path: "unreadItemCount"}}), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().Int("limit", 50, "최대 개수")
	return cmd
}

func newFolderCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "folder", Short: "메일 폴더를 만든다"}
	create := &cobra.Command{
		Use: "create <이름>", Short: "메일 폴더를 만든다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			parent, _ := cmd.Flags().GetString("parent")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateMailFolder(ctx, args[0], parent)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "NAME", Path: "displayName"}), nil, nil
			})
		},
	}
	create.Flags().String("parent", "", "상위 폴더 ID·이름 (생략하면 최상위)")
	cmd.AddCommand(create)
	return cmd
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "list", Short: "메시지를 최신순으로 나열한다", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			var o msgraph.MessagesOptions
			o.Folder, _ = fl.GetString("folder")
			o.Search, _ = fl.GetString("search")
			o.Filter, _ = fl.GetString("filter")
			o.Unread, _ = fl.GetBool("unread")
			o.Limit, _ = fl.GetInt("limit")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListMessages(ctx, o)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("messages", items, messageCols), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
	cmd.Flags().String("folder", "", "폴더 ID 또는 inbox·drafts·sentitems·archive·junkemail (생략하면 전체)")
	cmd.Flags().String("search", "", "검색어 (Graph $search)")
	cmd.Flags().String("filter", "", "OData $filter 식")
	cmd.Flags().Bool("unread", false, "읽지 않은 것만")
	cmd.Flags().Int("limit", 25, "최대 개수")
	return cmd
}

func newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use: "view <메시지ID>", Short: "메시지 한 건을 본문과 함께 읽는다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.GetMessage(ctx, args[0])
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o,
					cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "SUBJECT", Path: "subject"},
					cliutil.Col{Head: "FROM", Path: "from.emailAddress.address"}, cliutil.Col{Head: "TO", Path: "toRecipients"},
					cliutil.Col{Head: "RECEIVED", Path: "receivedDateTime"}, cliutil.Col{Head: "BODY", Path: "body.content", Width: 2000}), nil, nil
			})
		},
	}
}

func newAttachmentsCmd() *cobra.Command {
	return &cobra.Command{
		Use: "attachments <메시지ID>", Short: "첨부 파일 목록(메타데이터)을 본다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				items, err := c.ListAttachments(ctx, args[0], 100)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ListOf("attachments", items, []cliutil.Col{
					{Head: "ID", Path: "id", Width: 20}, {Head: "NAME", Path: "name"},
					{Head: "TYPE", Path: "contentType"}, {Head: "SIZE", Path: "size"}}), &cliutil.Meta{Total: len(items)}, nil
			})
		},
	}
}

// addMessageFlags registers the flags shared by draft create, draft update and send.
func addMessageFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringArray("to", nil, "받는 사람 (반복·쉼표 가능)")
	f.StringArray("cc", nil, "참조")
	f.StringArray("bcc", nil, "숨은 참조")
	f.String("subject", "", "제목")
	f.String("body", "", "본문")
	f.String("body-file", "", "본문을 읽을 파일 (-면 표준 입력)")
	f.Bool("html", false, "본문이 HTML")
	f.String("importance", "", "low | normal | high")
}

func messageInput(cmd *cobra.Command) (msgraph.MessageInput, error) {
	f := cmd.Flags()
	body, err := cliutil.ReadBody(cmd, cmd.InOrStdin())
	if err != nil {
		return msgraph.MessageInput{}, err
	}
	var m msgraph.MessageInput
	to, _ := f.GetStringArray("to")
	cc, _ := f.GetStringArray("cc")
	bcc, _ := f.GetStringArray("bcc")
	m.To, m.Cc, m.Bcc = cliutil.Addrs(to), cliutil.Addrs(cc), cliutil.Addrs(bcc)
	m.Subject, _ = f.GetString("subject")
	m.Body = body
	m.HTML, _ = f.GetBool("html")
	m.Importance, _ = f.GetString("importance")
	return m, nil
}

func draftView(o msgraph.Object) any {
	return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "SUBJECT", Path: "subject"},
		cliutil.Col{Head: "TO", Path: "toRecipients"}, cliutil.Col{Head: "WEB", Path: "webLink"})
}

func newDraftCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "draft", Short: "초안을 만들고 고치고 보낸다"}

	create := &cobra.Command{
		Use: "create", Short: "초안을 저장한다 (보내지 않는다)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := messageInput(cmd)
			if err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateDraft(ctx, m)
				if err != nil {
					return nil, nil, err
				}
				return draftView(o), nil, nil
			})
		},
	}
	addMessageFlags(create)

	update := &cobra.Command{
		Use: "update <초안ID>", Short: "초안을 고친다 (준 필드만)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			patch := msgraph.Object{}
			if fl.Changed("subject") {
				patch["subject"], _ = fl.GetString("subject")
			}
			if fl.Changed("body") || fl.Changed("body-file") {
				body, err := cliutil.ReadBody(cmd, cmd.InOrStdin())
				if err != nil {
					return err
				}
				ct := "text"
				if h, _ := fl.GetBool("html"); h {
					ct = "html"
				}
				patch["body"] = msgraph.Object{"contentType": ct, "content": body}
			}
			for flag, key := range map[string]string{"to": "toRecipients", "cc": "ccRecipients", "bcc": "bccRecipients"} {
				if fl.Changed(flag) {
					v, _ := fl.GetStringArray(flag)
					patch[key] = recipientObjects(cliutil.Addrs(v))
				}
			}
			if fl.Changed("importance") {
				patch["importance"], _ = fl.GetString("importance")
			}
			if len(patch) == 0 {
				return cliutil.Args("바꿀 항목이 없습니다 — --subject·--body·--to 등 하나 이상")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.UpdateDraft(ctx, args[0], patch)
				if err != nil {
					return nil, nil, err
				}
				return draftView(o), nil, nil
			})
		},
	}
	addMessageFlags(update)

	send := &cobra.Command{
		Use: "send <초안ID>", Short: "초안을 보낸다 (되돌릴 수 없다 — 허용 목록 필요)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "보낸 메일은 되돌릴 수 없습니다"); err != nil {
				return err
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				if err := c.SendDraft(ctx, args[0]); err != nil {
					return nil, nil, err
				}
				return cliutil.Done("draft send", "id", args[0]), nil, nil
			})
		},
	}
	cmd.AddCommand(create, update, send)
	return cmd
}

func recipientObjects(addrs []string) []msgraph.Object {
	out := make([]msgraph.Object, 0, len(addrs))
	for _, a := range addrs {
		out = append(out, msgraph.Object{"emailAddress": msgraph.Object{"address": a}})
	}
	return out
}

func newReplyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "reply <메시지ID>", Short: "답장 초안을 만든다 (보내지 않는다 — 보내려면 draft send)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			all, _ := cmd.Flags().GetBool("all")
			comment, _ := cmd.Flags().GetString("comment")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.CreateReply(ctx, args[0], all, comment)
				if err != nil {
					return nil, nil, err
				}
				return draftView(o), nil, nil
			})
		},
	}
	cmd.Flags().Bool("all", false, "전체 답장")
	cmd.Flags().String("comment", "", "답장 앞에 붙일 글")
	return cmd
}

func newSendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "send", Short: "메일을 바로 보낸다 (되돌릴 수 없다 — 허용 목록 필요)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cliutil.Guard(cmd, "보낸 메일은 되돌릴 수 없습니다"); err != nil {
				return err
			}
			m, err := messageInput(cmd)
			if err != nil {
				return err
			}
			if len(m.To) == 0 {
				return cliutil.Args("--to가 필요합니다")
			}
			save, _ := cmd.Flags().GetBool("no-save-sent")
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				if err := c.SendMail(ctx, m, !save); err != nil {
					return nil, nil, err
				}
				return cliutil.Done("send", "subject", m.Subject, "to", fmt.Sprint(m.To)), nil, nil
			})
		},
	}
	addMessageFlags(cmd)
	cmd.Flags().Bool("no-save-sent", false, "보낸 편지함에 사본을 남기지 않는다")
	return cmd
}

func newMarkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "mark <메시지ID>", Short: "읽음·안 읽음으로 표시한다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			read, _ := cmd.Flags().GetBool("read")
			unread, _ := cmd.Flags().GetBool("unread")
			if read == unread {
				return cliutil.Args("--read 또는 --unread 중 하나만 주세요")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.MarkRead(ctx, args[0], read)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "READ", Path: "isRead"}), nil, nil
			})
		},
	}
	cmd.Flags().Bool("read", false, "읽음")
	cmd.Flags().Bool("unread", false, "안 읽음")
	return cmd
}

func newMoveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "move <메시지ID> --to <폴더>", Short: "메시지를 다른 폴더로 옮긴다", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			to, _ := cmd.Flags().GetString("to")
			if to == "" {
				return cliutil.Args("--to가 필요합니다")
			}
			return cliutil.Run(cmd, func(ctx context.Context, c *msgraph.Client) (any, *cliutil.Meta, error) {
				o, err := c.MoveMessage(ctx, args[0], to)
				if err != nil {
					return nil, nil, err
				}
				return cliutil.ViewOf(o, cliutil.Col{Head: "ID", Path: "id"}, cliutil.Col{Head: "FOLDER", Path: "parentFolderId"}), nil, nil
			})
		},
	}
	cmd.Flags().String("to", "", "대상 폴더 ID 또는 archive·inbox 등 (필수)")
	return cmd
}
