// @author Seok Kyun. Choi.
// @since 2026-12-10
package cliutil

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/hive-ao/go-platform-cli/cli/msgraph/internal/config"
	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/msgraph"
	"github.com/hive-ao/go-platform-cli/pkg/output"
)

// Meta carries pagination info for agent-mode list responses.
type Meta = agent.Meta

// WriteResult renders a successful result. Agent mode wraps data in the
// success envelope and always emits JSON.
func WriteResult(w io.Writer, cfg *config.Config, data any, meta *Meta) error {
	if data == nil { // the command already wrote its raw output
		return nil
	}
	if !cfg.Agent.Enabled {
		return output.Write(w, output.Format(cfg.Output.Format), data)
	}
	return agent.WriteSuccess(w, data, meta)
}

// Col is one column of a list table: a header and a dotted path into the
// object ("from.emailAddress.address"), cut to Width runes when Width > 0.
type Col struct {
	Head  string
	Path  string
	Width int
}

// Get reads a dotted path out of an object as text.
func Get(o msgraph.Object, path string) string {
	var cur any = o
	for _, p := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return ""
		}
		cur = m[p]
	}
	switch v := cur.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case float64:
		b, _ := json.Marshal(v)
		return string(b)
	}
	b, _ := json.Marshal(cur)
	return string(b)
}

// ListOf renders items as {key: items} in JSON/YAML and as a table of cols
// for people.
func ListOf(key string, items []msgraph.Object, cols []Col) any {
	head := make([]string, len(cols))
	for i, c := range cols {
		head[i] = c.Head
	}
	rows := make([][]string, 0, len(items))
	for _, it := range items {
		row := make([]string, len(cols))
		for i, c := range cols {
			v := Get(it, c.Path)
			if c.Width > 0 {
				v = Cell(v, c.Width)
			} else {
				v = oneLine(v)
			}
			row[i] = v
		}
		rows = append(rows, row)
	}
	return List(key, items, head, rows)
}

// ViewOf renders one object: the object itself in JSON/YAML, the listed
// fields as FIELD/VALUE rows for people.
func ViewOf(o msgraph.Object, fields ...Col) any {
	kv := make([]string, 0, len(fields)*2)
	for _, f := range fields {
		v := Get(o, f.Path)
		if f.Width > 0 {
			v = Cell(v, f.Width)
		}
		kv = append(kv, f.Head, v)
	}
	return View(o, kv...)
}

type listResult struct {
	key   string
	items any
	head  []string
	rows  [][]string
}

// List builds a list result: items under key in JSON/YAML, a table for people.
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

type viewResult struct {
	obj  any
	head []string
	rows [][]string
}

// View builds a single-object result; kv is label, value pairs for people.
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

// Done is the result of a command that has no object to show.
func Done(action string, kv ...string) any {
	m := map[string]any{"ok": true, "action": action}
	rows := []string{"ACTION", action}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
		rows = append(rows, strings.ToUpper(kv[i]), kv[i+1])
	}
	return View(m, rows...)
}
