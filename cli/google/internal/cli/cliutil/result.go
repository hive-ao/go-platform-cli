// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/hive-ao/go-platform-cli/pkg/agent"

	"github.com/hive-ao/go-platform-cli/cli/google/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// Meta carries pagination info for agent-mode list responses.
type Meta = agent.Meta

// WriteResult renders a successful command result. In agent mode it wraps
// data (and meta, when given) in the {"status":"success",...} envelope and
// always emits JSON, ignoring cfg.Output.Format. Otherwise it defers to
// output.Write using the configured format.
func WriteResult(w io.Writer, cfg *config.Config, data any, meta *Meta) error {
	if !cfg.Agent.Enabled {
		return output.Write(w, output.Format(cfg.Output.Format), data)
	}

	return agent.WriteSuccess(w, data, meta)
}

// listResult renders as a table in human mode and as {key: items} in
// JSON/YAML, so every list command has the same shape.
type listResult struct {
	key   string
	items any
	next  string
	head  []string
	rows  [][]string
}

// List builds the result of a list command: items go under key in JSON/YAML,
// head/rows are the human table.
func List(key string, items any, head []string, rows [][]string) any {
	return listResult{key: key, items: items, head: head, rows: rows}
}

// ListPage는 List에 다음 쪽 토큰을 더한 것이다. next가 비어 있지 않으면 JSON/YAML에
// nextPageToken으로 실리고, 사람용 표 아래에도 안내가 붙는다.
func ListPage(key string, items any, next string, head []string, rows [][]string) any {
	return listResult{key: key, items: items, next: next, head: head, rows: rows}
}

func (l listResult) obj() map[string]any {
	m := map[string]any{l.key: l.items}
	if l.next != "" {
		m["nextPageToken"] = l.next
	}
	return m
}

// Header implements output.Tabler.
func (l listResult) Header() []string { return l.head }

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string {
	if l.next == "" {
		return l.rows
	}
	return append(append([][]string{}, l.rows...), []string{"(다음 쪽)", "--page-token " + l.next})
}

// MarshalJSON implements json.Marshaler.
func (l listResult) MarshalJSON() ([]byte, error) {
	return json.Marshal(l.obj())
}

// MarshalYAML implements yaml.Marshaler via the JSON shape.
func (l listResult) MarshalYAML() (any, error) { return viaJSON(l.obj()) }

// viewResult renders as a table in human mode and as obj in JSON/YAML.
type viewResult struct {
	obj  any
	head []string
	rows [][]string
}

// Table builds a result whose JSON/YAML form is obj itself and whose human
// form is the given table.
func Table(obj any, head []string, rows [][]string) any {
	return viewResult{obj: obj, head: head, rows: rows}
}

// View builds the result of a single-object command; kv is alternating
// label, value pairs for the human table.
func View(obj any, kv ...string) any {
	v := viewResult{obj: obj, head: []string{"FIELD", "VALUE"}}
	for i := 0; i+1 < len(kv); i += 2 {
		v.rows = append(v.rows, []string{kv[i], oneLine(kv[i+1])})
	}
	return v
}

// Header implements output.Tabler.
func (v viewResult) Header() []string { return v.head }

// Rows implements output.Tabler.
func (v viewResult) Rows() [][]string { return v.rows }

// MarshalJSON implements json.Marshaler.
func (v viewResult) MarshalJSON() ([]byte, error) { return json.Marshal(v.obj) }

// MarshalYAML implements yaml.Marshaler via the JSON shape.
func (v viewResult) MarshalYAML() (any, error) { return viaJSON(v.obj) }

func viaJSON(v any) (any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	err = json.Unmarshal(data, &out)
	return out, err
}

// Cell shortens s to n runes for a table cell and folds line breaks.
func Cell(s string, n int) string {
	s = oneLine(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " ")), " ")
}
