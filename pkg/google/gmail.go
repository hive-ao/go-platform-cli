// @author Seok Kyun. Choi.
// @since 2026-12-10
package google

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
)

// GmailProfile은 사서함 요약이다.
type GmailProfile struct {
	EmailAddress  string `json:"emailAddress"`
	MessagesTotal int    `json:"messagesTotal"`
	ThreadsTotal  int    `json:"threadsTotal"`
	HistoryID     string `json:"historyId"`
}

// Label은 지메일 라벨이다.
type Label struct {
	ID                    string `json:"id,omitempty"`
	Name                  string `json:"name,omitempty"`
	Type                  string `json:"type,omitempty"`
	MessageListVisibility string `json:"messageListVisibility,omitempty"`
	LabelListVisibility   string `json:"labelListVisibility,omitempty"`
	MessagesTotal         int    `json:"messagesTotal,omitempty"`
	MessagesUnread        int    `json:"messagesUnread,omitempty"`
	ThreadsTotal          int    `json:"threadsTotal,omitempty"`
	ThreadsUnread         int    `json:"threadsUnread,omitempty"`
}

// MessageRef는 목록의 메시지 참조다.
type MessageRef struct {
	ID       string `json:"id"`
	ThreadID string `json:"threadId"`
}

// MessageList는 메시지 목록 한 쪽이다.
type MessageList struct {
	Messages           []MessageRef `json:"messages"`
	NextPageToken      string       `json:"nextPageToken,omitempty"`
	ResultSizeEstimate int          `json:"resultSizeEstimate,omitempty"`
}

// Header는 메일 헤더 한 줄이다.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// PartBody는 MIME 부분의 본문(base64url)이다.
type PartBody struct {
	AttachmentID string `json:"attachmentId,omitempty"`
	Size         int    `json:"size,omitempty"`
	Data         string `json:"data,omitempty"`
}

// MessagePart는 MIME 트리의 한 마디다.
type MessagePart struct {
	PartID   string        `json:"partId,omitempty"`
	MimeType string        `json:"mimeType,omitempty"`
	Filename string        `json:"filename,omitempty"`
	Headers  []Header      `json:"headers,omitempty"`
	Body     *PartBody     `json:"body,omitempty"`
	Parts    []MessagePart `json:"parts,omitempty"`
}

// Message는 메일 한 통이다.
type Message struct {
	ID           string       `json:"id"`
	ThreadID     string       `json:"threadId,omitempty"`
	LabelIDs     []string     `json:"labelIds,omitempty"`
	Snippet      string       `json:"snippet,omitempty"`
	HistoryID    string       `json:"historyId,omitempty"`
	InternalDate string       `json:"internalDate,omitempty"`
	SizeEstimate int          `json:"sizeEstimate,omitempty"`
	Payload      *MessagePart `json:"payload,omitempty"`
	Raw          string       `json:"raw,omitempty"`
}

// Header는 이름(대소문자 무시)의 첫 헤더 값이다.
func (m *Message) Header(name string) string {
	if m == nil || m.Payload == nil {
		return ""
	}
	for _, h := range m.Payload.Headers {
		if strings.EqualFold(h.Name, name) {
			return h.Value
		}
	}
	return ""
}

// Text는 본문 글이다 — text/plain 부분을 먼저, 없으면 text/html을 그대로. format=full일 때만 채워진다.
func (m *Message) Text() string {
	if m == nil || m.Payload == nil {
		return ""
	}
	if s := findPart(m.Payload, "text/plain"); s != "" {
		return s
	}
	return findPart(m.Payload, "text/html")
}

func findPart(p *MessagePart, mimeType string) string {
	if p.MimeType == mimeType && p.Filename == "" && p.Body != nil && p.Body.Data != "" {
		if b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(p.Body.Data, "=")); err == nil {
			return string(b)
		}
	}
	for i := range p.Parts {
		if s := findPart(&p.Parts[i], mimeType); s != "" {
			return s
		}
	}
	return ""
}

// AttachmentInfo는 메시지에 붙은 첨부의 요약이다.
type AttachmentInfo struct {
	AttachmentID string `json:"attachmentId"`
	Filename     string `json:"filename"`
	MimeType     string `json:"mimeType"`
	Size         int    `json:"size"`
}

// Attachments는 첨부 목록이다. format=full일 때만 채워진다.
func (m *Message) Attachments() []AttachmentInfo {
	var out []AttachmentInfo
	var walk func(p *MessagePart)
	walk = func(p *MessagePart) {
		if p.Filename != "" && p.Body != nil && p.Body.AttachmentID != "" {
			out = append(out, AttachmentInfo{AttachmentID: p.Body.AttachmentID, Filename: p.Filename, MimeType: p.MimeType, Size: p.Body.Size})
		}
		for i := range p.Parts {
			walk(&p.Parts[i])
		}
	}
	if m != nil && m.Payload != nil {
		walk(m.Payload)
	}
	return out
}

// Thread는 대화 하나다.
type Thread struct {
	ID        string    `json:"id"`
	Snippet   string    `json:"snippet,omitempty"`
	HistoryID string    `json:"historyId,omitempty"`
	Messages  []Message `json:"messages,omitempty"`
}

// ThreadList는 대화 목록 한 쪽이다.
type ThreadList struct {
	Threads            []Thread `json:"threads"`
	NextPageToken      string   `json:"nextPageToken,omitempty"`
	ResultSizeEstimate int      `json:"resultSizeEstimate,omitempty"`
}

// Draft는 초안이다.
type Draft struct {
	ID      string   `json:"id"`
	Message *Message `json:"message,omitempty"`
}

// DraftList는 초안 목록 한 쪽이다.
type DraftList struct {
	Drafts             []Draft `json:"drafts"`
	NextPageToken      string  `json:"nextPageToken,omitempty"`
	ResultSizeEstimate int     `json:"resultSizeEstimate,omitempty"`
}

// ListOpts는 메시지·대화·초안 목록의 공통 조건이다.
type ListOpts struct {
	Query            string
	LabelIDs         []string
	PageToken        string
	MaxResults       int
	IncludeSpamTrash bool
}

func (o ListOpts) values() url.Values {
	q := qs("q", o.Query, "pageToken", o.PageToken, "maxResults", itoa(o.MaxResults))
	for _, l := range o.LabelIDs {
		q.Add("labelIds", l)
	}
	if o.IncludeSpamTrash {
		q.Set("includeSpamTrash", "true")
	}
	return q
}

const me = "users/me/"

// GmailProfile은 사서함 요약을 가져온다.
func (c *Client) GmailProfile(ctx context.Context) (*GmailProfile, error) {
	var out GmailProfile
	return &out, c.call(ctx, Gmail, "GET", me+"profile", nil, nil, &out)
}

// ListLabels는 라벨 전부를 가져온다.
func (c *Client) ListLabels(ctx context.Context) ([]Label, error) {
	var out struct {
		Labels []Label `json:"labels"`
	}
	err := c.call(ctx, Gmail, "GET", me+"labels", nil, nil, &out)
	return out.Labels, err
}

// GetLabel은 라벨 하나(메시지 수 포함)를 가져온다.
func (c *Client) GetLabel(ctx context.Context, id string) (*Label, error) {
	var out Label
	return &out, c.call(ctx, Gmail, "GET", me+"labels/"+esc(id), nil, nil, &out)
}

// CreateLabel은 라벨을 만든다.
func (c *Client) CreateLabel(ctx context.Context, l Label) (*Label, error) {
	l.ID = ""
	var out Label
	return &out, c.call(ctx, Gmail, "POST", me+"labels", nil, l, &out)
}

// UpdateLabel은 라벨의 이름·가시성을 고친다(채워 보낸 칸만).
func (c *Client) UpdateLabel(ctx context.Context, id string, l Label) (*Label, error) {
	l.ID = ""
	var out Label
	return &out, c.call(ctx, Gmail, "PATCH", me+"labels/"+esc(id), nil, l, &out)
}

// ListMessages는 조건에 맞는 메시지 참조를 가져온다.
func (c *Client) ListMessages(ctx context.Context, o ListOpts) (*MessageList, error) {
	var out MessageList
	return &out, c.call(ctx, Gmail, "GET", me+"messages", o.values(), nil, &out)
}

// GetMessage는 메일 한 통을 가져온다. format은 minimal·metadata·full·raw(빈 값은 full),
// metadataHeaders는 format=metadata일 때 돌려받을 헤더다.
func (c *Client) GetMessage(ctx context.Context, id, format string, metadataHeaders []string) (*Message, error) {
	q := qs("format", format)
	for _, h := range metadataHeaders {
		q.Add("metadataHeaders", h)
	}
	var out Message
	return &out, c.call(ctx, Gmail, "GET", me+"messages/"+esc(id), q, nil, &out)
}

// ModifyMessage는 메시지의 라벨을 더하고 뺀다(읽음 처리는 UNREAD 빼기, 보관은 INBOX 빼기).
func (c *Client) ModifyMessage(ctx context.Context, id string, add, remove []string) (*Message, error) {
	var out Message
	return &out, c.call(ctx, Gmail, "POST", me+"messages/"+esc(id)+"/modify", nil, modifyBody(add, remove), &out)
}

func modifyBody(add, remove []string) map[string][]string {
	if add == nil {
		add = []string{}
	}
	if remove == nil {
		remove = []string{}
	}
	return map[string][]string{"addLabelIds": add, "removeLabelIds": remove}
}

// TrashMessage는 메시지를 휴지통으로 옮긴다(30일 안에 되돌릴 수 있다).
func (c *Client) TrashMessage(ctx context.Context, id string) (*Message, error) {
	var out Message
	return &out, c.call(ctx, Gmail, "POST", me+"messages/"+esc(id)+"/trash", nil, nil, &out)
}

// UntrashMessage는 휴지통의 메시지를 되살린다.
func (c *Client) UntrashMessage(ctx context.Context, id string) (*Message, error) {
	var out Message
	return &out, c.call(ctx, Gmail, "POST", me+"messages/"+esc(id)+"/untrash", nil, nil, &out)
}

// GetAttachment는 첨부의 내용을 가져온다.
func (c *Client) GetAttachment(ctx context.Context, messageID, attachmentID string) ([]byte, error) {
	var out struct {
		Data string `json:"data"`
	}
	if err := c.call(ctx, Gmail, "GET", me+"messages/"+esc(messageID)+"/attachments/"+esc(attachmentID), nil, nil, &out); err != nil {
		return nil, err
	}
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(out.Data, "="))
	if err != nil {
		return nil, fmt.Errorf("첨부를 해독할 수 없습니다: %w", err)
	}
	return b, nil
}

// SendMessage는 MIME 본문(Mail.Bytes)을 보낸다. 보낸 메일은 취소할 수 없다.
func (c *Client) SendMessage(ctx context.Context, raw []byte, threadID string) (*Message, error) {
	var out Message
	return &out, c.call(ctx, Gmail, "POST", me+"messages/send", nil, rawBody(raw, threadID), &out)
}

func rawBody(raw []byte, threadID string) map[string]string {
	m := map[string]string{"raw": base64.RawURLEncoding.EncodeToString(raw)}
	if threadID != "" {
		m["threadId"] = threadID
	}
	return m
}

// ListThreads는 대화 목록을 가져온다.
func (c *Client) ListThreads(ctx context.Context, o ListOpts) (*ThreadList, error) {
	var out ThreadList
	return &out, c.call(ctx, Gmail, "GET", me+"threads", o.values(), nil, &out)
}

// GetThread는 대화와 그 안의 메일을 가져온다. format은 GetMessage와 같다.
func (c *Client) GetThread(ctx context.Context, id, format string) (*Thread, error) {
	var out Thread
	return &out, c.call(ctx, Gmail, "GET", me+"threads/"+esc(id), qs("format", format), nil, &out)
}

// ModifyThread는 대화 안 모든 메일의 라벨을 더하고 뺀다.
func (c *Client) ModifyThread(ctx context.Context, id string, add, remove []string) (*Thread, error) {
	var out Thread
	return &out, c.call(ctx, Gmail, "POST", me+"threads/"+esc(id)+"/modify", nil, modifyBody(add, remove), &out)
}

// ListDrafts는 초안 목록을 가져온다.
func (c *Client) ListDrafts(ctx context.Context, o ListOpts) (*DraftList, error) {
	var out DraftList
	return &out, c.call(ctx, Gmail, "GET", me+"drafts", o.values(), nil, &out)
}

// GetDraft는 초안 하나를 가져온다.
func (c *Client) GetDraft(ctx context.Context, id, format string) (*Draft, error) {
	var out Draft
	return &out, c.call(ctx, Gmail, "GET", me+"drafts/"+esc(id), qs("format", format), nil, &out)
}

// CreateDraft는 초안을 만든다.
func (c *Client) CreateDraft(ctx context.Context, raw []byte, threadID string) (*Draft, error) {
	var out Draft
	return &out, c.call(ctx, Gmail, "POST", me+"drafts", nil, map[string]any{"message": rawBody(raw, threadID)}, &out)
}

// UpdateDraft는 초안의 내용을 바꾼다.
func (c *Client) UpdateDraft(ctx context.Context, id string, raw []byte, threadID string) (*Draft, error) {
	var out Draft
	return &out, c.call(ctx, Gmail, "PUT", me+"drafts/"+esc(id), nil, map[string]any{"id": id, "message": rawBody(raw, threadID)}, &out)
}

// SendDraft는 초안을 보낸다. 보낸 메일은 취소할 수 없다.
func (c *Client) SendDraft(ctx context.Context, id string) (*Message, error) {
	var out Message
	return &out, c.call(ctx, Gmail, "POST", me+"drafts/send", nil, map[string]string{"id": id}, &out)
}
