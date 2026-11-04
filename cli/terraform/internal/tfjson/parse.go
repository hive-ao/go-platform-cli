// @author Seok Kyun. Choi.
// @since 2026-11-04
package tfjson

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Validate is validate -json output.
type Validate struct {
	Valid        bool         `json:"valid"`
	ErrorCount   int          `json:"error_count"`
	WarningCount int          `json:"warning_count"`
	Diagnostics  []Diagnostic `json:"diagnostics"`
}

// ParseValidate reads validate -json output.
func ParseValidate(raw []byte) (*Validate, error) {
	var v struct {
		Valid        bool            `json:"valid"`
		ErrorCount   int             `json:"error_count"`
		WarningCount int             `json:"warning_count"`
		Diagnostics  []rawDiagnostic `json:"diagnostics"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("terraform validate -json 출력을 읽지 못했습니다: %w", err)
	}
	out := &Validate{Valid: v.Valid, ErrorCount: v.ErrorCount, WarningCount: v.WarningCount, Diagnostics: []Diagnostic{}}
	for _, d := range v.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, d.flatten())
	}
	return out, nil
}

// Output is one root module output from output -json.
type Output struct {
	Name      string `json:"name"`
	Sensitive bool   `json:"sensitive"`
	Type      any    `json:"type"`
	Value     any    `json:"value"`
	// Redacted is true when Value was replaced by Redacted.
	Redacted bool `json:"redacted,omitempty"`
}

// ParseOutputs reads output -json (all outputs), sorted by name. Sensitive
// values are replaced by Redacted unless showSensitive.
func ParseOutputs(raw []byte, showSensitive bool) ([]Output, error) {
	var m map[string]struct {
		Sensitive bool `json:"sensitive"`
		Type      any  `json:"type"`
		Value     any  `json:"value"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("terraform output -json 출력을 읽지 못했습니다: %w", err)
	}
	out := make([]Output, 0, len(m))
	for _, name := range sortedKeys(m) {
		o := m[name]
		item := Output{Name: name, Sensitive: o.Sensitive, Type: o.Type, Value: o.Value}
		if o.Sensitive && !showSensitive {
			item.Value, item.Redacted = Redacted, true
		}
		out = append(out, item)
	}
	return out, nil
}

// Workspace is one line of workspace list.
type Workspace struct {
	Name    string `json:"name"`
	Current bool   `json:"current"`
}

// ParseWorkspaces reads workspace list text ("* default\n  dev\n").
func ParseWorkspaces(raw []byte) []Workspace {
	out := []Workspace{}
	for _, line := range Lines(raw) {
		current := strings.HasPrefix(line, "*")
		name := strings.TrimSpace(strings.TrimPrefix(line, "*"))
		if name == "" {
			continue
		}
		out = append(out, Workspace{Name: name, Current: current})
	}
	return out
}

// Lines returns the non-empty lines of raw, right-trimmed.
func Lines(raw []byte) []string {
	out := []string{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		if line := strings.TrimRight(sc.Text(), " \t\r"); strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}

// FindResource returns the resource or resource instance at address in decoded
// show -json state output (values.root_module and its child_modules), or nil.
func FindResource(state any, address string) map[string]any {
	root, _ := state.(map[string]any)
	values, _ := root["values"].(map[string]any)
	mod, _ := values["root_module"].(map[string]any)
	return findInModule(mod, address)
}

func findInModule(mod map[string]any, address string) map[string]any {
	if mod == nil {
		return nil
	}
	if rs, ok := mod["resources"].([]any); ok {
		for _, r := range rs {
			if res, ok := r.(map[string]any); ok && res["address"] == address {
				return res
			}
		}
	}
	if children, ok := mod["child_modules"].([]any); ok {
		for _, c := range children {
			if child, ok := c.(map[string]any); ok {
				if found := findInModule(child, address); found != nil {
					return found
				}
			}
		}
	}
	return nil
}
