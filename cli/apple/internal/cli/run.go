// @author Seok Kyun. Choi.
// @since 2026-12-10
package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/output"

	"github.com/hive-ao/go-platform-cli/cli/apple/internal/cli/cliutil"
)

// column is one human table column: header label and JSON key.
type column struct{ label, key string }

// table renders rows for a person (output.Tabler).
type table struct {
	columns []column
	rows    []map[string]any
}

// Header implements output.Tabler.
func (t table) Header() []string {
	h := make([]string, len(t.columns))
	for i, c := range t.columns {
		h[i] = c.label
	}
	return h
}

// Rows implements output.Tabler.
func (t table) Rows() [][]string {
	out := make([][]string, len(t.rows))
	for i, row := range t.rows {
		cells := make([]string, len(t.columns))
		for j, c := range t.columns {
			if v, ok := row[c.key]; ok && v != nil {
				cells[j] = oneLine(fmt.Sprint(v))
			}
		}
		out[i] = cells
	}
	return out
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 80 {
		return string(r[:79]) + "…"
	}
	return s
}

// emitRows writes a list result: an --agent envelope with meta.total, --json
// data, or a table for a person.
func emitRows(cmd *cobra.Command, rows []map[string]any, cols []column) error {
	if rows == nil {
		rows = []map[string]any{}
	}
	if cliutil.AgentMode(cmd) {
		var meta *agent.Meta
		if len(rows) > 0 {
			meta = &agent.Meta{Total: len(rows)}
		}
		return agent.WriteSuccess(cmd.OutOrStdout(), rows, meta)
	}
	if cliutil.JSONMode(cmd) {
		return output.Write(cmd.OutOrStdout(), output.FormatJSON, rows)
	}
	return output.WriteHuman(cmd.OutOrStdout(), table{columns: cols, rows: rows})
}

// emitDoc writes a single-object result.
func emitDoc(cmd *cobra.Command, data any) error {
	if cliutil.AgentMode(cmd) {
		return agent.WriteSuccess(cmd.OutOrStdout(), data, nil)
	}
	return output.Write(cmd.OutOrStdout(), output.FormatJSON, data)
}

// emitText writes text for a person; structured modes wrap it as {text}.
func emitText(cmd *cobra.Command, text string, data any) error {
	if cliutil.AgentMode(cmd) || cliutil.JSONMode(cmd) {
		return emitDoc(cmd, data)
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), strings.TrimRight(text, "\n"))
	return err
}

// scriptRows runs a JXA script that returns a JSON array of objects.
func scriptRows(cmd *cobra.Command, op, app, source string, args ...string) ([]map[string]any, error) {
	var rows []map[string]any
	if err := newRunner().JSON(cmd.Context(), op, app, source, &rows, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

// scriptDoc runs a JXA script that returns one JSON object.
func scriptDoc(cmd *cobra.Command, op, app, source string, args ...string) (map[string]any, error) {
	var doc map[string]any
	if err := newRunner().JSON(cmd.Context(), op, app, source, &doc, args...); err != nil {
		return nil, err
	}
	return doc, nil
}

// guarded runs the allow-list check and the y/N prompt of an irreversible
// command. ok=false means the person said no.
func guarded(cmd *cobra.Command, reason, prompt string, flag ...string) (bool, error) {
	if err := cliutil.Guard(cmd, reason, flag...); err != nil {
		return false, err
	}
	ok, err := cliutil.Confirm(cmd, prompt+" (되돌릴 수 없습니다)")
	if err != nil {
		return false, err
	}
	if !ok {
		fmt.Fprintln(cmd.ErrOrStderr(), "취소했습니다")
	}
	return ok, nil
}

func addYes(cmd *cobra.Command) {
	cmd.Flags().Bool("yes", false, "확인 프롬프트 건너뜀(허용 목록에 있어야 실행된다)")
}

// checkLimit rejects limits outside 1..500.
func checkLimit(n int) error {
	if n < 1 || n > 500 {
		return cliutil.Usagef("--limit은 1~500이어야 합니다: %d", n)
	}
	return nil
}

// readBody returns text, or the content of file ("-" = stdin) when text is
// empty.
func readBody(cmd *cobra.Command, text, file string) (string, error) {
	if text != "" || file == "" {
		return text, nil
	}
	var r io.Reader = cmd.InOrStdin()
	if file != "-" {
		f, err := os.Open(file)
		if err != nil {
			return "", cliutil.Usagef("본문 파일을 열 수 없습니다: %v", err)
		}
		defer f.Close()
		r = f
	}
	b, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return "", cliutil.Usagef("본문을 읽을 수 없습니다: %v", err)
	}
	return string(b), nil
}
