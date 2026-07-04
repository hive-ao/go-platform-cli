// @author Seok Kyun. Choi.
// @since 2026-07-04
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// TagGroup describes the tag group a Tag belongs to, if any.
type TagGroup struct {
	ID        string
	Name      string
	Mandatory bool
	SelectOne bool
}

// Tag represents a Dooray project tag.
type Tag struct {
	ID       string
	Name     string
	Color    string
	TagGroup *TagGroup // nil when the tag has no group
}

func parseTag(raw struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	TagGroup *struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Mandatory bool   `json:"mandatory"`
		SelectOne bool   `json:"selectOne"`
	} `json:"tagGroup"`
}) Tag {
	t := Tag{ID: raw.ID, Name: raw.Name, Color: raw.Color}
	if raw.TagGroup != nil {
		t.TagGroup = &TagGroup{
			ID:        raw.TagGroup.ID,
			Name:      raw.TagGroup.Name,
			Mandatory: raw.TagGroup.Mandatory,
			SelectOne: raw.TagGroup.SelectOne,
		}
	}
	return t
}

// ListTags lists the tags defined on a project.
func (c *Client) ListTags(projectID string, page, size int) ([]Tag, int, error) {
	if size <= 0 {
		size = 20
	}
	u := fmt.Sprintf("%s/tags?page=%d&size=%d", c.projectBase(projectID), page, size)
	body, err := c.get(u)
	if err != nil {
		return nil, 0, fmt.Errorf("list tags: %w", err)
	}
	var resp struct {
		TotalCount int `json:"totalCount"`
		Result     []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Color    string `json:"color"`
			TagGroup *struct {
				ID        string `json:"id"`
				Name      string `json:"name"`
				Mandatory bool   `json:"mandatory"`
				SelectOne bool   `json:"selectOne"`
			} `json:"tagGroup"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, 0, fmt.Errorf("parse tags: %w", err)
	}
	tags := make([]Tag, len(resp.Result))
	for i, r := range resp.Result {
		tags[i] = parseTag(r)
	}
	return tags, resp.TotalCount, nil
}

// GetTag retrieves detail for one tag by ID.
func (c *Client) GetTag(projectID, tagID string) (*Tag, error) {
	u := c.projectBase(projectID) + "/tags/" + tagID
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get tag: %w", err)
	}
	var resp struct {
		Result struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Color    string `json:"color"`
			TagGroup *struct {
				ID        string `json:"id"`
				Name      string `json:"name"`
				Mandatory bool   `json:"mandatory"`
				SelectOne bool   `json:"selectOne"`
			} `json:"tagGroup"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse tag: %w", err)
	}
	tag := parseTag(resp.Result)
	return &tag, nil
}

// CreateTag creates a new project tag and returns its ID. A name of the
// form "group:tag" creates a grouped tag; otherwise an individual tag is
// created. Dooray has no API to rename/recolor or delete a tag afterward.
func (c *Client) CreateTag(projectID, name, color string) (string, error) {
	payload := map[string]any{"name": name}
	if color != "" {
		payload["color"] = color
	}
	data, err := c.postJSON(c.projectBase(projectID)+"/tags", payload)
	if err != nil {
		return "", fmt.Errorf("create tag: %w", err)
	}
	var resp struct {
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse create tag response: %w", err)
	}
	return resp.Result.ID, nil
}

// UpdateTagGroup updates a tag group's mandatory/selectOne attributes.
// mandatory/selectOne are pointers so a nil field is omitted from the
// request and leaves Dooray's existing value untouched. This is the only
// field-level update Dooray's tag API exposes — tags themselves cannot be
// renamed, recolored, or deleted.
func (c *Client) UpdateTagGroup(projectID, groupID string, mandatory, selectOne *bool) error {
	payload := map[string]any{}
	if mandatory != nil {
		payload["mandatory"] = *mandatory
	}
	if selectOne != nil {
		payload["selectOne"] = *selectOne
	}
	u := c.projectBase(projectID) + "/tag-groups/" + groupID
	_, err := c.sendJSON(http.MethodPut, u, payload)
	if err != nil {
		return fmt.Errorf("update tag group: %w", err)
	}
	return nil
}
