package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Tabler is implemented by results that can render as a human-readable table.
type Tabler interface {
	Header() []string
	Rows() [][]string
}

func writeTable(w io.Writer, t Tabler) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(tw, strings.Join(t.Header(), "\t")); err != nil {
		return err
	}

	for _, row := range t.Rows() {
		if _, err := fmt.Fprintln(tw, strings.Join(row, "\t")); err != nil {
			return err
		}
	}

	return tw.Flush()
}

// WriteHuman renders data for a person: a table when data implements Tabler,
// indented JSON when data is a json.RawMessage or []byte (JSON이 아닌 바이트는
// 텍스트 그대로), otherwise its default string form on one line.
func WriteHuman(w io.Writer, data any) error {
	if t, ok := data.(Tabler); ok {
		return writeTable(w, t)
	}
	switch b := data.(type) {
	case json.RawMessage:
		return writeBytes(w, b)
	case []byte:
		return writeBytes(w, b)
	}
	_, err := fmt.Fprintf(w, "%v\n", data)
	return err
}

// writeBytes prints b as indented JSON when it is valid JSON, else as text.
func writeBytes(w io.Writer, b []byte) error {
	var buf bytes.Buffer
	if json.Valid(b) && json.Indent(&buf, b, "", "  ") == nil {
		buf.WriteByte('\n')
	} else {
		buf.Write(b)
		if !bytes.HasSuffix(b, []byte("\n")) {
			buf.WriteByte('\n')
		}
	}
	_, err := w.Write(buf.Bytes())
	return err
}
