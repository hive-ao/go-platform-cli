// @author Seok Kyun. Choi.
// @since 2026-07-13
package cli

import (
	"reflect"
	"testing"
)

func TestSplitAgentFlags(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		wantAgent bool
		wantRest  []string
	}{
		{"no flags", []string{"status"}, false, []string{"status"}},
		{"agent at front", []string{"--agent", "status"}, true, []string{"status"}},
		{"agent and json at tail", []string{"status", "--agent", "--json"}, true, []string{"status"}},
		{"json without agent", []string{"status", "--json"}, false, []string{"status"}},
		{"mixed with other flags", []string{"log", "--oneline", "--agent", "-5", "--json"}, true, []string{"log", "--oneline", "-5"}},
		{"empty args", []string{}, false, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			agent, rest := splitAgentFlags(c.args)
			if agent != c.wantAgent {
				t.Errorf("splitAgentFlags(%v) agent = %v, want %v", c.args, agent, c.wantAgent)
			}
			if !reflect.DeepEqual(rest, c.wantRest) {
				t.Errorf("splitAgentFlags(%v) rest = %v, want %v", c.args, rest, c.wantRest)
			}
		})
	}
}

func TestResolveAgentMode(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"agent present", []string{"--baseDir", ".", "status", "--agent"}, true},
		{"agent absent", []string{"--baseDir", ".", "status"}, false},
		{"agent on clone subcommand", []string{"clone", "--agent"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resolveAgentMode(c.args); got != c.want {
				t.Errorf("resolveAgentMode(%v) = %v, want %v", c.args, got, c.want)
			}
		})
	}
}
