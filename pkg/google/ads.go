// @author Seok Kyun. Choi.
// @since 2026-12-23
package google

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// 구글 광고(Google Ads API)는 조회만 한다. 구글 권한(adwords)이 읽기·쓰기를 가르지 않고 고치면
// 돈이 나가므로, 이 클라이언트는 조회가 아닌 요청을 보내지 않는다(Raw 포함, 열 수 있는 길이 없다).
// 개발자 토큰 헤더는 보내지 않는다(2026-09-09부터 필요 없다).

// ErrAdsReadOnly는 조회가 아닌 광고 요청을 보내려 할 때의 오류다.
var ErrAdsReadOnly = errors.New("구글 광고는 조회만 합니다 — GET·HEAD와 customers/<ID>/googleAds:search 밖의 요청은 보내지 않습니다(허용 목록으로도 열리지 않습니다)")

var adsSearchPath = regexp.MustCompile(`^customers/[0-9]+/googleAds:search$`)

func checkAdsReadOnly(method, path string, q url.Values) error {
	path = strings.TrimLeft(path, "/")
	if strings.ContainsAny(path, "?#") {
		return ErrAdsReadOnly
	}
	switch method {
	case "GET", "HEAD":
		// "$httpMethod" 같은 시스템 매개변수는 GET을 다른 메서드로 바꿀 수 있다.
		for k := range q {
			if strings.HasPrefix(k, "$") {
				return ErrAdsReadOnly
			}
		}
		return nil
	case "POST":
		if len(q) == 0 && adsSearchPath.MatchString(path) {
			return nil
		}
	}
	return ErrAdsReadOnly
}

// AdsAccount는 광고 계정 하나다.
type AdsAccount struct {
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	Manager     bool   `json:"manager"`
	Level       int    `json:"level"` // 조회한 관리자 계정에서의 깊이(0은 자신)
	Currency    string `json:"currencyCode,omitempty"`
	TimeZone    string `json:"timeZone,omitempty"`
	Status      string `json:"status,omitempty"`
	TestAccount bool   `json:"testAccount"`
}

// AdsCampaign은 캠페인 하나다. Budget은 BudgetMicros를 계정 통화로 바꾼 값이다.
type AdsCampaign struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Status       string      `json:"status"`
	Channel      string      `json:"channelType,omitempty"`
	BudgetMicros int64       `json:"budgetMicros"`
	Budget       json.Number `json:"budget"`
	Currency     string      `json:"currencyCode,omitempty"`
}

// AdsMetrics는 실적 한 줄이다. Cost는 CostMicros(백만분의 일)를 계정 통화로 바꾼 값이다.
type AdsMetrics struct {
	Date        string      `json:"date,omitempty"`
	ID          string      `json:"id,omitempty"` // 캠페인 또는 계정 ID
	Name        string      `json:"name,omitempty"`
	Impressions int64       `json:"impressions"`
	Clicks      int64       `json:"clicks"`
	CostMicros  int64       `json:"costMicros"`
	Cost        json.Number `json:"cost"`
	Conversions float64     `json:"conversions"`
	Currency    string      `json:"currencyCode,omitempty"`
}

// AdsResult는 조회문(GAQL) 결과 한 쪽이다. 한 쪽은 최대 10,000줄이다.
type AdsResult struct {
	Rows []map[string]any
	// Fields는 조회문이 고른 칸이다(campaign.id, metrics.costMicros 꼴).
	Fields        []string
	NextPageToken string
}

// AdsAmount는 백만분의 일 단위 금액을 통화 단위 십진수로 바꾼다(1500000 → 1.5).
func AdsAmount(micros int64) json.Number {
	sign, u := "", uint64(micros)
	if micros < 0 {
		sign, u = "-", uint64(-micros)
	}
	s := sign + strconv.FormatUint(u/1_000_000, 10)
	if f := u % 1_000_000; f != 0 {
		s += "." + strings.TrimRight(fmt.Sprintf("%06d", f), "0")
	}
	return json.Number(s)
}

// ListAdsAccounts는 로그인한 사용자가 바로 볼 수 있는 광고 계정 ID다. 관리자 계정 아래의
// 계정은 ListAdsClients로 본다.
func (c *Client) ListAdsAccounts(ctx context.Context) ([]string, error) {
	var r struct {
		Names []string `json:"resourceNames"`
	}
	if err := c.call(ctx, Ads, "GET", "customers:listAccessibleCustomers", nil, nil, &r); err != nil {
		return nil, err
	}
	ids := make([]string, len(r.Names))
	for i, n := range r.Names {
		ids[i] = strings.TrimPrefix(n, "customers/")
	}
	return ids, nil
}

// SearchAds는 조회문을 실행한다. loginID는 관리자 계정을 거쳐 볼 때의 관리자 계정 ID다(아니면 빈 값).
func (c *Client) SearchAds(ctx context.Context, customerID, loginID, query, pageToken string) (*AdsResult, error) {
	in := struct {
		Query     string `json:"query"`
		PageToken string `json:"pageToken,omitempty"`
	}{query, pageToken}
	body, err := json.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("요청을 직렬화할 수 없습니다: %w", err)
	}
	resp, err := c.do(ctx, request{api: Ads, method: "POST", path: "customers/" + customerID + "/googleAds:search", body: body, loginCustomerID: loginID})
	if err != nil {
		return nil, err
	}
	var r struct {
		Results       []map[string]any `json:"results"`
		FieldMask     string           `json:"fieldMask"`
		NextPageToken string           `json:"nextPageToken"`
	}
	dec := json.NewDecoder(bytes.NewReader(resp.Body))
	dec.UseNumber()
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("응답을 해석할 수 없습니다: %w", err)
	}
	out := &AdsResult{Rows: r.Results, NextPageToken: r.NextPageToken}
	if out.Rows == nil {
		out.Rows = []map[string]any{}
	}
	if r.FieldMask != "" {
		out.Fields = strings.Split(r.FieldMask, ",")
	}
	for _, row := range out.Rows {
		addAmounts(row)
	}
	return out, nil
}

// addAmounts는 "…Micros" 칸 옆에 통화 단위 값을 "…" 칸으로 더한다(costMicros → cost).
func addAmounts(m map[string]any) {
	add := map[string]json.Number{}
	for k, v := range m {
		if sub, ok := v.(map[string]any); ok {
			addAmounts(sub)
			continue
		}
		name, ok := strings.CutSuffix(k, "Micros")
		if !ok {
			continue
		}
		if _, exists := m[name]; exists {
			continue
		}
		if n, err := strconv.ParseInt(fmt.Sprint(v), 10, 64); err == nil {
			add[name] = AdsAmount(n)
		}
	}
	for k, v := range add {
		m[k] = v
	}
}

// adsRow는 고정 조회문의 결과 한 줄을 읽는 모양이다. 구글은 int64를 글자로, 0은 생략해 준다.
type adsRow struct {
	Customer struct {
		ID       string `json:"id"`
		Name     string `json:"descriptiveName"`
		Currency string `json:"currencyCode"`
	} `json:"customer"`
	Client struct {
		ID          string `json:"id"`
		Name        string `json:"descriptiveName"`
		Manager     bool   `json:"manager"`
		Level       int    `json:"level,string"`
		Currency    string `json:"currencyCode"`
		TimeZone    string `json:"timeZone"`
		Status      string `json:"status"`
		TestAccount bool   `json:"testAccount"`
	} `json:"customerClient"`
	Campaign struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Status  string `json:"status"`
		Channel string `json:"advertisingChannelType"`
	} `json:"campaign"`
	Budget struct {
		AmountMicros int64 `json:"amountMicros,string"`
	} `json:"campaignBudget"`
	Metrics struct {
		Impressions int64   `json:"impressions,string"`
		Clicks      int64   `json:"clicks,string"`
		CostMicros  int64   `json:"costMicros,string"`
		Conversions float64 `json:"conversions"`
	} `json:"metrics"`
	Segments struct {
		Date string `json:"date"`
	} `json:"segments"`
}

func (c *Client) searchAdsRows(ctx context.Context, customerID, loginID, query, pageToken string) ([]adsRow, string, error) {
	res, err := c.SearchAds(ctx, customerID, loginID, query, pageToken)
	if err != nil {
		return nil, "", err
	}
	b, err := json.Marshal(res.Rows)
	if err != nil {
		return nil, "", fmt.Errorf("응답을 해석할 수 없습니다: %w", err)
	}
	var rows []adsRow
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, "", fmt.Errorf("응답을 해석할 수 없습니다: %w", err)
	}
	return rows, res.NextPageToken, nil
}

// ListAdsClients는 관리자 계정 자신과 그 아래 모든 계정이다.
func (c *Client) ListAdsClients(ctx context.Context, managerID, pageToken string) ([]AdsAccount, string, error) {
	const q = "SELECT customer_client.id, customer_client.descriptive_name, customer_client.manager, customer_client.level, " +
		"customer_client.currency_code, customer_client.time_zone, customer_client.status, customer_client.test_account " +
		"FROM customer_client ORDER BY customer_client.level, customer_client.id"
	rows, next, err := c.searchAdsRows(ctx, managerID, managerID, q, pageToken)
	if err != nil {
		return nil, "", err
	}
	out := make([]AdsAccount, len(rows))
	for i, r := range rows {
		a := r.Client
		out[i] = AdsAccount{ID: a.ID, Name: a.Name, Manager: a.Manager, Level: a.Level, Currency: a.Currency, TimeZone: a.TimeZone, Status: a.Status, TestAccount: a.TestAccount}
	}
	return out, next, nil
}

// ListAdsCampaigns는 계정의 캠페인이다(지운 것 포함, 상태로 가린다).
func (c *Client) ListAdsCampaigns(ctx context.Context, customerID, loginID, pageToken string) ([]AdsCampaign, string, error) {
	const q = "SELECT campaign.id, campaign.name, campaign.status, campaign.advertising_channel_type, " +
		"campaign_budget.amount_micros, customer.currency_code FROM campaign ORDER BY campaign.id"
	rows, next, err := c.searchAdsRows(ctx, customerID, loginID, q, pageToken)
	if err != nil {
		return nil, "", err
	}
	out := make([]AdsCampaign, len(rows))
	for i, r := range rows {
		m := r.Budget.AmountMicros
		out[i] = AdsCampaign{ID: r.Campaign.ID, Name: r.Campaign.Name, Status: r.Campaign.Status, Channel: r.Campaign.Channel,
			BudgetMicros: m, Budget: AdsAmount(m), Currency: r.Customer.Currency}
	}
	return out, next, nil
}

// 실적을 묶는 기준.
const (
	AdsByCampaign = "campaign"
	AdsByDate     = "date"
	AdsByAccount  = "account"
)

// AdsReportQuery는 기간별 실적 조건이다. From·To는 YYYY-MM-DD(계정 시간대, 포함)다 — 형식은
// 조회문에 넣기 전에 부르는 쪽이 검사한다(여기서도 다시 본다).
type AdsReportQuery struct {
	From, To, By string
}

var adsDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// ReportAds는 기간별 노출·클릭·비용·전환이다.
func (c *Client) ReportAds(ctx context.Context, customerID, loginID string, rq AdsReportQuery, pageToken string) ([]AdsMetrics, string, error) {
	if !adsDate.MatchString(rq.From) || !adsDate.MatchString(rq.To) {
		return nil, "", errors.New("google: 날짜는 YYYY-MM-DD여야 합니다")
	}
	var head, from, order string
	switch rq.By {
	case AdsByCampaign:
		head, from, order = "campaign.id, campaign.name", "campaign", "metrics.cost_micros DESC"
	case AdsByDate:
		head, from, order = "segments.date", "customer", "segments.date"
	case AdsByAccount:
		head, from, order = "customer.id, customer.descriptive_name", "customer", "customer.id"
	default:
		return nil, "", fmt.Errorf("google: 알 수 없는 묶음 기준 %q", rq.By)
	}
	q := "SELECT " + head + ", customer.currency_code, metrics.impressions, metrics.clicks, metrics.cost_micros, metrics.conversions FROM " + from +
		" WHERE segments.date BETWEEN '" + rq.From + "' AND '" + rq.To + "' ORDER BY " + order
	rows, next, err := c.searchAdsRows(ctx, customerID, loginID, q, pageToken)
	if err != nil {
		return nil, "", err
	}
	out := make([]AdsMetrics, len(rows))
	for i, r := range rows {
		m := AdsMetrics{Date: r.Segments.Date, Impressions: r.Metrics.Impressions, Clicks: r.Metrics.Clicks,
			CostMicros: r.Metrics.CostMicros, Cost: AdsAmount(r.Metrics.CostMicros), Conversions: r.Metrics.Conversions, Currency: r.Customer.Currency}
		switch rq.By {
		case AdsByCampaign:
			m.ID, m.Name = r.Campaign.ID, r.Campaign.Name
		case AdsByAccount:
			m.ID, m.Name = r.Customer.ID, r.Customer.Name
		}
		out[i] = m
	}
	return out, next, nil
}

// AdsHasCode는 광고 API 오류에 errorCode 값 code가 있는지다.
func AdsHasCode(err error, code string) bool {
	var e *APIError
	if !errors.As(err, &e) || e.API != Ads {
		return false
	}
	for _, c := range e.Codes {
		if c == code {
			return true
		}
	}
	return false
}
