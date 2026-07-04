// @author Seok Kyun. Choi.
// @since 2026-07-04
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// WikiComment represents a Dooray wiki page comment.
type WikiComment struct {
	ID        string
	CreatedAt string
	Creator   string // "member:<organizationMemberId> (<name>)"
	Content   string
}

type wikiCommentCreator struct {
	Type   string `json:"type"`
	Member *struct {
		OrganizationMemberID string `json:"organizationMemberId"`
		Name                 string `json:"name"`
	} `json:"member"`
}

func (c wikiCommentCreator) describe() string {
	if c.Member == nil {
		return ""
	}
	if c.Member.Name != "" {
		return "member:" + c.Member.OrganizationMemberID + " (" + c.Member.Name + ")"
	}
	return "member:" + c.Member.OrganizationMemberID
}

func (c *Client) wikiCommentBase(wikiID, pageID string) string {
	return c.host + "/wiki/v1/wikis/" + wikiID + "/pages/" + pageID + "/comments"
}

// ListWikiComments lists comments on a wiki page, newest first (Dooray's
// own default order for this endpoint).
func (c *Client) ListWikiComments(wikiID, pageID string, page, size int) ([]WikiComment, int, error) {
	if size <= 0 {
		size = 20
	}
	u := fmt.Sprintf("%s?page=%d&size=%d", c.wikiCommentBase(wikiID, pageID), page, size)
	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("list wiki comments: %w", err)
	}
	var resp struct {
		TotalCount int `json:"totalCount"`
		Result     []struct {
			ID        string             `json:"id"`
			CreatedAt string             `json:"createdAt"`
			Creator   wikiCommentCreator `json:"creator"`
			Body      struct {
				Content string `json:"content"`
			} `json:"body"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse wiki comments: %w", err)
	}
	comments := make([]WikiComment, len(resp.Result))
	for i, r := range resp.Result {
		comments[i] = WikiComment{ID: r.ID, CreatedAt: r.CreatedAt, Creator: r.Creator.describe(), Content: r.Body.Content}
	}
	return comments, resp.TotalCount, nil
}

// GetWikiComment retrieves one wiki comment's detail.
func (c *Client) GetWikiComment(wikiID, pageID, commentID string) (*WikiComment, error) {
	u := c.wikiCommentBase(wikiID, pageID) + "/" + commentID
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get wiki comment: %w", err)
	}
	var resp struct {
		Result struct {
			ID        string             `json:"id"`
			CreatedAt string             `json:"createdAt"`
			Creator   wikiCommentCreator `json:"creator"`
			Body      struct {
				Content string `json:"content"`
			} `json:"body"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse wiki comment: %w", err)
	}
	r := resp.Result
	return &WikiComment{ID: r.ID, CreatedAt: r.CreatedAt, Creator: r.Creator.describe(), Content: r.Body.Content}, nil
}

// CreateWikiComment creates a comment on a wiki page and returns its ID.
func (c *Client) CreateWikiComment(wikiID, pageID, content string) (string, error) {
	payload := map[string]any{
		"body": map[string]string{"content": content},
	}
	data, err := c.postJSON(c.wikiCommentBase(wikiID, pageID), payload)
	if err != nil {
		return "", fmt.Errorf("create wiki comment: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create wiki comment response: %w", err)
	}
	return resp.Result.ID, nil
}

// UpdateWikiComment updates a wiki comment's content.
func (c *Client) UpdateWikiComment(wikiID, pageID, commentID, content string) error {
	payload := map[string]any{
		"body": map[string]string{"content": content},
	}
	u := c.wikiCommentBase(wikiID, pageID) + "/" + commentID
	_, err := c.sendJSON(http.MethodPut, u, payload)
	if err != nil {
		return fmt.Errorf("update wiki comment: %w", err)
	}
	return nil
}

// DeleteWikiComment permanently deletes a wiki comment. Dooray has no
// undo/trash for this operation.
func (c *Client) DeleteWikiComment(wikiID, pageID, commentID string) error {
	u := c.wikiCommentBase(wikiID, pageID) + "/" + commentID
	_, err := c.delete(u)
	if err != nil {
		return fmt.Errorf("delete wiki comment: %w", err)
	}
	return nil
}
