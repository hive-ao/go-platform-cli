// @author Seok Kyun. Choi.
// @since 2026-07-12
package issue

import (
	"testing"
	"time"

	"github.com/xanzy/go-gitlab"
)

func TestParseIID(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "정상 숫자", input: "42", want: 42},
		{name: "음수도 허용", input: "-1", want: -1},
		{name: "빈 문자열은 에러", input: "", wantErr: true},
		{name: "문자 섞인 값은 에러", input: "abc", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseIID(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseIID(%q) 에러를 기대했지만 nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseIID(%q) 예기치 않은 에러: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("parseIID(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestProjectPathFromIssue(t *testing.T) {
	tests := []struct {
		name string
		refs *gitlab.IssueReferences
		want string
	}{
		{name: "References가 nil이면 빈 문자열", refs: nil, want: ""},
		{name: "group/project#42", refs: &gitlab.IssueReferences{Full: "group/project#42"}, want: "group/project"},
		{name: "하위그룹 포함", refs: &gitlab.IssueReferences{Full: "group/sub/project#7"}, want: "group/sub/project"},
		{name: "# 없으면 원본 그대로", refs: &gitlab.IssueReferences{Full: "no-hash-here"}, want: "no-hash-here"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issue := &gitlab.Issue{References: tt.refs}
			if got := projectPathFromIssue(issue); got != tt.want {
				t.Errorf("projectPathFromIssue() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewIssueResult(t *testing.T) {
	const dateFormat = "2006-01-02"

	t.Run("Author가 nil이면 빈 문자열", func(t *testing.T) {
		issue := &gitlab.Issue{IID: 1, Title: "제목", State: "opened"}
		got := newIssueResult(issue, dateFormat)
		if got.Author != "" {
			t.Errorf("Author = %q, want \"\"", got.Author)
		}
	})

	t.Run("UpdatedAt이 nil이면 빈 문자열", func(t *testing.T) {
		issue := &gitlab.Issue{IID: 1, Title: "제목", State: "opened"}
		got := newIssueResult(issue, dateFormat)
		if got.UpdatedAt != "" {
			t.Errorf("UpdatedAt = %q, want \"\"", got.UpdatedAt)
		}
	})

	t.Run("정상 케이스", func(t *testing.T) {
		updatedAt := time.Date(2026, 7, 12, 0, 0, 0, 0, time.UTC)
		issue := &gitlab.Issue{
			IID:        5,
			Title:      "버그 수정",
			State:      "opened",
			Author:     &gitlab.IssueAuthor{Username: "sj.kim"},
			UpdatedAt:  &updatedAt,
			WebURL:     "https://gitlab.example.com/group/project/-/issues/5",
			References: &gitlab.IssueReferences{Full: "group/project#5"},
		}
		got := newIssueResult(issue, dateFormat)

		if got.IID != 5 {
			t.Errorf("IID = %d, want 5", got.IID)
		}
		if got.Project != "group/project" {
			t.Errorf("Project = %q, want %q", got.Project, "group/project")
		}
		if got.Author != "sj.kim" {
			t.Errorf("Author = %q, want %q", got.Author, "sj.kim")
		}
		if got.UpdatedAt != "2026-07-12" {
			t.Errorf("UpdatedAt = %q, want %q", got.UpdatedAt, "2026-07-12")
		}
	})
}

func TestIssueListResult(t *testing.T) {
	l := issueListResult{
		{IID: 5, Project: "group/project", Title: "제목", State: "opened", Author: "sj.kim", UpdatedAt: "2026-07-12"},
	}

	wantHeader := []string{"IID", "PROJECT", "TITLE", "STATE", "AUTHOR", "UPDATED"}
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
	if rows[0][0] != "#5" {
		t.Errorf("Rows()[0][0] = %q, want %q (IID에 # 접두사)", rows[0][0], "#5")
	}
}
