// @author Seok Kyun. Choi.
// @since 2026-12-09
package mdparse

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseWithSubject_override(t *testing.T) {
	content := "## 소제목\n본문\n"
	subject, body, err := ParseWithSubject(write(t, content), "플래그 제목")
	if err != nil {
		t.Fatal(err)
	}
	if subject != "플래그 제목" || body != content {
		t.Fatalf("subject=%q body=%q", subject, body)
	}
}

func TestParseWithSubject_overrideKeepsH1InBody(t *testing.T) {
	content := "# 파일 제목\n본문\n"
	subject, body, err := ParseWithSubject(write(t, content), "플래그 제목")
	if err != nil {
		t.Fatal(err)
	}
	if subject != "플래그 제목" || body != content {
		t.Fatalf("subject=%q body=%q", subject, body)
	}
}

func TestParseWithSubject_noOverrideSameAsParse(t *testing.T) {
	p := write(t, "# 파일 제목\n본문\n")
	s1, b1, _ := Parse(p)
	s2, b2, err := ParseWithSubject(p, "")
	if err != nil {
		t.Fatal(err)
	}
	if s1 != s2 || b1 != b2 || s2 != "파일 제목" {
		t.Fatalf("got %q/%q want %q/%q", s2, b2, s1, b1)
	}
}
