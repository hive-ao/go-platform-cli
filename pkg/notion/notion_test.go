// @author Seok Kyun. Choi.
// @since 2026-12-10
package notion

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const id1 = "11111111-2222-3333-4444-555555555555"

type seen struct {
	Method, Path, Query string
	Header              http.Header
	Body                map[string]any
}

// server는 요청을 기록하고 고정 응답을 돌려주는 가짜 Notion 서버다.
func server(t *testing.T, status int, resp string) (*Client, *seen) {
	t.Helper()
	s := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Method, s.Path, s.Query, s.Header = r.Method, r.URL.Path, r.URL.RawQuery, r.Header
		b, _ := io.ReadAll(r.Body)
		s.Body = nil
		if len(b) > 0 {
			_ = json.Unmarshal(b, &s.Body)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)
	c, err := New(Options{BaseURL: srv.URL, Token: "secret_tok"})
	if err != nil {
		t.Fatal(err)
	}
	return c, s
}

func TestNewRequiresToken(t *testing.T) {
	if _, err := New(Options{}); !errors.Is(err, ErrTokenRequired) {
		t.Errorf("err = %v", err)
	}
	if _, err := New(Options{Token: "x", BaseURL: "nope"}); err == nil {
		t.Error("bad base url accepted")
	}
}

func TestHeadersAndSearch(t *testing.T) {
	c, s := server(t, 200, `{"object":"list","results":[{"object":"page","id":"p1"}],"has_more":false}`)
	l, err := c.Search(t.Context(), SearchOptions{Query: "회의", Object: "page", Sort: "descending", Page: Page{Size: 5}})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Results) != 1 {
		t.Errorf("results = %d", len(l.Results))
	}
	if s.Method != "POST" || s.Path != "/v1/search" {
		t.Errorf("%s %s", s.Method, s.Path)
	}
	if s.Header.Get("Authorization") != "Bearer secret_tok" || s.Header.Get("Notion-Version") != DefaultVersion {
		t.Errorf("headers = %v", s.Header)
	}
	if s.Body["query"] != "회의" || s.Body["page_size"] != float64(5) {
		t.Errorf("body = %v", s.Body)
	}
	f := s.Body["filter"].(map[string]any)
	if f["property"] != "object" || f["value"] != "page" {
		t.Errorf("filter = %v", f)
	}
	if _, err := c.Search(t.Context(), SearchOptions{Object: "block"}); err == nil {
		t.Error("bad object accepted")
	}
}

func TestPages(t *testing.T) {
	c, s := server(t, 200, `{"object":"page","id":"`+id1+`"}`)
	ctx := t.Context()
	if _, err := c.GetPage(ctx, id1); err != nil || s.Method != "GET" || s.Path != "/v1/pages/"+id1 {
		t.Errorf("GetPage: %v %s %s", err, s.Method, s.Path)
	}
	if _, err := c.GetPageProperty(ctx, id1, "title", Page{Size: 10}); err != nil || s.Path != "/v1/pages/"+id1+"/properties/title" || s.Query != "page_size=10" {
		t.Errorf("GetPageProperty: %v %s ?%s", err, s.Path, s.Query)
	}
	if _, err := c.CreatePage(ctx, map[string]any{"parent": map[string]any{"page_id": id1}}); err != nil || s.Method != "POST" || s.Path != "/v1/pages" {
		t.Errorf("CreatePage: %v %s %s", err, s.Method, s.Path)
	}
	if _, err := c.UpdatePage(ctx, id1, map[string]any{"archived": true}); err != nil || s.Method != "PATCH" || s.Body["archived"] != true {
		t.Errorf("UpdatePage: %v %s %v", err, s.Method, s.Body)
	}
	for _, bad := range []string{"", "../users", "a/b", "x y"} {
		if _, err := c.GetPage(ctx, bad); err == nil {
			t.Errorf("id %q accepted", bad)
		}
	}
}

func TestBlocks(t *testing.T) {
	c, s := server(t, 200, `{"object":"list","results":[],"has_more":false}`)
	ctx := t.Context()
	if _, err := c.ListBlockChildren(ctx, id1, Page{Cursor: "cur", Size: 20}); err != nil || s.Path != "/v1/blocks/"+id1+"/children" || s.Query != "page_size=20&start_cursor=cur" {
		t.Errorf("children: %v %s ?%s", err, s.Path, s.Query)
	}
	blk := json.RawMessage(`{"object":"block","type":"paragraph","paragraph":{"rich_text":[]}}`)
	if _, err := c.AppendBlockChildren(ctx, id1, []json.RawMessage{blk}, "after-id"); err != nil || s.Method != "PATCH" || s.Body["after"] != "after-id" {
		t.Errorf("append: %v %s %v", err, s.Method, s.Body)
	}
	if _, err := c.AppendBlockChildren(ctx, id1, nil, ""); err == nil {
		t.Error("empty append accepted")
	}
	if _, err := c.UpdateBlock(ctx, id1, map[string]any{"archived": true}); err != nil || s.Path != "/v1/blocks/"+id1 {
		t.Errorf("update: %v %s", err, s.Path)
	}
	if _, err := c.GetBlock(ctx, id1); err != nil || s.Method != "GET" {
		t.Errorf("get: %v", err)
	}
}

func TestDatabases(t *testing.T) {
	c, s := server(t, 200, `{"object":"list","results":[{"object":"page","id":"r1"}],"has_more":true,"next_cursor":"n1"}`)
	ctx := t.Context()
	l, err := c.QueryDatabase(ctx, id1, QueryOptions{
		Filter: json.RawMessage(`{"property":"Done","checkbox":{"equals":true}}`),
		Sorts:  json.RawMessage(`[{"timestamp":"created_time","direction":"ascending"}]`),
		Page:   Page{Size: 3},
	})
	if err != nil || !l.HasMore || l.NextCursor != "n1" {
		t.Fatalf("query: %v %+v", err, l)
	}
	if s.Path != "/v1/databases/"+id1+"/query" || s.Body["filter"] == nil || s.Body["sorts"] == nil || s.Body["page_size"] != float64(3) {
		t.Errorf("query req: %s %v", s.Path, s.Body)
	}
	if _, err := c.GetDatabase(ctx, id1); err != nil || s.Path != "/v1/databases/"+id1 {
		t.Errorf("get: %v", err)
	}
	if _, err := c.CreateDatabase(ctx, map[string]any{"title": "x"}); err != nil || s.Method != "POST" || s.Path != "/v1/databases" {
		t.Errorf("create: %v", err)
	}
	if _, err := c.UpdateDatabase(ctx, id1, map[string]any{"title": "y"}); err != nil || s.Method != "PATCH" {
		t.Errorf("update: %v", err)
	}
}

func TestCommentsAndUsers(t *testing.T) {
	c, s := server(t, 200, `{"object":"list","results":[],"has_more":false}`)
	ctx := t.Context()
	if _, err := c.ListComments(ctx, id1, Page{}); err != nil || s.Path != "/v1/comments" || s.Query != "block_id="+id1 {
		t.Errorf("list: %v %s ?%s", err, s.Path, s.Query)
	}
	rt := []json.RawMessage{json.RawMessage(`{"type":"text","text":{"content":"hi"}}`)}
	if _, err := c.CreateComment(ctx, id1, "", rt); err != nil || s.Method != "POST" || s.Body["parent"] == nil {
		t.Errorf("create page: %v %v", err, s.Body)
	}
	if _, err := c.CreateComment(ctx, "", id1, rt); err != nil || s.Body["discussion_id"] != id1 {
		t.Errorf("create discussion: %v %v", err, s.Body)
	}
	if _, err := c.CreateComment(ctx, id1, id1, rt); err == nil {
		t.Error("both parents accepted")
	}
	if _, err := c.CreateComment(ctx, id1, "", nil); err == nil {
		t.Error("empty comment accepted")
	}
	if _, err := c.ListUsers(ctx, Page{}); err != nil || s.Path != "/v1/users" {
		t.Errorf("users: %v", err)
	}
	if _, err := c.GetUser(ctx, id1); err != nil || s.Path != "/v1/users/"+id1 {
		t.Errorf("user: %v", err)
	}
	if _, err := c.Me(ctx); err != nil || s.Path != "/v1/users/me" {
		t.Errorf("me: %v", err)
	}
}

func TestAPIError(t *testing.T) {
	c, _ := server(t, 404, `{"object":"error","status":404,"code":"object_not_found","message":"Could not find page"}`)
	_, err := c.GetPage(t.Context(), id1)
	var ae *APIError
	if !errors.As(err, &ae) || ae.StatusCode != 404 || ae.Code != "object_not_found" || !strings.Contains(ae.Error(), "Could not find page") {
		t.Errorf("err = %#v", err)
	}
	c, _ = server(t, 502, `<html>bad gateway</html>`)
	_, err = c.Me(t.Context())
	if !errors.As(err, &ae) || ae.StatusCode != 502 || ae.Code != "" || !strings.Contains(ae.Message, "bad gateway") {
		t.Errorf("err = %#v", err)
	}
}

func TestDoRefusesDelete(t *testing.T) {
	c, s := server(t, 200, `{}`)
	if _, err := c.Do(t.Context(), "delete", "v1/blocks/"+id1, nil, nil); err == nil || s.Method != "" {
		t.Errorf("DELETE sent: err=%v method=%q", err, s.Method)
	}
}

func TestCollect(t *testing.T) {
	pages := map[string]*List{
		"":  {Results: []json.RawMessage{json.RawMessage(`1`), json.RawMessage(`2`)}, HasMore: true, NextCursor: "a"},
		"a": {Results: []json.RawMessage{json.RawMessage(`3`), json.RawMessage(`4`)}, HasMore: true, NextCursor: "b"},
		"b": {Results: []json.RawMessage{json.RawMessage(`5`)}},
	}
	fetch := func(p Page) (*List, error) { return pages[p.Cursor], nil }
	all, err := Collect(0, fetch)
	if err != nil || len(all.Results) != 5 || all.HasMore {
		t.Fatalf("all: %v %+v", err, all)
	}
	part, err := Collect(3, fetch)
	if err != nil || len(part.Results) != 3 || !part.HasMore || part.NextCursor != "" {
		t.Fatalf("limit 3: %v %+v", err, part)
	}
	exact, err := Collect(4, fetch)
	if err != nil || len(exact.Results) != 4 || !exact.HasMore || exact.NextCursor != "b" {
		t.Fatalf("limit 4: %v %+v", err, exact)
	}
}

func TestSummarize(t *testing.T) {
	cases := map[string]struct{ raw, title, typ string }{
		"page":     {`{"object":"page","id":"p","url":"u","properties":{"Name":{"type":"title","title":[{"plain_text":"A"},{"plain_text":"B"}]},"Tag":{"type":"select"}}}`, "AB", ""},
		"database": {`{"object":"database","id":"d","title":[{"plain_text":"DB"}]}`, "DB", ""},
		"block":    {`{"object":"block","id":"b","type":"paragraph","paragraph":{"rich_text":[{"plain_text":"hello"}]}}`, "hello", "paragraph"},
		"user":     {`{"object":"user","id":"u","name":"Kim","type":"person"}`, "Kim", "person"},
		"comment":  {`{"object":"comment","id":"c","rich_text":[{"plain_text":"cm"}]}`, "cm", ""},
	}
	for name, c := range cases {
		s := Summarize(json.RawMessage(c.raw))
		if s.Title != c.title || s.Type != c.typ || s.ID == "" {
			t.Errorf("%s: %+v", name, s)
		}
	}
	if s := Summarize(json.RawMessage(`not json`)); s.ID != "" {
		t.Errorf("bad json: %+v", s)
	}
}

func TestContextCancel(t *testing.T) {
	c, _ := server(t, 200, `{}`)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.Me(ctx); err == nil {
		t.Error("canceled ctx succeeded")
	}
}
