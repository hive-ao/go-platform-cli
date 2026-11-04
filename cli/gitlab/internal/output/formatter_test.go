// @author Seok Kyun. Choi.
// @since 2026-07-02
package output

import (
	"bytes"
	"strings"
	"testing"
)

type fakeTable struct {
	header []string
	rows   [][]string
}

func (f fakeTable) Header() []string { return f.header }
func (f fakeTable) Rows() [][]string { return f.rows }

func TestWrite_JSON(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]string{"name": "my-project"}

	if err := Write(&buf, FormatJSON, data); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	got := buf.String()
	if !strings.Contains(got, `"name": "my-project"`) {
		t.Errorf("Write(FormatJSON) = %q, want it to contain the JSON field", got)
	}
}

func TestWrite_YAML(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]string{"name": "my-project"}

	if err := Write(&buf, FormatYAML, data); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	got := buf.String()
	if !strings.Contains(got, "name: my-project") {
		t.Errorf("Write(FormatYAML) = %q, want it to contain the YAML field", got)
	}
}

func TestWrite_Human_Tabler(t *testing.T) {
	var buf bytes.Buffer
	data := fakeTable{
		header: []string{"IID", "TITLE"},
		rows:   [][]string{{"!42", "feat: add login API"}},
	}

	if err := Write(&buf, FormatHuman, data); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	got := buf.String()
	if !strings.Contains(got, "IID") || !strings.Contains(got, "TITLE") {
		t.Errorf("Write(FormatHuman) = %q, want header columns present", got)
	}
	if !strings.Contains(got, "feat: add login API") {
		t.Errorf("Write(FormatHuman) = %q, want row data present", got)
	}
}

func TestWrite_Human_NonTabler(t *testing.T) {
	var buf bytes.Buffer

	if err := Write(&buf, FormatHuman, "요청이 성공했습니다"); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	got := buf.String()
	if got != "요청이 성공했습니다\n" {
		t.Errorf("Write(FormatHuman) = %q, want fallback fmt output", got)
	}
}
