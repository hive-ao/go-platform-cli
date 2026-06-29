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

// FetchWikiIDByProjectCode returns the wiki ID for the given project code.
func (c *Client) FetchWikiIDByProjectCode(code string) (string, error) {
	p, err := c.findProject(code)
	if err != nil {
		return "", err
	}
	if p.WikiID == "" {
		return "", fmt.Errorf("project %q has no wiki", code)
	}
	return p.WikiID, nil
}

// fetchWikiHomePageID returns the home page ID of the given wiki.
// Dooray requires parentPageId even for root-level pages; the home page ID is used in that case.
func (c *Client) fetchWikiHomePageID(wikiID string) (string, error) {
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
		homePageID, err := c.fetchWikiHomePageID(wikiID)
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
