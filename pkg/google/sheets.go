// @author Seok Kyun. Choi.
// @since 2026-12-23
package google

import (
	"context"
	"net/url"
)

// Spreadsheet는 스프레드시트의 제목과 시트 목록이다.
type Spreadsheet struct {
	ID         string `json:"spreadsheetId"`
	URL        string `json:"spreadsheetUrl,omitempty"`
	Properties struct {
		Title    string `json:"title"`
		TimeZone string `json:"timeZone,omitempty"`
	} `json:"properties"`
	Sheets []Sheet `json:"sheets"`
}

// Sheet는 시트(탭) 하나다.
type Sheet struct {
	Properties struct {
		SheetID int    `json:"sheetId"`
		Title   string `json:"title"`
		Grid    struct {
			Rows    int `json:"rowCount"`
			Columns int `json:"columnCount"`
		} `json:"gridProperties"`
	} `json:"properties"`
}

// ValueRange는 범위의 값이다.
type ValueRange struct {
	Range          string  `json:"range"`
	MajorDimension string  `json:"majorDimension,omitempty"`
	Values         [][]any `json:"values"`
}

// ValueUpdate는 쓰기 결과다.
type ValueUpdate struct {
	SpreadsheetID  string `json:"spreadsheetId"`
	UpdatedRange   string `json:"updatedRange"`
	UpdatedRows    int    `json:"updatedRows"`
	UpdatedColumns int    `json:"updatedColumns"`
	UpdatedCells   int    `json:"updatedCells"`
}

// valueInput은 값을 그대로 넣을지(RAW), 사람이 친 것처럼 해석할지(USER_ENTERED — 수식·날짜)다.
func valueInput(parse bool) string {
	if parse {
		return "USER_ENTERED"
	}
	return "RAW"
}

func valuesPath(id, rng string) string { return "spreadsheets/" + esc(id) + "/values/" + esc(rng) }

// GetSpreadsheet는 셀 값 없이 제목·시트 목록을 읽는다.
func (c *Client) GetSpreadsheet(ctx context.Context, id string) (*Spreadsheet, error) {
	s := &Spreadsheet{}
	q := url.Values{"fields": {"spreadsheetId,spreadsheetUrl,properties(title,timeZone),sheets.properties(sheetId,title,gridProperties)"}}
	return s, c.call(ctx, Sheets, "GET", "spreadsheets/"+esc(id), q, nil, s)
}

// CreateSpreadsheet는 새 스프레드시트를 만든다. sheets가 비면 기본 시트 하나다.
func (c *Client) CreateSpreadsheet(ctx context.Context, title string, sheets []string) (*Spreadsheet, error) {
	body := map[string]any{"properties": map[string]any{"title": title}}
	if len(sheets) > 0 {
		list := make([]any, len(sheets))
		for i, n := range sheets {
			list[i] = map[string]any{"properties": map[string]any{"title": n}}
		}
		body["sheets"] = list
	}
	s := &Spreadsheet{}
	return s, c.call(ctx, Sheets, "POST", "spreadsheets", nil, body, s)
}

// GetValues는 범위(A1 표기)의 값을 읽는다. 값이 없으면 Values가 비어 있다.
func (c *Client) GetValues(ctx context.Context, id, rng string, formulas bool) (*ValueRange, error) {
	q := url.Values{}
	if formulas {
		q.Set("valueRenderOption", "FORMULA")
	}
	v := &ValueRange{}
	if err := c.call(ctx, Sheets, "GET", valuesPath(id, rng), q, nil, v); err != nil {
		return nil, err
	}
	if v.Values == nil {
		v.Values = [][]any{}
	}
	return v, nil
}

// UpdateValues는 범위의 값을 덮어쓴다.
func (c *Client) UpdateValues(ctx context.Context, id, rng string, values [][]any, parse bool) (*ValueUpdate, error) {
	u := &ValueUpdate{}
	return u, c.call(ctx, Sheets, "PUT", valuesPath(id, rng), qs("valueInputOption", valueInput(parse)), map[string]any{"values": values}, u)
}

// AppendValues는 범위에 있는 표 아래에 줄을 더한다(있는 줄은 밀어내지 않는다).
func (c *Client) AppendValues(ctx context.Context, id, rng string, values [][]any, parse bool) (*ValueUpdate, error) {
	var r struct {
		Updates ValueUpdate `json:"updates"`
	}
	err := c.call(ctx, Sheets, "POST", valuesPath(id, rng)+":append", qs("valueInputOption", valueInput(parse), "insertDataOption", "INSERT_ROWS"), map[string]any{"values": values}, &r)
	return &r.Updates, err
}
