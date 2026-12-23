// @author Seok Kyun. Choi.
// @since 2026-12-23
package google

import (
	"context"
	"strings"
)

// Presentation은 프레젠테이션의 제목과 슬라이드별 글이다.
type Presentation struct {
	ID     string  `json:"presentationId"`
	Title  string  `json:"title"`
	Slides []Slide `json:"slides"`
}

// Slide는 슬라이드 하나다.
type Slide struct {
	ID   string `json:"objectId"`
	Text string `json:"text"`
}

type slideText struct {
	TextElements []struct {
		TextRun *struct {
			Content string `json:"content"`
		} `json:"textRun"`
	} `json:"textElements"`
}

type pageElement struct {
	Shape *struct {
		Text *slideText `json:"text"`
	} `json:"shape"`
	Table *struct {
		TableRows []struct {
			TableCells []struct {
				Text *slideText `json:"text"`
			} `json:"tableCells"`
		} `json:"tableRows"`
	} `json:"table"`
	Group *struct {
		Children []pageElement `json:"children"`
	} `json:"elementGroup"`
}

func writeSlideText(b *strings.Builder, t *slideText) {
	if t == nil {
		return
	}
	for _, e := range t.TextElements {
		if e.TextRun != nil {
			b.WriteString(e.TextRun.Content)
		}
	}
}

func writeElements(b *strings.Builder, els []pageElement) {
	for _, el := range els {
		if el.Shape != nil {
			writeSlideText(b, el.Shape.Text)
		}
		if el.Table != nil {
			for _, row := range el.Table.TableRows {
				for _, cell := range row.TableCells {
					writeSlideText(b, cell.Text)
				}
			}
		}
		if el.Group != nil {
			writeElements(b, el.Group.Children)
		}
	}
}

// GetPresentation은 프레젠테이션을 읽는다.
func (c *Client) GetPresentation(ctx context.Context, id string) (*Presentation, error) {
	var r struct {
		ID     string `json:"presentationId"`
		Title  string `json:"title"`
		Slides []struct {
			ID       string        `json:"objectId"`
			Elements []pageElement `json:"pageElements"`
		} `json:"slides"`
	}
	if err := c.call(ctx, Slides, "GET", "presentations/"+esc(id), nil, nil, &r); err != nil {
		return nil, err
	}
	p := &Presentation{ID: r.ID, Title: r.Title, Slides: []Slide{}}
	for _, s := range r.Slides {
		var b strings.Builder
		writeElements(&b, s.Elements)
		p.Slides = append(p.Slides, Slide{ID: s.ID, Text: b.String()})
	}
	return p, nil
}

// CreatePresentation은 새 프레젠테이션을 만든다.
func (c *Client) CreatePresentation(ctx context.Context, title string) (*Presentation, error) {
	p := &Presentation{Slides: []Slide{}}
	var r struct {
		ID    string `json:"presentationId"`
		Title string `json:"title"`
	}
	err := c.call(ctx, Slides, "POST", "presentations", nil, map[string]any{"title": title}, &r)
	p.ID, p.Title = r.ID, r.Title
	return p, err
}

// ReplaceAllText는 모든 슬라이드에서 find를 replace로 바꾸고 바뀐 곳의 수를 돌려준다.
func (c *Client) ReplaceAllText(ctx context.Context, id, find, replace string, matchCase bool) (int, error) {
	body := map[string]any{"requests": []any{map[string]any{"replaceAllText": map[string]any{
		"containsText": map[string]any{"text": find, "matchCase": matchCase},
		"replaceText":  replace,
	}}}}
	var r struct {
		Replies []struct {
			ReplaceAllText struct {
				Occurrences int `json:"occurrencesChanged"`
			} `json:"replaceAllText"`
		} `json:"replies"`
	}
	if err := c.call(ctx, Slides, "POST", "presentations/"+esc(id)+":batchUpdate", nil, body, &r); err != nil {
		return 0, err
	}
	n := 0
	for _, rep := range r.Replies {
		n += rep.ReplaceAllText.Occurrences
	}
	return n, nil
}
