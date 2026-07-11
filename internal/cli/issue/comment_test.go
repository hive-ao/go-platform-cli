// @author Seok Kyun. Choi.
// @since 2026-07-12
package issue

import (
	"strings"
	"testing"
	"time"

	"github.com/xanzy/go-gitlab"
)

func TestParseInt(t *testing.T) {
	tests := []struct {
		name    string
		label   string
		input   string
		want    int
		wantErr bool
	}{
		{name: "정상 숫자", label: "이슈 IID", input: "42", want: 42},
		{name: "음수도 허용", label: "note ID", input: "-1", want: -1},
		{name: "빈 문자열은 에러", label: "이슈 IID", input: "", wantErr: true},
		{name: "문자 섞인 값은 에러", label: "note ID", input: "abc", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseInt(tt.label, tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseInt(%q, %q) 에러를 기대했지만 nil", tt.label, tt.input)
				}
				if !strings.Contains(err.Error(), tt.label) {
					t.Errorf("에러 메시지에 라벨 %q가 포함되지 않음: %v", tt.label, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseInt(%q, %q) 예기치 않은 에러: %v", tt.label, tt.input, err)
			}
			if got != tt.want {
				t.Errorf("parseInt(%q, %q) = %d, want %d", tt.label, tt.input, got, tt.want)
			}
		})
	}
}

func TestNewCommentResult(t *testing.T) {
	const dateFormat = "2006-01-02"

	t.Run("CreatedAt이 nil이면 빈 문자열", func(t *testing.T) {
		note := &gitlab.Note{ID: 1, Body: "댓글"}
		got := newCommentResult(note, dateFormat)
		if got.CreatedAt != "" {
			t.Errorf("CreatedAt = %q, want \"\"", got.CreatedAt)
		}
	})

	t.Run("정상 케이스", func(t *testing.T) {
		createdAt := time.Date(2026, 7, 12, 0, 0, 0, 0, time.UTC)
		note := &gitlab.Note{ID: 3, Body: "확인했습니다", CreatedAt: &createdAt}
		note.Author.Username = "sj.kim"

		got := newCommentResult(note, dateFormat)
		if got.ID != 3 {
			t.Errorf("ID = %d, want 3", got.ID)
		}
		if got.Author != "sj.kim" {
			t.Errorf("Author = %q, want %q", got.Author, "sj.kim")
		}
		if got.Body != "확인했습니다" {
			t.Errorf("Body = %q, want %q", got.Body, "확인했습니다")
		}
		if got.CreatedAt != "2026-07-12" {
			t.Errorf("CreatedAt = %q, want %q", got.CreatedAt, "2026-07-12")
		}
	})
}

func TestSummarize(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "60자 이하는 그대로", body: "짧은 댓글", want: "짧은 댓글"},
		{
			name: "공백/개행 여러 개는 단일 공백으로 압축",
			body: "여러  줄에\n걸친   댓글\t내용",
			want: "여러 줄에 걸친 댓글 내용",
		},
		{
			name: "60자 초과는 잘림",
			body: strings.Repeat("a", 100),
			want: strings.Repeat("a", 60) + "...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := summarize(tt.body); got != tt.want {
				t.Errorf("summarize(%q) = %q, want %q", tt.body, got, tt.want)
			}
		})
	}
}

func TestCommentListResult(t *testing.T) {
	l := commentListResult{
		{ID: 3, Author: "sj.kim", CreatedAt: "2026-07-12", Body: "확인했습니다"},
	}

	wantHeader := []string{"ID", "AUTHOR", "CREATED", "BODY"}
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
	if rows[0][0] != "3" {
		t.Errorf("Rows()[0][0] = %q, want %q", rows[0][0], "3")
	}
}
