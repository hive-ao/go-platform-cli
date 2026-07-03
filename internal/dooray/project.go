// @author Seok Kyun. Choi.
// @since 2026-07-03
package dooray

import (
	"encoding/json"
	"fmt"
)

// ProjectListItem represents one project entry as returned by ListProjects.
type ProjectListItem struct {
	ID          string
	Code        string
	Description string
	Scope       string
	State       string
	WikiID      string
}

// ListProjectsOptions holds filters for ListProjects. Zero values are
// omitted from the request and Dooray applies its own defaults.
type ListProjectsOptions struct {
	Type  string // private | public
	Scope string // private | public
	State string // active | archived
	Page  int
	Size  int
}

// ListProjects lists projects accessible to the token owner (member=me).
// It returns one page of results and the total count reported by Dooray.
func (c *Client) ListProjects(opts ListProjectsOptions) ([]ProjectListItem, int, error) {
	size := opts.Size
	if size <= 0 {
		size = 20
	}
	u := fmt.Sprintf("%s/project/v1/projects?member=me&size=%d&page=%d", c.host, size, opts.Page)
	if opts.Type != "" {
		u += "&type=" + opts.Type
	}
	if opts.Scope != "" {
		u += "&scope=" + opts.Scope
	}
	if opts.State != "" {
		u += "&state=" + opts.State
	}

	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("list projects: %w", err)
	}
	var resp struct {
		TotalCount int `json:"totalCount"`
		Result     []struct {
			ID          string `json:"id"`
			Code        string `json:"code"`
			Description string `json:"description"`
			State       string `json:"state"`
			Scope       string `json:"scope"`
			Wiki        struct {
				ID string `json:"id"`
			} `json:"wiki"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse projects: %w", err)
	}

	items := make([]ProjectListItem, len(resp.Result))
	for i, r := range resp.Result {
		items[i] = ProjectListItem{
			ID:          r.ID,
			Code:        r.Code,
			Description: r.Description,
			Scope:       r.Scope,
			State:       r.State,
			WikiID:      r.Wiki.ID,
		}
	}
	return items, resp.TotalCount, nil
}

// ProjectDetail represents a single project's detail response. Unlike
// ProjectListItem, Dooray's single-project GET does not include wiki/drive
// IDs — only ListProjects and FindProject expose those.
type ProjectDetail struct {
	ID                string
	Code              string
	Description       string
	Scope             string
	OrganizationID    string
	ProjectCategoryID string
}

// GetProject retrieves detail for one project by ID.
func (c *Client) GetProject(projectID string) (*ProjectDetail, error) {
	u := fmt.Sprintf("%s/project/v1/projects/%s", c.host, projectID)
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get project: %w", err)
	}
	var resp struct {
		Result struct {
			ID                string `json:"id"`
			Code              string `json:"code"`
			Description       string `json:"description"`
			Scope             string `json:"scope"`
			OrganizationID    string `json:"organizationId"`
			ProjectCategoryID string `json:"projectCategoryId"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse project: %w", err)
	}
	return &ProjectDetail{
		ID:                resp.Result.ID,
		Code:              resp.Result.Code,
		Description:       resp.Result.Description,
		Scope:             resp.Result.Scope,
		OrganizationID:    resp.Result.OrganizationID,
		ProjectCategoryID: resp.Result.ProjectCategoryID,
	}, nil
}

// CreateProjectInput holds the fields accepted by CreateProject.
type CreateProjectInput struct {
	Code              string
	Description       string
	Scope             string // private | public
	ProjectCategoryID string
}

// CreateProject creates a new Dooray project and returns its ID. The
// project is created under the token owner's organization.
func (c *Client) CreateProject(in CreateProjectInput) (string, error) {
	payload := map[string]any{
		"code":        in.Code,
		"description": in.Description,
	}
	if in.Scope != "" {
		payload["scope"] = in.Scope
	}
	if in.ProjectCategoryID != "" {
		payload["projectCategoryId"] = in.ProjectCategoryID
	}
	data, err := c.postJSON(c.host+"/project/v1/projects", payload)
	if err != nil {
		return "", fmt.Errorf("create project: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create project response: %w", err)
	}
	return resp.Result.ID, nil
}
