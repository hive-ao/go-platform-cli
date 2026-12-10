// @author Seok Kyun. Choi.
// @since 2026-12-10
package notion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// idPath는 id를 경로 마디 하나로 만든다. 노션 ID는 UUID(하이픈 유무 무관)이므로 그 밖의 문자는 거절한다.
func idPath(kind, id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", fmt.Errorf("notion: %s ID가 비었습니다", kind)
	}
	for _, r := range id {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F' || r == '-') {
			return "", fmt.Errorf("notion: %s ID가 올바르지 않습니다: %q", kind, id)
		}
	}
	return id, nil
}

// SearchOptions는 Search의 입력이다.
type SearchOptions struct {
	// Query는 제목에 포함된 글(비우면 접근 가능한 전부).
	Query string
	// Object는 "page" 또는 "database"(비우면 둘 다).
	Object string
	// Sort는 최근 수정 시각 정렬: "ascending"·"descending"(비우면 서버 기본).
	Sort string
	Page Page
}

// Search는 통합에 공유된 페이지·데이터베이스를 제목으로 검색한다.
func (c *Client) Search(ctx context.Context, o SearchOptions) (*List, error) {
	body := map[string]any{}
	if o.Query != "" {
		body["query"] = o.Query
	}
	if o.Object != "" {
		if o.Object != "page" && o.Object != "database" {
			return nil, fmt.Errorf("notion: object는 page 또는 database여야 합니다: %q", o.Object)
		}
		body["filter"] = map[string]any{"property": "object", "value": o.Object}
	}
	if o.Sort != "" {
		if o.Sort != "ascending" && o.Sort != "descending" {
			return nil, fmt.Errorf("notion: sort는 ascending 또는 descending이어야 합니다: %q", o.Sort)
		}
		body["sort"] = map[string]any{"direction": o.Sort, "timestamp": "last_edited_time"}
	}
	o.Page.apply(body)
	return decodeList(c.call(ctx, "POST", "v1/search", nil, body))
}

// GetPage는 페이지(속성 포함)를 읽는다.
func (c *Client) GetPage(ctx context.Context, id string) (json.RawMessage, error) {
	id, err := idPath("페이지", id)
	if err != nil {
		return nil, err
	}
	return c.call(ctx, "GET", "v1/pages/"+id, nil, nil)
}

// GetPageProperty는 페이지 속성 하나를 읽는다(관계·롤업 등 25개를 넘는 값은 목록으로 온다).
func (c *Client) GetPageProperty(ctx context.Context, pageID, propertyID string, p Page) (json.RawMessage, error) {
	id, err := idPath("페이지", pageID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(propertyID) == "" {
		return nil, fmt.Errorf("notion: 속성 ID가 비었습니다")
	}
	return c.call(ctx, "GET", "v1/pages/"+id+"/properties/"+url.PathEscape(propertyID), p.query(), nil)
}

// CreatePage는 페이지(또는 데이터베이스 행)를 만든다. body는 parent·properties·children 등 API 본문이다.
func (c *Client) CreatePage(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	return c.call(ctx, "POST", "v1/pages", nil, body)
}

// UpdatePage는 페이지 속성·아이콘·커버·archived를 고친다. body는 API 본문(properties 등)이다.
func (c *Client) UpdatePage(ctx context.Context, id string, body map[string]any) (json.RawMessage, error) {
	id, err := idPath("페이지", id)
	if err != nil {
		return nil, err
	}
	return c.call(ctx, "PATCH", "v1/pages/"+id, nil, body)
}

// GetBlock은 블록 하나를 읽는다. 페이지 ID도 블록 ID로 쓸 수 있다.
func (c *Client) GetBlock(ctx context.Context, id string) (json.RawMessage, error) {
	id, err := idPath("블록", id)
	if err != nil {
		return nil, err
	}
	return c.call(ctx, "GET", "v1/blocks/"+id, nil, nil)
}

// ListBlockChildren은 블록(또는 페이지)의 자식 블록을 읽는다.
func (c *Client) ListBlockChildren(ctx context.Context, id string, p Page) (*List, error) {
	id, err := idPath("블록", id)
	if err != nil {
		return nil, err
	}
	return decodeList(c.call(ctx, "GET", "v1/blocks/"+id+"/children", p.query(), nil))
}

// AppendBlockChildren은 블록(또는 페이지) 끝에 자식 블록을 덧붙인다. after가 있으면 그 블록 뒤에 넣는다.
func (c *Client) AppendBlockChildren(ctx context.Context, id string, children []json.RawMessage, after string) (*List, error) {
	id, err := idPath("블록", id)
	if err != nil {
		return nil, err
	}
	if len(children) == 0 {
		return nil, fmt.Errorf("notion: 덧붙일 블록이 없습니다")
	}
	body := map[string]any{"children": children}
	if after != "" {
		body["after"] = after
	}
	return decodeList(c.call(ctx, "PATCH", "v1/blocks/"+id+"/children", nil, body))
}

// UpdateBlock은 블록 내용(타입별 키)이나 archived를 고친다. body는 API 본문이다.
func (c *Client) UpdateBlock(ctx context.Context, id string, body map[string]any) (json.RawMessage, error) {
	id, err := idPath("블록", id)
	if err != nil {
		return nil, err
	}
	return c.call(ctx, "PATCH", "v1/blocks/"+id, nil, body)
}

// GetDatabase는 데이터베이스(속성 스키마 포함)를 읽는다.
func (c *Client) GetDatabase(ctx context.Context, id string) (json.RawMessage, error) {
	id, err := idPath("데이터베이스", id)
	if err != nil {
		return nil, err
	}
	return c.call(ctx, "GET", "v1/databases/"+id, nil, nil)
}

// QueryOptions는 QueryDatabase의 입력이다. Filter·Sorts는 API가 받는 JSON 그대로다.
type QueryOptions struct {
	Filter json.RawMessage
	Sorts  json.RawMessage
	Page   Page
}

// QueryDatabase는 데이터베이스의 행(페이지)을 조건·정렬로 읽는다.
func (c *Client) QueryDatabase(ctx context.Context, id string, o QueryOptions) (*List, error) {
	id, err := idPath("데이터베이스", id)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if len(o.Filter) > 0 {
		body["filter"] = o.Filter
	}
	if len(o.Sorts) > 0 {
		body["sorts"] = o.Sorts
	}
	o.Page.apply(body)
	return decodeList(c.call(ctx, "POST", "v1/databases/"+id+"/query", nil, body))
}

// CreateDatabase는 페이지 아래에 데이터베이스를 만든다. body는 parent·title·properties다.
func (c *Client) CreateDatabase(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	return c.call(ctx, "POST", "v1/databases", nil, body)
}

// UpdateDatabase는 데이터베이스 제목·설명·속성 스키마·archived를 고친다.
func (c *Client) UpdateDatabase(ctx context.Context, id string, body map[string]any) (json.RawMessage, error) {
	id, err := idPath("데이터베이스", id)
	if err != nil {
		return nil, err
	}
	return c.call(ctx, "PATCH", "v1/databases/"+id, nil, body)
}

// ListComments는 페이지 또는 블록의 열린 댓글을 읽는다.
func (c *Client) ListComments(ctx context.Context, blockID string, p Page) (*List, error) {
	id, err := idPath("블록", blockID)
	if err != nil {
		return nil, err
	}
	q := p.query()
	q.Set("block_id", id)
	return decodeList(c.call(ctx, "GET", "v1/comments", q, nil))
}

// CreateComment는 페이지(pageID) 또는 기존 토론(discussionID)에 댓글을 단다. 둘 중 하나만 준다.
func (c *Client) CreateComment(ctx context.Context, pageID, discussionID string, richText []json.RawMessage) (json.RawMessage, error) {
	if (pageID == "") == (discussionID == "") {
		return nil, fmt.Errorf("notion: 페이지 ID와 토론 ID 중 하나만 주어야 합니다")
	}
	if len(richText) == 0 {
		return nil, fmt.Errorf("notion: 댓글 내용이 비었습니다")
	}
	body := map[string]any{"rich_text": richText}
	if pageID != "" {
		id, err := idPath("페이지", pageID)
		if err != nil {
			return nil, err
		}
		body["parent"] = map[string]any{"page_id": id}
	} else {
		id, err := idPath("토론", discussionID)
		if err != nil {
			return nil, err
		}
		body["discussion_id"] = id
	}
	return c.call(ctx, "POST", "v1/comments", nil, body)
}

// ListUsers는 워크스페이스 사용자(사람·봇)를 읽는다.
func (c *Client) ListUsers(ctx context.Context, p Page) (*List, error) {
	return decodeList(c.call(ctx, "GET", "v1/users", p.query(), nil))
}

// GetUser는 사용자 한 명을 읽는다.
func (c *Client) GetUser(ctx context.Context, id string) (json.RawMessage, error) {
	id, err := idPath("사용자", id)
	if err != nil {
		return nil, err
	}
	return c.call(ctx, "GET", "v1/users/"+id, nil, nil)
}

// Me는 토큰의 봇 사용자와 워크스페이스를 읽는다. 로그인 확인에 쓴다.
func (c *Client) Me(ctx context.Context) (json.RawMessage, error) {
	return c.call(ctx, "GET", "v1/users/me", nil, nil)
}

// Raw는 임의의 경로를 부른다(범용 api 명령용). 반환은 응답 본문 그대로다.
func (c *Client) Raw(ctx context.Context, method, path string, query url.Values, body []byte) (*Response, error) {
	return c.Do(ctx, method, path, query, body)
}

// Summary는 객체 종류와 상관없이 표에 보이는 요약이다.
type Summary struct {
	Object     string `json:"object"`
	ID         string `json:"id"`
	Type       string `json:"type,omitempty"`
	Title      string `json:"title,omitempty"`
	URL        string `json:"url,omitempty"`
	Archived   bool   `json:"archived,omitempty"`
	LastEdited string `json:"last_edited_time,omitempty"`
}

type richText struct {
	PlainText string `json:"plain_text"`
}

func joinPlain(rts []richText) string {
	var sb strings.Builder
	for _, r := range rts {
		sb.WriteString(r.PlainText)
	}
	return sb.String()
}

// Summarize는 페이지·데이터베이스·블록·사용자·댓글 객체에서 제목 등을 뽑는다. 해석할 수 없으면 빈 요약을 준다.
func Summarize(raw json.RawMessage) Summary {
	var o struct {
		Object     string                     `json:"object"`
		ID         string                     `json:"id"`
		Type       string                     `json:"type"`
		URL        string                     `json:"url"`
		Archived   bool                       `json:"archived"`
		LastEdited string                     `json:"last_edited_time"`
		Name       string                     `json:"name"`
		Title      json.RawMessage            `json:"title"`
		Properties map[string]json.RawMessage `json:"properties"`
		RichText   []richText                 `json:"rich_text"`
	}
	if json.Unmarshal(raw, &o) != nil {
		return Summary{}
	}
	s := Summary{Object: o.Object, ID: o.ID, Type: o.Type, URL: o.URL, Archived: o.Archived, LastEdited: o.LastEdited}
	switch {
	case o.Name != "":
		s.Title = o.Name
	case len(o.RichText) > 0:
		s.Title = joinPlain(o.RichText)
	case len(o.Title) > 0:
		var rts []richText
		if json.Unmarshal(o.Title, &rts) == nil {
			s.Title = joinPlain(rts)
		}
	}
	if s.Title == "" {
		for _, p := range o.Properties {
			var pr struct {
				Type  string     `json:"type"`
				Title []richText `json:"title"`
			}
			if json.Unmarshal(p, &pr) == nil && pr.Type == "title" {
				s.Title = joinPlain(pr.Title)
				break
			}
		}
	}
	if s.Title == "" && o.Type != "" {
		// 블록: 타입 이름 아래에 rich_text가 있다.
		var blk map[string]json.RawMessage
		if json.Unmarshal(raw, &blk) == nil {
			var inner struct {
				RichText []richText `json:"rich_text"`
				Title    string     `json:"title"`
				Caption  []richText `json:"caption"`
			}
			if json.Unmarshal(blk[o.Type], &inner) == nil {
				switch {
				case len(inner.RichText) > 0:
					s.Title = joinPlain(inner.RichText)
				case inner.Title != "":
					s.Title = inner.Title
				}
			}
		}
	}
	return s
}
