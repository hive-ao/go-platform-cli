// @author Seok Kyun. Choi.
// @since 2026-07-04
package dooray

import (
	"encoding/json"
	"fmt"
)

// Member represents the token owner's own member info.
type Member struct {
	ID                   string
	Name                 string
	UserCode             string
	ExternalEmailAddress string
	Nickname             string
}

// GetMe retrieves the member info for the token owner (GET
// /common/v1/members/me). Unlike member list/get, this uses the regular
// API token — no Admin API token is needed.
func (c *Client) GetMe() (*Member, error) {
	u := c.host + "/common/v1/members/me"
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get me: %w", err)
	}
	var resp struct {
		Result struct {
			ID                   string `json:"id"`
			Name                 string `json:"name"`
			UserCode             string `json:"userCode"`
			ExternalEmailAddress string `json:"externalEmailAddress"`
			Nickname             string `json:"nickname"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse me: %w", err)
	}
	r := resp.Result
	return &Member{ID: r.ID, Name: r.Name, UserCode: r.UserCode, ExternalEmailAddress: r.ExternalEmailAddress, Nickname: r.Nickname}, nil
}
