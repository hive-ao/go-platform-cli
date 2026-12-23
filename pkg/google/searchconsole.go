// @author Seok Kyun. Choi.
// @since 2026-12-23
package google

import "context"

// Site는 서치콘솔의 사이트(속성) 하나다.
type Site struct {
	URL        string `json:"siteUrl"` // https://example.com/ 또는 sc-domain:example.com
	Permission string `json:"permissionLevel"`
}

// SearchQuery는 검색 실적 조회 조건이다.
type SearchQuery struct {
	StartDate  string   `json:"startDate"`
	EndDate    string   `json:"endDate"`
	Dimensions []string `json:"dimensions,omitempty"` // query | page | country | device | date | searchAppearance
	Type       string   `json:"type,omitempty"`       // web | image | video | news | discover | googleNews
	RowLimit   int      `json:"rowLimit,omitempty"`
	StartRow   int      `json:"startRow,omitempty"`
}

// SearchRow는 결과 한 줄이다. Keys는 Dimensions 순서다.
type SearchRow struct {
	Keys        []string `json:"keys,omitempty"`
	Clicks      float64  `json:"clicks"`
	Impressions float64  `json:"impressions"`
	CTR         float64  `json:"ctr"`
	Position    float64  `json:"position"`
}

// ListSites는 볼 수 있는 사이트를 돌려준다.
func (c *Client) ListSites(ctx context.Context) ([]Site, error) {
	var r struct {
		Sites []Site `json:"siteEntry"`
	}
	if err := c.call(ctx, SearchConsole, "GET", "sites", nil, nil, &r); err != nil {
		return nil, err
	}
	if r.Sites == nil {
		r.Sites = []Site{}
	}
	return r.Sites, nil
}

// QuerySearchAnalytics는 검색 실적을 조회한다(읽기지만 구글이 POST로 받는다).
func (c *Client) QuerySearchAnalytics(ctx context.Context, site string, q SearchQuery) ([]SearchRow, error) {
	var r struct {
		Rows []SearchRow `json:"rows"`
	}
	if err := c.call(ctx, SearchConsole, "POST", "sites/"+esc(site)+"/searchAnalytics/query", nil, q, &r); err != nil {
		return nil, err
	}
	if r.Rows == nil {
		r.Rows = []SearchRow{}
	}
	return r.Rows, nil
}
