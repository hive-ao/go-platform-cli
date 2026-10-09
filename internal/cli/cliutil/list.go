// @author Seok Kyun. Choi.
// @since 2026-10-09
package cliutil

import "encoding/json"

// List is a list result that renders as a table in human format and as
// {"<Key>": [...]} in JSON/YAML/agent mode. It implements output.Tabler.
type List[T any] struct {
	Key   string
	Items []T
	Head  []string
	Row   func(T) []string
}

// Header implements output.Tabler.
func (l List[T]) Header() []string { return l.Head }

// Rows implements output.Tabler.
func (l List[T]) Rows() [][]string {
	rows := make([][]string, 0, len(l.Items))
	for _, it := range l.Items {
		rows = append(rows, l.Row(it))
	}
	return rows
}

func (l List[T]) items() []T {
	if l.Items == nil {
		return []T{}
	}
	return l.Items
}

// MarshalJSON renders {"<Key>": items}.
func (l List[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string][]T{l.Key: l.items()})
}

// MarshalYAML renders {"<Key>": items} (yaml.v3 Marshaler).
func (l List[T]) MarshalYAML() (any, error) {
	return map[string][]T{l.Key: l.items()}, nil
}

// Meta returns the agent-mode meta for the list.
func (l List[T]) Meta() *Meta { return &Meta{Total: len(l.Items)} }
