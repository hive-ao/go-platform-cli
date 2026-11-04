// @author Seok Kyun. Choi.
// @since 2026-07-12
package label

import (
	"testing"

	"github.com/spf13/pflag"
	"github.com/xanzy/go-gitlab"

	"github.com/hive-ao/go-platform-cli/cli/gitlab/internal/config"
)

func newTestFlags(t *testing.T, project, group string) *pflag.FlagSet {
	t.Helper()
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String("project", "", "")
	fs.String("group", "", "")
	if project != "" {
		if err := fs.Set("project", project); err != nil {
			t.Fatalf("--project 설정 실패: %v", err)
		}
	}
	if group != "" {
		if err := fs.Set("group", group); err != nil {
			t.Fatalf("--group 설정 실패: %v", err)
		}
	}
	return fs
}

func TestResolveScope(t *testing.T) {
	t.Setenv("GITLAB_CLI_PROJECT", "")

	tests := []struct {
		name        string
		project     string
		group       string
		defaultGrp  string
		wantProject string
		wantGroup   string
		wantErr     bool
	}{
		{name: "--project 지정", project: "org/repo", wantProject: "org/repo"},
		{name: "--group 지정", group: "org", wantGroup: "org"},
		{name: "둘 다 없으면 config 기본 그룹 사용", defaultGrp: "default-org", wantGroup: "default-org"},
		{name: "아무것도 없으면 에러", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{Project: config.Project{DefaultGroup: tt.defaultGrp}}
			flags := newTestFlags(t, tt.project, tt.group)

			got, err := resolveScope(cfg, flags)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("에러를 기대했지만 nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("예기치 않은 에러: %v", err)
			}
			if got.Project != tt.wantProject {
				t.Errorf("scope.Project = %q, want %q", got.Project, tt.wantProject)
			}
			if got.Group != tt.wantGroup {
				t.Errorf("scope.Group = %q, want %q", got.Group, tt.wantGroup)
			}
		})
	}
}

func TestNewLabelResultFromProject(t *testing.T) {
	l := &gitlab.Label{
		Name:                   "bug",
		Color:                  "#FF0000",
		Description:            "버그",
		Priority:               1,
		OpenIssuesCount:        3,
		ClosedIssuesCount:      5,
		OpenMergeRequestsCount: 2,
	}
	got := newLabelResultFromProject(l)

	if got.Name != "bug" || got.Color != "#FF0000" || got.Description != "버그" {
		t.Errorf("newLabelResultFromProject() = %+v, 기본 필드 불일치", got)
	}
	if got.Priority != 1 || got.OpenIssuesCount != 3 || got.ClosedIssuesCount != 5 || got.OpenMergeRequestsCount != 2 {
		t.Errorf("newLabelResultFromProject() = %+v, 카운트 필드 불일치", got)
	}
}

func TestNewLabelResultFromGroup(t *testing.T) {
	l := &gitlab.GroupLabel{
		Name:     "enhancement",
		Color:    "#00FF00",
		Priority: 2,
	}
	got := newLabelResultFromGroup(l)

	if got.Name != "enhancement" || got.Color != "#00FF00" || got.Priority != 2 {
		t.Errorf("newLabelResultFromGroup() = %+v, want Name=enhancement Color=#00FF00 Priority=2", got)
	}
}

func TestLabelListResult(t *testing.T) {
	l := labelListResult{
		{Name: "bug", Color: "#FF0000", Description: "버그", Priority: 1},
	}

	wantHeader := []string{"NAME", "COLOR", "DESCRIPTION", "PRIORITY"}
	gotHeader := l.Header()
	if len(gotHeader) != len(wantHeader) {
		t.Fatalf("Header() 길이 = %d, want %d", len(gotHeader), len(wantHeader))
	}
	for i, h := range wantHeader {
		if gotHeader[i] != h {
			t.Errorf("Header()[%d] = %q, want %q", i, gotHeader[i], h)
		}
	}

	rows := l.Rows()
	if len(rows) != 1 {
		t.Fatalf("Rows() 길이 = %d, want 1", len(rows))
	}
	if rows[0][0] != "bug" || rows[0][3] != "1" {
		t.Errorf("Rows()[0] = %v, want [bug ... 1]", rows[0])
	}
}
