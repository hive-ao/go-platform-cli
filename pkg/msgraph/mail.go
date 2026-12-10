// @author Seok Kyun. Choi.
// @since 2026-12-10
package msgraph

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

// messageSelect keeps list answers small: bodies are fetched with GetMessage.
const messageSelect = "id,subject,from,toRecipients,receivedDateTime,isRead,isDraft,hasAttachments,bodyPreview,importance,parentFolderId,conversationId,webLink"

// ListMailFolders lists the top-level mail folders (Inbox, Drafts, ...).
func (c *Client) ListMailFolders(ctx context.Context, limit int) ([]Object, error) {
	return c.List(ctx, "me/mailFolders", nil, limit)
}

// MessagesOptions filters ListMessages.
type MessagesOptions struct {
	// Folder is a folder id or a well-known name (inbox, drafts, sentitems,
	// archive, deleteditems, junkemail). Empty lists across all folders.
	Folder string
	// Search is a Graph $search (KQL) expression.
	Search string
	// Filter is a raw $filter.
	Filter string
	Unread bool
	Limit  int
}

// ListMessages lists messages, newest first.
func (c *Client) ListMessages(ctx context.Context, o MessagesOptions) ([]Object, error) {
	path := "me/messages"
	if o.Folder != "" {
		path = "me/mailFolders/" + esc(o.Folder) + "/messages"
	}
	q := url.Values{"$select": {messageSelect}}
	var filters []string
	if o.Filter != "" {
		filters = append(filters, "("+o.Filter+")")
	}
	if o.Unread {
		filters = append(filters, "isRead eq false")
	}
	if len(filters) > 0 {
		q.Set("$filter", strings.Join(filters, " and "))
	}
	if o.Search != "" {
		// $search cannot be combined with $orderby; Graph sorts by relevance.
		q.Set("$search", `"`+strings.ReplaceAll(o.Search, `"`, `\"`)+`"`)
	} else {
		q.Set("$orderby", "receivedDateTime desc")
	}
	return c.List(ctx, path, q, o.Limit)
}

// GetMessage reads one message with its body.
func (c *Client) GetMessage(ctx context.Context, id string) (Object, error) {
	return c.get(ctx, "me/messages/"+esc(id), nil)
}

// MessageInput is a message to draft or send.
type MessageInput struct {
	Subject     string
	Body        string
	HTML        bool
	To, Cc, Bcc []string
	Importance  string // low | normal | high; empty keeps the default
}

func recipients(addrs []string) []Object {
	out := make([]Object, 0, len(addrs))
	for _, a := range addrs {
		out = append(out, Object{"emailAddress": Object{"address": a}})
	}
	return out
}

func (m MessageInput) object() Object {
	ct := "text"
	if m.HTML {
		ct = "html"
	}
	o := Object{
		"subject":      m.Subject,
		"body":         Object{"contentType": ct, "content": m.Body},
		"toRecipients": recipients(m.To),
	}
	if len(m.Cc) > 0 {
		o["ccRecipients"] = recipients(m.Cc)
	}
	if len(m.Bcc) > 0 {
		o["bccRecipients"] = recipients(m.Bcc)
	}
	if m.Importance != "" {
		o["importance"] = m.Importance
	}
	return o
}

// CreateDraft saves a message in Drafts. Nothing is sent.
func (c *Client) CreateDraft(ctx context.Context, m MessageInput) (Object, error) {
	return c.post(ctx, "me/messages", m.object())
}

// UpdateDraft changes a draft; only the fields set in patch are touched.
func (c *Client) UpdateDraft(ctx context.Context, id string, patch Object) (Object, error) {
	return c.patch(ctx, "me/messages/"+esc(id), patch)
}

// CreateReply makes a reply (or reply-all) draft to a message. Nothing is sent.
func (c *Client) CreateReply(ctx context.Context, id string, all bool, comment string) (Object, error) {
	action := "createReply"
	if all {
		action = "createReplyAll"
	}
	var body any
	if comment != "" {
		body = Object{"comment": comment}
	}
	return c.post(ctx, "me/messages/"+esc(id)+"/"+action, body)
}

// SendDraft sends an existing draft. It cannot be taken back.
func (c *Client) SendDraft(ctx context.Context, id string) error {
	_, err := c.post(ctx, "me/messages/"+esc(id)+"/send", nil)
	return err
}

// SendMail composes and sends in one call. It cannot be taken back.
func (c *Client) SendMail(ctx context.Context, m MessageInput, saveToSent bool) error {
	if len(m.To) == 0 {
		return errors.New("받는 사람이 없습니다")
	}
	_, err := c.post(ctx, "me/sendMail", Object{"message": m.object(), "saveToSentItems": saveToSent})
	return err
}

// MarkRead sets a message's read state.
func (c *Client) MarkRead(ctx context.Context, id string, read bool) (Object, error) {
	return c.patch(ctx, "me/messages/"+esc(id), Object{"isRead": read})
}

// MoveMessage moves a message to a folder (id or well-known name).
func (c *Client) MoveMessage(ctx context.Context, id, folder string) (Object, error) {
	return c.post(ctx, "me/messages/"+esc(id)+"/move", Object{"destinationId": folder})
}

// CreateMailFolder makes a folder under the mailbox root, or under parent
// when it is given.
func (c *Client) CreateMailFolder(ctx context.Context, name, parent string) (Object, error) {
	path := "me/mailFolders"
	if parent != "" {
		path = "me/mailFolders/" + esc(parent) + "/childFolders"
	}
	return c.post(ctx, path, Object{"displayName": name})
}

// ListAttachments lists a message's attachments (metadata only).
func (c *Client) ListAttachments(ctx context.Context, messageID string, limit int) ([]Object, error) {
	return c.List(ctx, "me/messages/"+esc(messageID)+"/attachments", url.Values{"$select": {"id,name,contentType,size,isInline"}}, limit)
}
