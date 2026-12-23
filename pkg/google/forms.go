// @author Seok Kyun. Choi.
// @since 2026-12-23
package google

import "context"

// Form은 설문지다. Items는 구글이 준 모양 그대로다(질문 종류가 많다).
type Form struct {
	ID   string `json:"formId"`
	Info struct {
		Title         string `json:"title"`
		DocumentTitle string `json:"documentTitle,omitempty"`
		Description   string `json:"description,omitempty"`
	} `json:"info"`
	ResponderURI string           `json:"responderUri,omitempty"`
	LinkedSheet  string           `json:"linkedSheetId,omitempty"`
	Items        []map[string]any `json:"items,omitempty"`
}

// FormResponse는 응답 하나다. Answers는 질문 ID별 구글 모양 그대로다.
type FormResponse struct {
	ID        string         `json:"responseId"`
	Created   string         `json:"createTime,omitempty"`
	Submitted string         `json:"lastSubmittedTime,omitempty"`
	Email     string         `json:"respondentEmail,omitempty"`
	Answers   map[string]any `json:"answers,omitempty"`
}

// FormResponsePage는 응답의 한 쪽이다.
type FormResponsePage struct {
	Responses []FormResponse `json:"responses"`
	Page
}

// GetForm은 설문지를 읽는다.
func (c *Client) GetForm(ctx context.Context, id string) (*Form, error) {
	f := &Form{}
	return f, c.call(ctx, Forms, "GET", "forms/"+esc(id), nil, nil, f)
}

// ListFormResponses는 설문지의 응답을 읽는다.
func (c *Client) ListFormResponses(ctx context.Context, id string, max int, page string) (*FormResponsePage, error) {
	p := &FormResponsePage{}
	err := c.call(ctx, Forms, "GET", "forms/"+esc(id)+"/responses", qs("pageSize", itoa(max), "pageToken", page), nil, p)
	if p.Responses == nil {
		p.Responses = []FormResponse{}
	}
	return p, err
}

// CreateForm은 제목만 있는 새 설문지를 만든다(구글은 만들 때 제목·문서 이름만 받는다).
func (c *Client) CreateForm(ctx context.Context, title, documentTitle string) (*Form, error) {
	info := map[string]any{"title": title}
	if documentTitle != "" {
		info["documentTitle"] = documentTitle
	}
	f := &Form{}
	return f, c.call(ctx, Forms, "POST", "forms", nil, map[string]any{"info": info}, f)
}

// SetFormDescription은 설문지 설명을 바꾼다.
func (c *Client) SetFormDescription(ctx context.Context, id, description string) error {
	body := map[string]any{"requests": []any{map[string]any{"updateFormInfo": map[string]any{
		"info": map[string]any{"description": description}, "updateMask": "description",
	}}}}
	return c.call(ctx, Forms, "POST", "forms/"+esc(id)+":batchUpdate", nil, body, nil)
}
