// @author Seok Kyun. Choi.
// @since 2026-07-04
package dooray

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// AdminClient is a minimal Dooray Admin API HTTP client. It authenticates
// against a separate host and token from the regular Client — Dooray's
// Admin API (org-wide member/organization listing) requires its own token,
// issued separately by Dooray on request (Basic plan or higher).
type AdminClient struct {
	host       string
	token      string
	httpClient *http.Client
}

// NewAdmin creates an Admin API client for the given host and token.
func NewAdmin(host, token string) *AdminClient {
	return &AdminClient{
		host:  host,
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *AdminClient) get(u string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "dooray-api "+c.token)
	return doHTTP(c.httpClient, req)
}

// AdminMember represents one member entry from ListMembers/GetMember.
type AdminMember struct {
	ID                   string
	Name                 string
	UserCode             string
	ExternalEmailAddress string
	TenantMemberRole     string // owner | admin | member | guest | leaver
}

type adminMemberDTO struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	UserCode             string `json:"userCode"`
	ExternalEmailAddress string `json:"externalEmailAddress"`
	TenantMemberRole     string `json:"tenantMemberRole"`
}

func (d adminMemberDTO) toMember() AdminMember {
	return AdminMember{ID: d.ID, Name: d.Name, UserCode: d.UserCode, ExternalEmailAddress: d.ExternalEmailAddress, TenantMemberRole: d.TenantMemberRole}
}

// ListMembersOptions holds filters for ListMembers.
type ListMembersOptions struct {
	ExternalEmailAddress string
	UserCode             string
	TenantMemberRole     string // set to "leaver" to include former members (excluded by default)
}

// ListMembers lists every organization member matching opts, looping
// through all pages internally — unlike the regular API's
// GET /common/v1/members, this endpoint has no required filter and
// supports free listing.
func (c *AdminClient) ListMembers(opts ListMembersOptions) ([]AdminMember, int, error) {
	const pageSize = 100
	var all []AdminMember
	total := 0
	for page := 0; ; page++ {
		u := fmt.Sprintf("%s/admin/v1/members?page=%d&size=%d", c.host, page, pageSize)
		if opts.ExternalEmailAddress != "" {
			u += "&externalEmailAddress=" + url.QueryEscape(opts.ExternalEmailAddress)
		}
		if opts.UserCode != "" {
			u += "&userCode=" + url.QueryEscape(opts.UserCode)
		}
		if opts.TenantMemberRole != "" {
			u += "&tenantMemberRole=" + url.QueryEscape(opts.TenantMemberRole)
		}

		body, err := c.get(u)
		if err != nil {
			return nil, 0, fmt.Errorf("list members: %w", err)
		}
		var resp struct {
			TotalCount int              `json:"totalCount"`
			Result     []adminMemberDTO `json:"result"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, 0, fmt.Errorf("parse members: %w", err)
		}
		total = resp.TotalCount
		for _, r := range resp.Result {
			all = append(all, r.toMember())
		}
		if len(resp.Result) == 0 || (page+1)*pageSize >= resp.TotalCount {
			break
		}
	}
	return all, total, nil
}

// GetMember retrieves detail for one member by ID.
func (c *AdminClient) GetMember(memberID string) (*AdminMember, error) {
	u := c.host + "/admin/v1/members/" + memberID
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("get member: %w", err)
	}
	var resp struct {
		Result adminMemberDTO `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse member: %w", err)
	}
	m := resp.Result.toMember()
	return &m, nil
}

// AdminOrganization represents one organization entry from ListOrganizations.
type AdminOrganization struct {
	ID          string
	Name        string
	Code        string
	Description string
}

// ListOrganizations lists the tenant's sub-organizations. Dooray does not
// paginate this endpoint — it always returns the full list. There is no
// single-organization detail endpoint.
func (c *AdminClient) ListOrganizations() ([]AdminOrganization, error) {
	u := c.host + "/admin/v1/organizations"
	body, err := c.get(u)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	var resp struct {
		Result []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse organizations: %w", err)
	}
	orgs := make([]AdminOrganization, len(resp.Result))
	for i, r := range resp.Result {
		orgs[i] = AdminOrganization{ID: r.ID, Name: r.Name, Code: r.Code, Description: r.Description}
	}
	return orgs, nil
}
