// @author Seok Kyun. Choi.
// @since 2026-12-23

package cliutil

import (
	"encoding/json"
	"strings"
)

type viewResult struct {
	obj  any
	head []string
	rows [][]string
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

func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " ")), " ")
}
