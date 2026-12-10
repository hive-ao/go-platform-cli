// @author Seok Kyun. Choi.
// @since 2026-12-10
package msgraph

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// ListNotebooks lists the user's notebooks.
func (c *Client) ListNotebooks(ctx context.Context, limit int) ([]Object, error) {
	return c.List(ctx, "me/onenote/notebooks", nil, limit)
}

// CreateNotebook makes a notebook.
func (c *Client) CreateNotebook(ctx context.Context, name string) (Object, error) {
	if name == "" {
		return nil, errors.New("전자 필기장 이름이 필요합니다")
	}
	return c.post(ctx, "me/onenote/notebooks", Object{"displayName": name})
}

// ListSections lists the sections of a notebook, or of all notebooks when
// notebookID is empty.
func (c *Client) ListSections(ctx context.Context, notebookID string, limit int) ([]Object, error) {
	path := "me/onenote/sections"
	if notebookID != "" {
		path = "me/onenote/notebooks/" + esc(notebookID) + "/sections"
	}
	return c.List(ctx, path, nil, limit)
}

// CreateSection makes a section in a notebook.
func (c *Client) CreateSection(ctx context.Context, notebookID, name string) (Object, error) {
	if name == "" {
		return nil, errors.New("섹션 이름이 필요합니다")
	}
	return c.post(ctx, "me/onenote/notebooks/"+esc(notebookID)+"/sections", Object{"displayName": name})
}

// ListPages lists the pages of a section, or of all sections when sectionID
// is empty, newest first.
func (c *Client) ListPages(ctx context.Context, sectionID string, limit int) ([]Object, error) {
	path := "me/onenote/pages"
	if sectionID != "" {
		path = "me/onenote/sections/" + esc(sectionID) + "/pages"
	}
	return c.List(ctx, path, url.Values{"$orderby": {"createdDateTime desc"}}, limit)
}

// GetPage reads a page's metadata.
func (c *Client) GetPage(ctx context.Context, id string) (Object, error) {
	return c.get(ctx, "me/onenote/pages/"+esc(id), nil)
}

// GetPageContent returns the page body as HTML.
func (c *Client) GetPageContent(ctx context.Context, id string) (string, error) {
	resp, err := c.Do(ctx, Call{Path: "me/onenote/pages/" + esc(id) + "/content", Header: http.Header{"Accept": {"text/html"}}})
	if err != nil {
		return "", err
	}
	return string(resp.Body), nil
}

// CreatePage adds a page to a section. bodyHTML is the HTML inside <body>.
func (c *Client) CreatePage(ctx context.Context, sectionID, title, bodyHTML string) (Object, error) {
	if title == "" {
		return nil, errors.New("페이지 제목이 필요합니다")
	}
	doc := fmt.Sprintf("<!DOCTYPE html><html><head><title>%s</title></head><body>%s</body></html>", htmlEscape(title), bodyHTML)
	return c.JSON(ctx, Call{Method: http.MethodPost, Path: "me/onenote/sections/" + esc(sectionID) + "/pages",
		Body: []byte(doc), ContentType: "text/html"})
}

// AppendToPage adds HTML at the end of a page's body (existing content is kept).
func (c *Client) AppendToPage(ctx context.Context, id, html string) error {
	_, err := c.JSON(ctx, Call{Method: http.MethodPatch, Path: "me/onenote/pages/" + esc(id) + "/content",
		Body: mustJSON([]Object{{"target": "body", "action": "append", "content": html}})})
	return err
}
