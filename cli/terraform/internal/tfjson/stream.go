// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package tfjson reads terraform's machine-readable output: the -json UI
// stream of plan/apply, validate -json, output -json and show -json.
package tfjson

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
)

// Diagnostic is one terraform diagnostic. The source snippet is dropped — its
// "values" can carry variable values.
type Diagnostic struct {
	Severity string `json:"severity"`
	Summary  string `json:"summary"`
	Detail   string `json:"detail,omitempty"`
	Address  string `json:"address,omitempty"`
	Filename string `json:"filename,omitempty"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
}

// rawDiagnostic is terraform's diagnostic shape (stream and validate -json).
type rawDiagnostic struct {
	Severity string `json:"severity"`
	Summary  string `json:"summary"`
	Detail   string `json:"detail"`
	Address  string `json:"address"`
	Range    *struct {
		Filename string `json:"filename"`
		Start    struct {
			Line   int `json:"line"`
			Column int `json:"column"`
		} `json:"start"`
	} `json:"range"`
}

func (d rawDiagnostic) flatten() Diagnostic {
	out := Diagnostic{Severity: d.Severity, Summary: d.Summary, Detail: d.Detail, Address: d.Address}
	if d.Range != nil {
		out.Filename, out.Line, out.Column = d.Range.Filename, d.Range.Start.Line, d.Range.Start.Column
	}
	return out
}

// ResourceChange is one resource in a plan (planned_change, resource_drift) or
// an apply (apply_complete, apply_errored).
type ResourceChange struct {
	Address string `json:"address"`
	Action  string `json:"action"`
	Reason  string `json:"reason,omitempty"`
	// PreviousAddress is set for a moved resource.
	PreviousAddress string `json:"previous_address,omitempty"`
	// ID is the resource id terraform reports after apply (apply_complete).
	ID string `json:"id,omitempty"`
}

// OutputChange is one root module output in a plan or apply. Values are not
// kept: the stream carries them only for non-sensitive outputs, and
// `terraform-cli output` reads them with redaction.
type OutputChange struct {
	Name      string `json:"name"`
	Action    string `json:"action,omitempty"`
	Sensitive bool   `json:"sensitive"`
}

// Summary is what a plan or apply -json stream says.
type Summary struct {
	// Operation is change_summary's operation: plan, apply or destroy.
	Operation string `json:"operation"`
	Add       int    `json:"add"`
	Change    int    `json:"change"`
	Destroy   int    `json:"destroy"`
	Import    int    `json:"import"`
	// ResourceChanges are the planned_change messages.
	ResourceChanges []ResourceChange `json:"resource_changes"`
	// Drift are changes made outside terraform (resource_drift).
	Drift []ResourceChange `json:"resource_drift,omitempty"`
	// Applied and Failed are filled by apply (apply_complete, apply_errored).
	Applied []ResourceChange `json:"applied,omitempty"`
	Failed  []ResourceChange `json:"failed,omitempty"`
	Outputs []OutputChange   `json:"output_changes,omitempty"`
	// Diagnostics are all warnings and errors, in stream order.
	Diagnostics []Diagnostic `json:"diagnostics"`
	// TerraformVersion comes from the version message.
	TerraformVersion string `json:"terraform_version,omitempty"`
	// Other is any non-JSON line terraform printed (e.g. a flag error before
	// it switched to JSON). Kept for the error message, never shown on success.
	Other []string `json:"-"`
}

type streamResource struct {
	Addr string `json:"addr"`
}

type streamChange struct {
	Resource         streamResource  `json:"resource"`
	PreviousResource *streamResource `json:"previous_resource"`
	Action           string          `json:"action"`
	Reason           string          `json:"reason"`
	IDValue          string          `json:"id_value"`
}

type streamMessage struct {
	Type       string         `json:"type"`
	Terraform  string         `json:"terraform"`
	Change     *streamChange  `json:"change"`
	Hook       *streamChange  `json:"hook"`
	Diagnostic *rawDiagnostic `json:"diagnostic"`
	Changes    *struct {
		Add       int    `json:"add"`
		Change    int    `json:"change"`
		Import    int    `json:"import"`
		Remove    int    `json:"remove"`
		Operation string `json:"operation"`
	} `json:"changes"`
	Outputs map[string]struct {
		Sensitive bool   `json:"sensitive"`
		Action    string `json:"action"`
	} `json:"outputs"`
}

// ParseStream reads a terraform -json UI stream (one JSON object per line).
// Unknown message types are skipped, so newer terraform versions still parse.
func ParseStream(stream []byte) *Summary {
	s := &Summary{ResourceChanges: []ResourceChange{}, Diagnostics: []Diagnostic{}}
	sc := bufio.NewScanner(bytes.NewReader(stream))
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var m streamMessage
		if !strings.HasPrefix(line, "{") || json.Unmarshal([]byte(line), &m) != nil {
			s.Other = append(s.Other, line)
			continue
		}
		switch m.Type {
		case "version":
			s.TerraformVersion = m.Terraform
		case "planned_change":
			if m.Change != nil {
				s.ResourceChanges = append(s.ResourceChanges, m.Change.toChange())
			}
		case "resource_drift":
			if m.Change != nil {
				s.Drift = append(s.Drift, m.Change.toChange())
			}
		case "apply_complete":
			if m.Hook != nil {
				s.Applied = append(s.Applied, m.Hook.toChange())
			}
		case "apply_errored":
			if m.Hook != nil {
				s.Failed = append(s.Failed, m.Hook.toChange())
			}
		case "change_summary":
			if m.Changes != nil {
				s.Operation = m.Changes.Operation
				s.Add, s.Change, s.Destroy, s.Import = m.Changes.Add, m.Changes.Change, m.Changes.Remove, m.Changes.Import
			}
		case "outputs":
			s.Outputs = s.Outputs[:0]
			for _, name := range sortedKeys(m.Outputs) {
				o := m.Outputs[name]
				s.Outputs = append(s.Outputs, OutputChange{Name: name, Action: o.Action, Sensitive: o.Sensitive})
			}
		case "diagnostic":
			if m.Diagnostic != nil {
				s.Diagnostics = append(s.Diagnostics, m.Diagnostic.flatten())
			}
		}
	}
	return s
}

func (c *streamChange) toChange() ResourceChange {
	rc := ResourceChange{Address: c.Resource.Addr, Action: c.Action, Reason: c.Reason, ID: c.IDValue}
	if c.PreviousResource != nil {
		rc.PreviousAddress = c.PreviousResource.Addr
	}
	return rc
}

// Errors returns the error diagnostics.
func Errors(diags []Diagnostic) []Diagnostic {
	var out []Diagnostic
	for _, d := range diags {
		if d.Severity == "error" {
			out = append(out, d)
		}
	}
	return out
}
