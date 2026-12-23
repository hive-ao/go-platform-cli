// @author Seok Kyun. Choi.
// @since 2026-12-23
package google

import (
	"context"
	"errors"
	"strings"
)

// Document는 문서의 제목과 본문 글이다. Text는 모든 탭의 글을 차례로 이은 것이다(표는 칸을 탭 문자로).
type Document struct {
	ID         string `json:"documentId"`
	Title      string `json:"title"`
	RevisionID string `json:"revisionId,omitempty"`
	Text       string `json:"text"`
}

type docElement struct {
	Paragraph *struct {
		Elements []struct {
			TextRun *struct {
				Content string `json:"content"`
			} `json:"textRun"`
		} `json:"elements"`
	} `json:"paragraph"`
	Table *struct {
		TableRows []struct {
			TableCells []struct {
				Content []docElement `json:"content"`
			} `json:"tableCells"`
		} `json:"tableRows"`
	} `json:"table"`
}

type docTab struct {
	DocumentTab struct {
		Body struct {
			Content []docElement `json:"content"`
		} `json:"body"`
	} `json:"documentTab"`
	ChildTabs []docTab `json:"childTabs"`
}

func writeDocText(b *strings.Builder, els []docElement) {
	for _, el := range els {
		if p := el.Paragraph; p != nil {
			for _, e := range p.Elements {
				if e.TextRun != nil {
					b.WriteString(e.TextRun.Content)
				}
			}
		}
		if t := el.Table; t != nil {
			for _, row := range t.TableRows {
				for i, cell := range row.TableCells {
					if i > 0 {
						b.WriteByte('\t')
					}
					var c strings.Builder
					writeDocText(&c, cell.Content)
					b.WriteString(strings.TrimRight(c.String(), "\n"))
				}
				b.WriteByte('\n')
			}
		}
	}
}

func writeTabText(b *strings.Builder, tabs []docTab) {
	for _, t := range tabs {
		writeDocText(b, t.DocumentTab.Body.Content)
		writeTabText(b, t.ChildTabs)
	}
}

// GetDocument는 문서를 읽는다.
func (c *Client) GetDocument(ctx context.Context, id string) (*Document, error) {
	var r struct {
		ID         string   `json:"documentId"`
		Title      string   `json:"title"`
		RevisionID string   `json:"revisionId"`
		Tabs       []docTab `json:"tabs"`
	}
	if err := c.call(ctx, Docs, "GET", "documents/"+esc(id), qs("includeTabsContent", "true"), nil, &r); err != nil {
		return nil, err
	}
	var b strings.Builder
	writeTabText(&b, r.Tabs)
	return &Document{ID: r.ID, Title: r.Title, RevisionID: r.RevisionID, Text: b.String()}, nil
}

// CreateDocument는 빈 문서를 만든다.
func (c *Client) CreateDocument(ctx context.Context, title string) (*Document, error) {
	d := &Document{}
	return d, c.call(ctx, Docs, "POST", "documents", nil, map[string]any{"title": title}, d)
}

// InsertText는 글을 넣는다. index가 0이면 첫 탭(tabID를 주면 그 탭) 본문의 끝에 덧붙인다.
func (c *Client) InsertText(ctx context.Context, id, text, tabID string, index int) error {
	if text == "" {
		return errors.New("넣을 글이 비었습니다")
	}
	loc := map[string]any{}
	if tabID != "" {
		loc["tabId"] = tabID
	}
	insert := map[string]any{"text": text}
	if index > 0 {
		loc["index"] = index
		insert["location"] = loc
	} else {
		insert["endOfSegmentLocation"] = loc
	}
	body := map[string]any{"requests": []any{map[string]any{"insertText": insert}}}
	return c.call(ctx, Docs, "POST", "documents/"+esc(id)+":batchUpdate", nil, body, nil)
}
