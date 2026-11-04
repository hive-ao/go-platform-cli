// @author Seok Kyun. Choi.
// @since 2026-11-04
package tfjson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// Redacted replaces a sensitive value — the same words terraform's own human
// output uses.
const Redacted = "(sensitive value)"

// maskPairs are terraform JSON keys whose sibling describes which parts are
// sensitive (true, or an object/array mirroring the value).
var maskPairs = [][2]string{
	{"values", "sensitive_values"},
	{"before", "before_sensitive"},
	{"after", "after_sensitive"},
}

// Decode parses terraform JSON keeping numbers exact (json.Number).
func Decode(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("terraform JSON 출력을 읽지 못했습니다: %w", err)
	}
	return v, nil
}

// Redact replaces sensitive values in show -json output (state or plan) and
// output -json, in place, and returns v. terraform prints them in plain text in
// JSON; terraform-cli hides them unless --show-sensitive is given.
//
// What is covered: values/sensitive_values (state, planned_values,
// prior_state), before/after with *_sensitive (resource_changes,
// output_changes, resource_drift), anything with "sensitive": true (outputs,
// variable declarations — their value, default and constant expression), and
// the plan's top-level variables whose declaration is sensitive. A value
// terraform itself does not mark sensitive (e.g. a provider attribute derived
// from a secret) is not hidden.
func Redact(v any) any {
	if root, ok := v.(map[string]any); ok {
		redactPlanVariables(root)
	}
	walk(v)
	return v
}

func walk(v any) {
	switch n := v.(type) {
	case map[string]any:
		for _, p := range maskPairs {
			if mask, ok := n[p[1]]; ok {
				if val, ok := n[p[0]]; ok {
					n[p[0]] = applyMask(val, mask)
				}
			}
		}
		if s, _ := n["sensitive"].(bool); s {
			for _, k := range []string{"value", "default"} {
				if val, ok := n[k]; ok && val != nil {
					n[k] = Redacted
				}
			}
			if expr, ok := n["expression"].(map[string]any); ok {
				if _, ok := expr["constant_value"]; ok {
					expr["constant_value"] = Redacted
				}
			}
		}
		for _, child := range n {
			walk(child)
		}
	case []any:
		for _, child := range n {
			walk(child)
		}
	}
}

func applyMask(val, mask any) any {
	if val == nil {
		return nil
	}
	switch m := mask.(type) {
	case bool:
		if m {
			return Redacted
		}
	case map[string]any:
		if obj, ok := val.(map[string]any); ok {
			for k, sub := range m {
				if child, ok := obj[k]; ok {
					obj[k] = applyMask(child, sub)
				}
			}
		}
	case []any:
		if arr, ok := val.([]any); ok {
			for i := range arr {
				if i < len(m) {
					arr[i] = applyMask(arr[i], m[i])
				}
			}
		}
	}
	return val
}

// redactPlanVariables hides plan "variables" values whose root module
// declaration says sensitive — the plan stores them as {"value": …} without a
// flag of their own.
func redactPlanVariables(root map[string]any) {
	vars, ok := root["variables"].(map[string]any)
	if !ok {
		return
	}
	cfg, _ := root["configuration"].(map[string]any)
	mod, _ := cfg["root_module"].(map[string]any)
	decls, _ := mod["variables"].(map[string]any)
	for name, v := range vars {
		decl, _ := decls[name].(map[string]any)
		if s, _ := decl["sensitive"].(bool); !s {
			continue
		}
		if obj, ok := v.(map[string]any); ok {
			if _, ok := obj["value"]; ok {
				obj["value"] = Redacted
			}
		}
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
