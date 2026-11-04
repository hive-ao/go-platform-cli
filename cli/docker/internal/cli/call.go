// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/agent"
	"github.com/hive-ao/go-platform-cli/pkg/output"

	"github.com/hive-ao/go-platform-cli/cli/docker/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/docker/internal/runner"
)

// outKind says how a docker command's output becomes data.
type outKind int

const (
	// outText: docker's own text. Structured modes return {stdout, stderr}.
	outText outKind = iota
	// outLines: --format '{{json .}}' (one object per line) in every mode; a
	// person sees a table of columns.
	outLines
	// outDoc: one JSON value in structured modes (structured flags added); a
	// person sees docker's own text.
	outDoc
	outTop  // docker top table → {titles, processes}
	outPort // docker port lines → [{container_port, host_ip, host_port}]
	outDiff // docker diff lines → [{kind, path}]
)

// jsonFormat is the --format value that makes docker print one JSON object
// per line.
var jsonFormat = []string{"--format", "{{json .}}"}

// column is one human table column: header label and JSON key in docker's
// output.
type column struct{ label, key string }

// call is one docker invocation. The argv is sub + opts + (structured
// extras) + pos, so docker's own flags never land after a "--" or a command.
type call struct {
	op         string   // docker-cli command path, for messages
	sub        []string // docker command words (and compose global flags)
	opts       []string // flags, always as --name=value
	structured []string // added when the output is parsed (--format, --quiet)
	pos        []string // positionals (names, image, "--", command …)
	kind       outKind
	columns    []column
}

func (c call) argv(structured bool) []string {
	out := append([]string{}, c.sub...)
	out = append(out, c.opts...)
	if structured {
		out = append(out, c.structured...)
	}
	return append(out, c.pos...)
}

// TextResult is the data of a command whose output is docker's own text.
type TextResult struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr,omitempty"`
}

// do runs c and writes its result for the current mode: --agent envelope,
// --json data, or a person's view (table or docker's own streamed text).
func do(cmd *cobra.Command, c call) error {
	bin, _ := cmd.Flags().GetString("docker-bin")
	r := runner.Runner{Bin: runner.Resolve(bin)}
	agentMode, jsonMode := cliutil.AgentMode(cmd), cliutil.JSONMode(cmd)
	structured := agentMode || jsonMode
	ctx := cmd.Context()

	if !structured && c.kind != outLines {
		return r.Stream(ctx, c.op, c.argv(false), cmd.OutOrStdout(), cmd.ErrOrStderr())
	}
	// Here the output is parsed (structured mode, or a table built from
	// JSON lines), so the structured extras always go in.
	res, err := r.Capture(ctx, c.op, c.argv(true))
	if err != nil {
		return err
	}

	var data any
	var meta *agent.Meta
	switch c.kind {
	case outLines:
		rows, err := runner.ParseLines(res.Stdout)
		if err != nil {
			return &runner.Error{Kind: runner.KindDocker, Op: c.op, Err: err}
		}
		if !structured {
			return output.WriteHuman(cmd.OutOrStdout(), table{columns: c.columns, rows: rows})
		}
		data = rows
		if len(rows) > 0 {
			meta = &agent.Meta{Total: len(rows)}
		}
	case outDoc:
		v, err := runner.ParseDoc(res.Stdout)
		if err != nil {
			return &runner.Error{Kind: runner.KindDocker, Op: c.op, Err: err}
		}
		data = v
	case outTop:
		data = runner.ParseTop(res.Stdout)
	case outPort:
		data = runner.ParsePort(res.Stdout)
	case outDiff:
		data = runner.ParseDiff(res.Stdout)
	default:
		data = TextResult{Stdout: string(res.Stdout), Stderr: string(res.Stderr)}
	}
	if agentMode {
		return agent.WriteSuccess(cmd.OutOrStdout(), data, meta)
	}
	return output.Write(cmd.OutOrStdout(), output.FormatJSON, data)
}

// table renders JSON-lines rows for a person.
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
				cells[j] = fmt.Sprint(v)
			}
		}
		out[i] = cells
	}
	return out
}

// checkNames rejects positionals docker would read as flags ("-x") or that
// are empty, so a name can never smuggle a docker option.
func checkNames(what string, names ...string) error {
	for _, n := range names {
		if strings.TrimSpace(n) == "" {
			return cliutil.Usagef("%s이(가) 비었습니다", what)
		}
		if strings.HasPrefix(n, "-") {
			return cliutil.Usagef("%s %q가 -로 시작합니다 — docker 옵션으로 읽힐 수 있어 받지 않습니다", what, n)
		}
	}
	return nil
}

// flagVals appends --name=value for each value of a repeatable string flag.
func flagVals(opts []string, cmd *cobra.Command, name string) []string {
	vals, _ := cmd.Flags().GetStringArray(name)
	for _, v := range vals {
		opts = append(opts, "--"+name+"="+v)
	}
	return opts
}

// flagVal appends --name=value when the string flag is not empty.
func flagVal(opts []string, cmd *cobra.Command, name string) []string {
	if v, _ := cmd.Flags().GetString(name); v != "" {
		opts = append(opts, "--"+name+"="+v)
	}
	return opts
}

// flagBool appends --name when the bool flag is set.
func flagBool(opts []string, cmd *cobra.Command, name string) []string {
	if v, _ := cmd.Flags().GetBool(name); v {
		opts = append(opts, "--"+name)
	}
	return opts
}

// splitDash splits args at "--": before is what precedes it, after the
// command. dash reports whether "--" was given.
func splitDash(cmd *cobra.Command, args []string) (before, after []string, dash bool) {
	at := cmd.ArgsLenAtDash()
	if at < 0 {
		return args, nil, false
	}
	return args[:at], args[at:], true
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
