// @author Seok Kyun. Choi.
// @since 2026-10-20
package workflow

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseWorkflowArg(t *testing.T) {
	tests := []struct {
		in      string
		id      int64
		file    string
		wantErr bool
	}{
		{in: "123456", id: 123456},
		{in: "deploy.yml", file: "deploy.yml"},
		{in: "ci.yaml", file: "ci.yaml"},
		{in: "123.yml", file: "123.yml"},
		{in: "0", wantErr: true},
		{in: "-5", wantErr: true},
		{in: "  ", wantErr: true},
	}
	for _, tt := range tests {
		id, file, err := parseWorkflowArg(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("parseWorkflowArg(%q) err = %v, wantErr %v", tt.in, err, tt.wantErr)
			continue
		}
		if id != tt.id || file != tt.file {
			t.Errorf("parseWorkflowArg(%q) = (%d, %q), want (%d, %q)", tt.in, id, file, tt.id, tt.file)
		}
	}
}

func TestParseInputs(t *testing.T) {
	got, err := parseInputs([]string{"env=prod", "query=a=b", "empty="})
	if err != nil {
		t.Fatalf("parseInputs err = %v", err)
	}
	want := map[string]string{"env": "prod", "query": "a=b", "empty": ""}
	if len(got) != len(want) {
		t.Fatalf("parseInputs = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("inputs[%q] = %v, want %q", k, got[k], v)
		}
	}

	if got, err := parseInputs(nil); err != nil || got != nil {
		t.Errorf("parseInputs(nil) = (%v, %v), want (nil, nil)", got, err)
	}

	for _, bad := range [][]string{{"noequals"}, {"=value"}, {"a=1", "a=2"}} {
		if _, err := parseInputs(bad); err == nil {
			t.Errorf("parseInputs(%q) err = nil, want error", bad)
		}
	}
}

func TestRunsURL(t *testing.T) {
	tests := []struct {
		host, file, want string
	}{
		{"", "deploy.yml", "https://github.com/o/r/actions/workflows/deploy.yml"},
		{"", "", "https://github.com/o/r/actions"},
		{"https://ghe.example.com/", "", "https://ghe.example.com/o/r/actions"},
		{"https://ghe.example.com/api/v3/", "ci.yml", "https://ghe.example.com/o/r/actions/workflows/ci.yml"},
	}
	for _, tt := range tests {
		if got := runsURL(tt.host, "o", "r", tt.file); got != tt.want {
			t.Errorf("runsURL(%q, %q) = %q, want %q", tt.host, tt.file, got, tt.want)
		}
	}
}

// Validation must fail before config/network access, so these run offline.
func TestRunCmd_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"ref missing", []string{"deploy.yml"}, "--ref"},
		{"ref blank", []string{"deploy.yml", "--ref", " "}, "--ref"},
		{"bad input", []string{"deploy.yml", "--ref", "main", "--input", "oops"}, "KEY=VALUE"},
		{"bad id", []string{"0", "--ref", "main"}, "양수"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newRunCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(&bytes.Buffer{})
			cmd.SetErr(&bytes.Buffer{})
			err := cmd.Execute()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestToggleCmdUse(t *testing.T) {
	if got := newToggleCmd(true).Name(); got != "enable" {
		t.Errorf("enable name = %q", got)
	}
	if got := newToggleCmd(false).Name(); got != "disable" {
		t.Errorf("disable name = %q", got)
	}
	cmd := newToggleCmd(true)
	cmd.SetArgs([]string{"0"})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	if err := cmd.Execute(); err == nil {
		t.Error("enable 0 err = nil, want error")
	}
}
