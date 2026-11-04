// @author Seok Kyun. Choi.
// @since 2026-10-24
package actions

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func parseFlags(t *testing.T, args ...string) updatePlan {
	t.Helper()
	cmd := newPermissionUpdateCmd()
	if err := cmd.ParseFlags(args); err != nil {
		t.Fatalf("ParseFlags(%v) = %v", args, err)
	}
	p, err := planUpdate(cmd.Flags())
	if err != nil {
		t.Fatalf("planUpdate(%v) = %v", args, err)
	}
	return p
}

func TestPlanUpdateSelectsAPIs(t *testing.T) {
	tests := []struct {
		args                            []string
		permissions, selected, defaults bool
	}{
		{[]string{"--enabled=false"}, true, false, false},
		{[]string{"--allowed-actions", "local_only"}, true, false, false},
		{[]string{"--allowed-actions", "selected", "--patterns-allowed", "a/b@*"}, true, true, false},
		{[]string{"--verified-allowed"}, false, true, false},
		{[]string{"--default-workflow-permissions", "read"}, false, false, true},
		{[]string{"--can-approve-pull-request-reviews=false"}, false, false, true},
		{[]string{"--enabled", "--default-workflow-permissions", "write"}, true, false, true},
	}
	for _, tt := range tests {
		p := parseFlags(t, tt.args...)
		if p.permissions != tt.permissions || p.selected != tt.selected || p.defaults != tt.defaults {
			t.Errorf("%v → permissions=%t selected=%t defaults=%t, want %t %t %t", tt.args, p.permissions, p.selected, p.defaults, tt.permissions, tt.selected, tt.defaults)
		}
	}
}

func TestPlanUpdateKeepsFalseValues(t *testing.T) {
	p := parseFlags(t, "--enabled=false", "--can-approve-pull-request-reviews=false")
	if p.enabled == nil || *p.enabled {
		t.Errorf("enabled = %v, want pointer to false", p.enabled)
	}
	if p.canApprove == nil || *p.canApprove {
		t.Errorf("canApprove = %v, want pointer to false", p.canApprove)
	}
}

func TestPlanUpdateErrors(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{nil, "바꿀 항목이 없습니다"},
		{[]string{"--allowed-actions", "some"}, "--allowed-actions"},
		{[]string{"--default-workflow-permissions", "admin"}, "--default-workflow-permissions"},
		{[]string{"--allowed-actions", "all", "--verified-allowed"}, "selected일 때만"},
	}
	for _, tt := range tests {
		cmd := newPermissionUpdateCmd()
		if err := cmd.ParseFlags(tt.args); err != nil {
			t.Fatalf("ParseFlags(%v) = %v", tt.args, err)
		}
		_, err := planUpdate(cmd.Flags())
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("planUpdate(%v) err = %v, want contains %q", tt.args, err, tt.want)
		}
	}
}

func TestPermissionResultString(t *testing.T) {
	r := permissionResult{
		Enabled:                    true,
		AllowedActions:             "selected",
		Selected:                   &selectedActions{GithubOwnedAllowed: true, PatternsAllowed: []string{"a/b@*", "c/d@v1"}},
		DefaultWorkflowPermissions: "read",
	}
	s := r.String()
	for _, want := range []string{"selected", "a/b@*, c/d@v1", "read"} {
		if !strings.Contains(s, want) {
			t.Errorf("String() missing %q:\n%s", want, s)
		}
	}
}

var _ = cobra.Command{}
