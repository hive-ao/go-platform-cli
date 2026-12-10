// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"encoding/json"
	"io"

	"github.com/hive-ao/go-platform-cli/cli/notion/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/notion"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// Meta는 --agent 목록 응답의 부가 정보다.
type Meta = agent.Meta

// WriteResult는 성공 결과를 쓴다. 에이전트 모드면 {"status":"success"} 봉투의 JSON이고,
// 아니면 설정된 형식(human·json·yaml)이다.
func WriteResult(w io.Writer, cfg *config.Config, data any, meta *Meta) error {
	if cfg.Agent.Enabled {
		return agent.WriteSuccess(w, data, meta)
	}
	return output.Write(w, output.Format(cfg.Output.Format), data, output.YAMLViaJSON())
}

// ListData는 목록 결과다. JSON·YAML은 Notion 객체를 그대로, human은 요약 표다.
type ListData struct {
	Object     string            `json:"object"`
	Results    []json.RawMessage `json:"results"`
	HasMore    bool              `json:"has_more"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

// NewListData는 notion.List를 ListData로 옮긴다.
func NewListData(l *notion.List) ListData {
	return ListData{Object: "list", Results: l.Results, HasMore: l.HasMore, NextCursor: l.NextCursor}
}

// Header는 output.Tabler다.
func (d ListData) Header() []string {
	return []string{"OBJECT", "ID", "TYPE", "TITLE", "EDITED"}
}

// Rows는 output.Tabler다.
func (d ListData) Rows() [][]string {
	rows := make([][]string, 0, len(d.Results))
	for _, r := range d.Results {
		s := notion.Summarize(r)
		rows = append(rows, []string{s.Object, s.ID, s.Type, s.Title, s.LastEdited})
	}
	return rows
}

// ListMeta는 목록의 --agent meta다.
func ListMeta(l *notion.List) *Meta { return &Meta{Total: len(l.Results), Truncated: l.HasMore} }
