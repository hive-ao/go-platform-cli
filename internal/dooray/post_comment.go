// @author Seok Kyun. Choi.
// @since 2026-07-04
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// PostComment represents a Dooray post comment (log entry).
type PostComment struct {
	ID        string
	Type      string // comment | event
	CreatedAt string
	Creator   string // "member:<organizationMemberId>" or "emailUser:<emailAddress>"
	Content   string
}

type postCommentCreator struct {
	Type   string `json:"type"`
	Member *struct {
		OrganizationMemberID string `json:"organizationMemberId"`
	} `json:"member"`
	EmailUser *struct {
		EmailAddress string `json:"emailAddress"`
		Name         string `json:"name"`
	} `json:"emailUser"`
}

func (c postCommentCreator) describe() string {
	switch {
	case c.Member != nil:
		return "member:" + c.Member.OrganizationMemberID
	case c.EmailUser != nil:
		return "emailUser:" + c.EmailUser.EmailAddress
	default:
		return ""
	}
}

func (c *Client) postCommentBase(projectID, postID string) string {
	return c.projectBase(projectID) + "/posts/" + postID + "/logs"
}

// ListPostComments lists comments on a post, oldest first by default
// (Dooray's own default when no order is given).
func (c *Client) ListPostComments(projectID, postID string, page, size int) ([]PostComment, int, error) {
	if size <= 0 {
		size = 20
	}
	u := fmt.Sprintf("%s?page=%d&size=%d", c.postCommentBase(projectID, postID), page, size)
	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("list post comments: %w", err)
	}
	var resp struct {
		TotalCount int `json:"totalCount"`
		Result     []struct {
			ID        string             `json:"id"`
			Type      string             `json:"type"`
			CreatedAt string             `json:"createdAt"`
			Creator   postCommentCreator `json:"creator"`
			Body      struct {
				Content string `json:"content"`
			} `json:"body"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse post comments: %w", err)
	}
	comments := make([]PostComment, len(resp.Result))
	for i, r := range resp.Result {
		comments[i] = PostComment{ID: r.ID, Type: r.Type, CreatedAt: r.CreatedAt, Creator: r.Creator.describe(), Content: r.Body.Content}
	}
	return comments, resp.TotalCount, nil
}

// GetPostComment retrieves one comment's detail.
func (c *Client) GetPostComment(projectID, postID, logID string) (*PostComment, error) {
	u := c.postCommentBase(projectID, postID) + "/" + logID
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get post comment: %w", err)
	}
	var resp struct {
		Result struct {
			ID        string             `json:"id"`
			Type      string             `json:"type"`
			CreatedAt string             `json:"createdAt"`
			Creator   postCommentCreator `json:"creator"`
			Body      struct {
				Content string `json:"content"`
			} `json:"body"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse post comment: %w", err)
	}
	r := resp.Result
	return &PostComment{ID: r.ID, Type: r.Type, CreatedAt: r.CreatedAt, Creator: r.Creator.describe(), Content: r.Body.Content}, nil
}

// CreatePostComment creates a comment on a post and returns its ID.
func (c *Client) CreatePostComment(projectID, postID, content string) (string, error) {
	payload := map[string]any{
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  content,
		},
	}
	data, err := c.postJSON(c.postCommentBase(projectID, postID), payload)
	if err != nil {
		return "", fmt.Errorf("create post comment: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create post comment response: %w", err)
	}
	return resp.Result.ID, nil
}

// UpdatePostComment updates a comment's content. Dooray does not allow
// editing a comment that originated from an inbound email.
func (c *Client) UpdatePostComment(projectID, postID, logID, content string) error {
	payload := map[string]any{
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  content,
		},
	}
	u := c.postCommentBase(projectID, postID) + "/" + logID
	_, err := c.sendJSON(http.MethodPut, u, payload)
	if err != nil {
		return fmt.Errorf("update post comment: %w", err)
	}
	return nil
}

// DeletePostComment permanently deletes a comment. Dooray has no undo/trash
// for this operation.
func (c *Client) DeletePostComment(projectID, postID, logID string) error {
	u := c.postCommentBase(projectID, postID) + "/" + logID
	_, err := c.delete(u)
	if err != nil {
		return fmt.Errorf("delete post comment: %w", err)
	}
	return nil
}
