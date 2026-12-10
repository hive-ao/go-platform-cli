// @author Seok Kyun. Choi.
// @since 2026-12-10
package google

import (
	"context"
	"fmt"
	"io"
	"regexp"
)

// 킵 API는 워크스페이스 계정에서만 되는 것으로 알려져 있다(WorkspaceOnly 참고).

// TextContent는 메모 본문 글이다.
type TextContent struct {
	Text string `json:"text"`
}

// ListItem은 체크리스트 한 줄이다.
type ListItem struct {
	Text           *TextContent `json:"text,omitempty"`
	Checked        bool         `json:"checked,omitempty"`
	ChildListItems []ListItem   `json:"childListItems,omitempty"`
}

// ListContent는 체크리스트 본문이다.
type ListContent struct {
	ListItems []ListItem `json:"listItems"`
}

// NoteBody는 메모 본문이다 — Text와 List 중 하나다.
type NoteBody struct {
	Text *TextContent `json:"text,omitempty"`
	List *ListContent `json:"list,omitempty"`
}

// KeepAttachment는 메모의 첨부다.
type KeepAttachment struct {
	Name     string   `json:"name,omitempty"`
	MimeType []string `json:"mimeType,omitempty"`
}

// Note는 킵 메모다. Name은 "notes/XXXX" 형태다.
type Note struct {
	Name        string           `json:"name,omitempty"`
	Title       string           `json:"title,omitempty"`
	Body        *NoteBody        `json:"body,omitempty"`
	CreateTime  string           `json:"createTime,omitempty"`
	UpdateTime  string           `json:"updateTime,omitempty"`
	TrashTime   string           `json:"trashTime,omitempty"`
	Trashed     bool             `json:"trashed,omitempty"`
	Attachments []KeepAttachment `json:"attachments,omitempty"`
}

// NoteList는 메모 목록 한 쪽이다.
type NoteList struct {
	Notes         []Note `json:"notes"`
	NextPageToken string `json:"nextPageToken,omitempty"`
}

var (
	noteName       = regexp.MustCompile(`^notes/[A-Za-z0-9_-]+$`)
	attachmentName = regexp.MustCompile(`^notes/[A-Za-z0-9_-]+/attachments/[A-Za-z0-9_-]+$`)
)

// NoteName은 "XXXX"나 "notes/XXXX"를 "notes/XXXX"로 맞추고 검사한다.
func NoteName(s string) (string, error) {
	if len(s) < 6 || s[:6] != "notes/" {
		s = "notes/" + s
	}
	if !noteName.MatchString(s) {
		return "", fmt.Errorf("메모 이름이 올바르지 않습니다: %q (notes/<ID>)", s)
	}
	return s, nil
}

// ListNotes는 메모 목록을 가져온다. filter는 예: "trashed = true".
func (c *Client) ListNotes(ctx context.Context, filter string, pageSize int, pageToken string) (*NoteList, error) {
	var out NoteList
	return &out, c.call(ctx, Keep, "GET", "notes", qs("filter", filter, "pageSize", itoa(pageSize), "pageToken", pageToken), nil, &out)
}

// GetNote는 메모 하나를 가져온다.
func (c *Client) GetNote(ctx context.Context, name string) (*Note, error) {
	n, err := NoteName(name)
	if err != nil {
		return nil, err
	}
	var out Note
	return &out, c.call(ctx, Keep, "GET", n, nil, nil, &out)
}

// CreateNote는 메모를 만든다. 체크리스트면 items(각 줄 글)를, 아니면 text를 쓴다.
func (c *Client) CreateNote(ctx context.Context, title, text string, items []string) (*Note, error) {
	if text != "" && len(items) > 0 {
		return nil, fmt.Errorf("본문 글과 체크리스트는 함께 쓸 수 없습니다")
	}
	n := Note{Title: title, Body: &NoteBody{}}
	if len(items) > 0 {
		l := &ListContent{}
		for _, it := range items {
			l.ListItems = append(l.ListItems, ListItem{Text: &TextContent{Text: it}})
		}
		n.Body.List = l
	} else {
		n.Body.Text = &TextContent{Text: text}
	}
	var out Note
	return &out, c.call(ctx, Keep, "POST", "notes", nil, n, &out)
}

// DownloadAttachment는 메모 첨부를 mimeType으로 내려 받는다. 호출자가 닫는다.
func (c *Client) DownloadAttachment(ctx context.Context, name, mimeType string) (io.ReadCloser, error) {
	if !attachmentName.MatchString(name) {
		return nil, fmt.Errorf("첨부 이름이 올바르지 않습니다: %q (notes/<ID>/attachments/<ID>)", name)
	}
	return c.stream(ctx, request{api: Keep, method: "GET", path: name, query: qs("alt", "media", "mimeType", mimeType)})
}
