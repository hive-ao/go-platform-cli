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

// CreateWikiPage creates a new wiki page and returns its page ID.
// parentPageID may be empty to create a root-level page.
func (c *Client) CreateWikiPage(wikiID, parentPageID, subject, body string) (string, error) {
	payload := map[string]any{
		"subject": subject,
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  body,
		},
	}
	if parentPageID != "" {
		payload["parentPageId"] = parentPageID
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
