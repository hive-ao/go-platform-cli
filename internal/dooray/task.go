// @author Seok Kyun. Choi.
// @since 2026-06-24
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Post represents a Dooray task post.
type Post struct {
	ID         string
	TaskNumber string // e.g. "DEV/42"
}

// FetchProjectIDByCode searches all accessible projects and returns the ID for the given code.
func (c *Client) FetchProjectIDByCode(code string) (string, error) {
	const size = 100
	for page := 0; ; page++ {
		u := fmt.Sprintf("%s/project/v1/projects?member=me&size=%d&page=%d", c.host, size, page)
		body, err := c.get(u)
		if err != nil {
			return "", fmt.Errorf("fetch projects: %w", err)
		}
		var resp struct {
			TotalCount int `json:"totalCount"`
			Result     []struct {
				ID   string `json:"id"`
				Code string `json:"code"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return "", fmt.Errorf("parse projects: %w", err)
		}
		for _, r := range resp.Result {
			if r.Code == code {
				return r.ID, nil
			}
		}
		if len(resp.Result) == 0 || (page+1)*size >= resp.TotalCount {
			break
		}
	}
	return "", fmt.Errorf("project %q not found", code)
}

// CreatePost creates a new Dooray task and returns its task number (e.g. "DEV/42").
func (c *Client) CreatePost(projectID, subject, body string) (string, error) {
	payload := map[string]any{
		"subject": subject,
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  body,
		},
		"priority": "none",
	}
	data, err := c.postJSON(c.projectBase(projectID)+"/posts", payload)
	if err != nil {
		return "", fmt.Errorf("create post: %w", err)
	}
	var resp struct {
		Result struct {
			ID         string `json:"id"`
			TaskNumber string `json:"taskNumber"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create post response: %w", err)
	}
	if resp.Result.TaskNumber != "" {
		return resp.Result.TaskNumber, nil
	}
	return resp.Result.ID, nil
}

// UpdatePost updates the subject and body of an existing Dooray task.
func (c *Client) UpdatePost(projectID, postID, subject, body string) error {
	payload := map[string]any{
		"subject": subject,
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  body,
		},
	}
	_, err := c.sendJSON(http.MethodPut, c.projectBase(projectID)+"/posts/"+postID, payload)
	if err != nil {
		return fmt.Errorf("update post: %w", err)
	}
	return nil
}

// FetchPostByNumber retrieves a post by its task number within a project.
func (c *Client) FetchPostByNumber(projectID, number string) (*Post, error) {
	n, err := strconv.Atoi(number)
	if err != nil {
		return nil, fmt.Errorf("invalid post number %q: %w", number, err)
	}
	u := fmt.Sprintf("%s/posts?postNumberFrom=%d&postNumberTo=%d", c.projectBase(projectID), n, n)
	data, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("fetch post by number: %w", err)
	}
	var resp struct {
		Result []struct {
			ID         string `json:"id"`
			TaskNumber string `json:"taskNumber"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse post: %w", err)
	}
	suffix := strconv.Itoa(n)
	for _, r := range resp.Result {
		if taskNumberSuffix(r.TaskNumber) == suffix {
			return &Post{ID: r.ID, TaskNumber: r.TaskNumber}, nil
		}
	}
	return nil, fmt.Errorf("post %s/%s not found", projectID, number)
}

func taskNumberSuffix(taskNumber string) string {
	if i := strings.LastIndex(taskNumber, "/"); i >= 0 {
		return taskNumber[i+1:]
	}
	return taskNumber
}
