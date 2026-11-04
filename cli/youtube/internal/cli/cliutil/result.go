// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/config"
	"github.com/hive-ao/go-platform-cli/cli/youtube/internal/output"
)

// Meta carries pagination info for agent-mode list responses.
type Meta struct {
	Total   int `json:"total,omitempty"`
	Page    int `json:"page,omitempty"`
	PerPage int `json:"per_page,omitempty"`
}

type successEnvelope struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
	Meta   *Meta  `json:"meta,omitempty"`
}

// WriteResult renders a successful command result. In agent mode it wraps
// data (and meta, when given) in the {"status":"success",...} envelope and
// always emits JSON, ignoring cfg.Output.Format. Otherwise it defers to
// output.Write using the configured format.
func WriteResult(w io.Writer, cfg *config.Config, data any, meta *Meta) error {
	if !cfg.Agent.Enabled {
		return output.Write(w, output.Format(cfg.Output.Format), data)
	}

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(successEnvelope{Status: "success", Data: data, Meta: meta})
}

// listResult renders as a table in human mode and as {key: items} in
// JSON/YAML, so every list command has the same shape.
type listResult struct {
	key   string
	items any
	head  []string
	rows  [][]string
}

// List builds the result of a list command: items go under key in JSON/YAML,
// head/rows are the human table.
func List(key string, items any, head []string, rows [][]string) any {
	return listResult{key: key, items: items, head: head, rows: rows}
}

// Header implements output.Tabler.
func (l listResult) Header() []string { return l.head }

// Rows implements output.Tabler.
func (l listResult) Rows() [][]string { return l.rows }

// MarshalJSON implements json.Marshaler.
func (l listResult) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{l.key: l.items})
}

// MarshalYAML implements yaml.Marshaler via the JSON shape.
func (l listResult) MarshalYAML() (any, error) { return viaJSON(map[string]any{l.key: l.items}) }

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
