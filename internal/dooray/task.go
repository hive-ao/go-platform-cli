// @author Seok Kyun. Choi.
// @since 2026-06-24
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Post represents a Dooray task post.
type Post struct {
	ID         string
	TaskNumber string // e.g. "DEV/42"
}

// ProjectInfo holds project identifiers resolved by code.
type ProjectInfo struct {
	ID     string
	WikiID string
	Code   string
}

// FindProject searches all accessible projects and returns the identifiers
// for the given code or, since Dooray URLs/API paths are id-based rather
// than code-based, the raw project id. Callers that resolve the same
// code/id repeatedly should prefer cliutil.ResolveProject, which caches
// this (expensive, paginated) lookup.
func (c *Client) FindProject(code string) (*ProjectInfo, error) {
	const size = 100
	for page := 0; ; page++ {
		u := fmt.Sprintf("%s/project/v1/projects?member=me&size=%d&page=%d", c.host, size, page)
		body, err := c.get(u)
		if err != nil {
			return nil, fmt.Errorf("fetch projects: %w", err)
		}
		var resp struct {
			TotalCount int `json:"totalCount"`
			Result     []struct {
				ID   string `json:"id"`
				Code string `json:"code"`
				Wiki struct {
					ID string `json:"id"`
				} `json:"wiki"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("parse projects: %w", err)
		}
		for _, r := range resp.Result {
			if r.Code == code || r.ID == code {
				return &ProjectInfo{ID: r.ID, WikiID: r.Wiki.ID, Code: r.Code}, nil
			}
		}
		if len(resp.Result) == 0 || (page+1)*size >= resp.TotalCount {
			break
		}
	}
	return nil, fmt.Errorf("project %q not found", code)
}

// CreatePost creates a new Dooray task and returns its post ID.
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
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create post response: %w", err)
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

// UpdatePostTags replaces a post's tag assignments. Dooray's PUT
// /posts/{post-id} replaces the whole post in one request — there is no
// separate add/remove-tag endpoint — so this fetches the post's current
// subject/body first and resends them unchanged alongside the new tagIds.
// Calling this always replaces the full tag set; it cannot add or remove a
// single tag while leaving the others untouched.
func (c *Client) UpdatePostTags(projectID, postID string, tagIDs []string) error {
	current, err := c.GetPost(projectID, postID)
	if err != nil {
		return fmt.Errorf("fetch current post for tag update: %w", err)
	}
	payload := map[string]any{
		"subject": current.Subject,
		"body": map[string]string{
			"mimeType": "text/x-markdown",
			"content":  current.Body,
		},
		"tagIds": tagIDs,
	}
	_, err = c.sendJSON(http.MethodPut, c.projectBase(projectID)+"/posts/"+postID, payload)
	if err != nil {
		return fmt.Errorf("update post tags: %w", err)
	}
	return nil
}

// SetPostWorkflow changes a post's workflow (status) to the given workflow ID.
func (c *Client) SetPostWorkflow(projectID, postID, workflowID string) error {
	payload := map[string]any{"workflowId": workflowID}
	_, err := c.postJSON(c.projectBase(projectID)+"/posts/"+postID+"/set-workflow", payload)
	if err != nil {
		return fmt.Errorf("set post workflow: %w", err)
	}
	return nil
}

// SetPostDone marks a post done (its completion workflow class). If the
// completion class has multiple workflows, Dooray moves the post to its
// representative done state.
func (c *Client) SetPostDone(projectID, postID string) error {
	_, err := c.post(c.projectBase(projectID) + "/posts/" + postID + "/set-done")
	if err != nil {
		return fmt.Errorf("set post done: %w", err)
	}
	return nil
}

// FetchPostByNumber retrieves a post by its task number within a project.
func (c *Client) FetchPostByNumber(projectID, number string) (*Post, error) {
	n, err := strconv.Atoi(number)
	if err != nil {
		return nil, fmt.Errorf("invalid post number %q: %w", number, err)
	}
	// postNumber is Dooray's documented exact-match filter. An earlier
	// version of this code used postNumberFrom/postNumberTo, which Dooray
	// silently ignores as unknown parameters — that returned the default
	// unfiltered page instead of the requested post, and only "matched" by
	// coincidence when the target happened to be on that page.
	u := fmt.Sprintf("%s/posts?postNumber=%d", c.projectBase(projectID), n)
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

// ResolvePost resolves id to a post ID and task number, for CLI commands
// (post get/update) that accept either a task number or a full post ID. An
// id of 15+ characters is treated as a post ID directly (Dooray IDs are
// long snowflake-style numbers); shorter ids are treated as the task
// number (e.g. "42") and resolved via FetchPostByNumber.
func ResolvePost(client *Client, projectID, projectCode, id string) (postID, taskNumber string, err error) {
	if len(id) >= 15 {
		return id, projectCode + "/" + id, nil
	}
	p, err := client.FetchPostByNumber(projectID, id)
	if err != nil {
		return "", "", err
	}
	return p.ID, p.TaskNumber, nil
}

// PostSummary represents one post/task entry as returned by ListPosts.
type PostSummary struct {
	ID            string
	Number        int
	TaskNumber    string
	Subject       string
	WorkflowClass string
	WorkflowName  string
	Closed        bool
	DueDate       string
}

// ListPostsOptions holds filters for ListPosts. Zero values are omitted
// from the request. Multi-value filters map to Dooray's comma-separated
// query parameter convention (e.g. postWorkflowClasses={},{}).
type ListPostsOptions struct {
	TagIDs          []string
	WorkflowClasses []string
	WorkflowIDs     []string
	Subjects        []string
	Order           string
	Page            int
	Size            int
}

// ListPosts lists the posts (tasks) in a project.
func (c *Client) ListPosts(projectID string, opts ListPostsOptions) ([]PostSummary, int, error) {
	size := opts.Size
	if size <= 0 {
		size = 20
	}
	u := fmt.Sprintf("%s/posts?size=%d&page=%d", c.projectBase(projectID), size, opts.Page)
	if len(opts.TagIDs) > 0 {
		u += "&tagIds=" + url.QueryEscape(strings.Join(opts.TagIDs, ","))
	}
	if len(opts.WorkflowClasses) > 0 {
		u += "&postWorkflowClasses=" + url.QueryEscape(strings.Join(opts.WorkflowClasses, ","))
	}
	if len(opts.WorkflowIDs) > 0 {
		u += "&postWorkflowIds=" + url.QueryEscape(strings.Join(opts.WorkflowIDs, ","))
	}
	if len(opts.Subjects) > 0 {
		u += "&subjects=" + url.QueryEscape(strings.Join(opts.Subjects, ","))
	}
	if opts.Order != "" {
		u += "&order=" + url.QueryEscape(opts.Order)
	}

	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("list posts: %w", err)
	}
	var resp struct {
		TotalCount int `json:"totalCount"`
		Result     []struct {
			ID         string `json:"id"`
			Subject    string `json:"subject"`
			TaskNumber string `json:"taskNumber"`
			Closed     bool   `json:"closed"`
			DueDate    string `json:"dueDate"`
			Number     int    `json:"number"`
			Workflow   struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"workflow"`
			WorkflowClass string `json:"workflowClass"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse posts: %w", err)
	}
	items := make([]PostSummary, len(resp.Result))
	for i, r := range resp.Result {
		items[i] = PostSummary{
			ID:            r.ID,
			Number:        r.Number,
			TaskNumber:    r.TaskNumber,
			Subject:       r.Subject,
			WorkflowClass: r.WorkflowClass,
			WorkflowName:  r.Workflow.Name,
			Closed:        r.Closed,
			DueDate:       r.DueDate,
		}
	}
	return items, resp.TotalCount, nil
}

// PostDetail represents a single post's full detail, including body.
type PostDetail struct {
	TaskNumber    string
	Subject       string
	Body          string
	WorkflowClass string
	WorkflowName  string
	Closed        bool
	DueDate       string
	TagIDs        []string
}

// GetPost retrieves detail (including body) for one post by ID.
func (c *Client) GetPost(projectID, postID string) (*PostDetail, error) {
	u := c.projectBase(projectID) + "/posts/" + postID
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get post: %w", err)
	}
	var resp struct {
		Result struct {
			Subject    string `json:"subject"`
			TaskNumber string `json:"taskNumber"`
			Closed     bool   `json:"closed"`
			DueDate    string `json:"dueDate"`
			Workflow   struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"workflow"`
			WorkflowClass string `json:"workflowClass"`
			Tags          []struct {
				ID string `json:"id"`
			} `json:"tags"`
			Body struct {
				MimeType string `json:"mimeType"`
				Content  string `json:"content"`
			} `json:"body"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse post: %w", err)
	}
	tagIDs := make([]string, len(resp.Result.Tags))
	for i, t := range resp.Result.Tags {
		tagIDs[i] = t.ID
	}
	return &PostDetail{
		TaskNumber:    resp.Result.TaskNumber,
		Subject:       resp.Result.Subject,
		Body:          resp.Result.Body.Content,
		WorkflowClass: resp.Result.WorkflowClass,
		WorkflowName:  resp.Result.Workflow.Name,
		Closed:        resp.Result.Closed,
		DueDate:       resp.Result.DueDate,
		TagIDs:        tagIDs,
	}, nil
}
