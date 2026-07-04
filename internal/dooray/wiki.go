// @author Seok Kyun. Choi.
// @since 2026-06-29
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// WikiPage represents a Dooray wiki page result.
type WikiPage struct {
	ID     string
	WikiID string
}

// FetchWikiHomePageID returns the home page ID of the given wiki.
// Dooray requires parentPageId even for root-level pages; the home page ID is used in that case.
// This is a separate, full paginated scan of GET /wiki/v1/wikis — callers
// that resolve the same wiki repeatedly should prefer
// cliutil.ResolveWikiHomePage, which caches this lookup.
func (c *Client) FetchWikiHomePageID(wikiID string) (string, error) {
	const size = 100
	for page := 0; ; page++ {
		u := fmt.Sprintf("%s/wiki/v1/wikis?page=%d&size=%d", c.host, page, size)
		data, err := c.get(u)
		if err != nil {
			return "", fmt.Errorf("fetch wikis: %w", err)
		}
		var resp struct {
			TotalCount int `json:"totalCount"`
			Result     []struct {
				ID   string `json:"id"`
				Home struct {
					PageID string `json:"pageId"`
				} `json:"home"`
			} `json:"result"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return "", fmt.Errorf("parse wikis: %w", err)
		}
		for _, w := range resp.Result {
			if w.ID == wikiID {
				return w.Home.PageID, nil
			}
		}
		if len(resp.Result) == 0 || (page+1)*size >= resp.TotalCount {
			break
		}
	}
	return "", fmt.Errorf("wiki %q not found in accessible wikis", wikiID)
}

// CreateWikiPage creates a new wiki page and returns its page ID.
// If parentPageID is empty, the wiki's home page is used as parent (required by Dooray API).
func (c *Client) CreateWikiPage(wikiID, parentPageID, subject, body string) (string, error) {
	if parentPageID == "" {
		homePageID, err := c.FetchWikiHomePageID(wikiID)
		if err != nil {
			return "", fmt.Errorf("fetch wiki home page: %w", err)
		}
		parentPageID = homePageID
	}
	payload := map[string]any{
		"subject":      subject,
		"parentPageId": parentPageID,
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  body,
		},
	}
	data, err := c.postJSON(c.host+"/wiki/v1/wikis/"+wikiID+"/pages", payload)
	if err != nil {
		return "", fmt.Errorf("create wiki page: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create wiki page response: %w", err)
	}
	return resp.Result.ID, nil
}

// UpdateWikiPage updates the subject and body of an existing wiki page.
func (c *Client) UpdateWikiPage(wikiID, pageID, subject, body string) error {
	payload := map[string]any{
		"subject": subject,
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  body,
		},
	}
	u := c.host + "/wiki/v1/wikis/" + wikiID + "/pages/" + pageID
	_, err := c.sendJSON(http.MethodPut, u, payload)
	if err != nil {
		return fmt.Errorf("update wiki page: %w", err)
	}
	return nil
}

// WikiPageSummary represents one sibling page as returned by ListWikiPages.
type WikiPageSummary struct {
	ID           string
	ParentPageID string
	Subject      string
	Root         bool
}

// ListWikiPages lists the pages at one depth (siblings) under parentPageID.
// An empty parentPageID lists the top-level (root) pages.
func (c *Client) ListWikiPages(wikiID, parentPageID string) ([]WikiPageSummary, error) {
	u := c.host + "/wiki/v1/wikis/" + wikiID + "/pages"
	if parentPageID != "" {
		u += "?parentPageId=" + parentPageID
	}
	data, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("list wiki pages: %w", err)
	}
	var resp struct {
		Result []struct {
			ID           string `json:"id"`
			ParentPageID string `json:"parentPageId"`
			Subject      string `json:"subject"`
			Root         bool   `json:"root"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse wiki pages: %w", err)
	}
	pages := make([]WikiPageSummary, len(resp.Result))
	for i, r := range resp.Result {
		pages[i] = WikiPageSummary{ID: r.ID, ParentPageID: r.ParentPageID, Subject: r.Subject, Root: r.Root}
	}
	return pages, nil
}

// WikiPageDetail represents a wiki page's full detail, including body.
type WikiPageDetail struct {
	ID           string
	WikiID       string
	ParentPageID string
	Subject      string
	Body         string
	Root         bool
}

// GetWikiPage retrieves a page's detail by page ID alone — Dooray exposes
// this as a standalone lookup that needs no wiki ID, unlike every other
// wiki page operation.
func (c *Client) GetWikiPage(pageID string) (*WikiPageDetail, error) {
	u := c.host + "/wiki/v1/pages/" + pageID
	data, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get wiki page: %w", err)
	}
	var resp struct {
		Result struct {
			ID           string `json:"id"`
			WikiID       string `json:"wikiId"`
			ParentPageID string `json:"parentPageId"`
			Subject      string `json:"subject"`
			Root         bool   `json:"root"`
			Body         struct {
				Content string `json:"content"`
			} `json:"body"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse wiki page: %w", err)
	}
	r := resp.Result
	return &WikiPageDetail{ID: r.ID, WikiID: r.WikiID, ParentPageID: r.ParentPageID, Subject: r.Subject, Body: r.Body.Content, Root: r.Root}, nil
}

// DeleteWikiPage permanently deletes a wiki page. Dooray has no undo/trash
// for this operation.
func (c *Client) DeleteWikiPage(wikiID, pageID string) error {
	u := c.host + "/wiki/v1/wikis/" + wikiID + "/pages/" + pageID
	_, err := c.delete(u)
	if err != nil {
		return fmt.Errorf("delete wiki page: %w", err)
	}
	return nil
}
