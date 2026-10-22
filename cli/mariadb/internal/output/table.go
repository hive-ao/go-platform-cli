// @author Seok Kyun. Choi.
// @since 2026-10-22
package output

import (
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

// Write renders data for a person: a table when data implements Tabler,
// otherwise its default string form on one line.
func Write(w io.Writer, data any) error {
	if t, ok := data.(Tabler); ok {
		return writeTable(w, t)
	}
	_, err := fmt.Fprintf(w, "%v\n", data)
	return err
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
