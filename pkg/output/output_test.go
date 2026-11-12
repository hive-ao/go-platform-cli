package output

import (
	"bytes"
	"encoding/json"
	"testing"
)

type tbl struct{}

func (tbl) Header() []string { return []string{"NAME", "VALUE"} }
func (tbl) Rows() [][]string { return [][]string{{"a", "1"}, {"long-name", "<2>"}} }

type rec struct {
	FooBar string `json:"foo_bar"`
}

func TestWrite(t *testing.T) {
	cases := []struct {
		name   string
		format Format
		data   any
		opts   []Option
		want   string
	}{
		{"table", FormatHuman, tbl{}, nil, "NAME       VALUE\na          1\nlong-name  <2>\n"},
		{"human fallback", FormatHuman, 42, nil, "42\n"},
		{"human raw json", FormatHuman, json.RawMessage(`{"a":1,"b":[2]}`), nil, "{\n  \"a\": 1,\n  \"b\": [\n    2\n  ]\n}\n"},
		{"human bytes json", FormatHuman, []byte(`[1]`), nil, "[\n  1\n]\n"},
		{"human raw text", FormatHuman, json.RawMessage("plain text"), nil, "plain text\n"},
		{"human text keeps newline", FormatHuman, []byte("a\nb\n"), nil, "a\nb\n"},
		{"human string unchanged", FormatHuman, "[1]", nil, "[1]\n"},
		{"json keeps <>", FormatJSON, map[string]string{"k": "<v>"}, nil, "{\n  \"k\": \"<v>\"\n}\n"},
		{"yaml go names", FormatYAML, rec{FooBar: "x"}, nil, "foobar: x\n"},
		{"yaml via json tags", FormatYAML, rec{FooBar: "x"}, []Option{YAMLViaJSON()}, "foo_bar: x\n"},
	}
	for _, c := range cases {
		var b bytes.Buffer
		if err := Write(&b, c.format, c.data, c.opts...); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if b.String() != c.want {
			t.Errorf("%s: got %q want %q", c.name, b.String(), c.want)
		}
	}
}
