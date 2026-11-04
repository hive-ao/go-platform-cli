// @author Seok Kyun. Choi.
// @since 2026-10-10
package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Tabler is implemented by domain types that can render as a human-readable
// table (e.g. dashboard list, folder list).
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
