// @author Seok Kyun. Choi.
// @since 2026-11-04
package query

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
	"github.com/hive-ao/go-platform-cli/pkg/sqlite"

	"github.com/hive-ao/go-platform-cli/cli/sqlite/internal/cli/cliutil"
)

// Result is the data part of the success envelope — the same shape as
// mariadb-cli's. Columns and Rows are empty arrays (never null) for
// statements without a result set.
type Result struct {
	Columns      []string `json:"columns"`
	Rows         [][]any  `json:"rows"`
	RowsAffected int64    `json:"rows_affected"`
}

// table renders a Result with a result set for a person.
type table struct {
	r *Result
}

// Header implements output.Tabler.
func (t table) Header() []string {
	return t.r.Columns
}

// Rows implements output.Tabler. SQL NULL is shown as NULL.
func (t table) Rows() [][]string {
	out := make([][]string, len(t.r.Rows))
	for i, row := range t.r.Rows {
		cells := make([]string, len(row))
		for j, v := range row {
			if v == nil {
				cells[j] = "NULL"
			} else {
				cells[j] = fmt.Sprint(v)
			}
		}
		out[i] = cells
	}
	return out
}

// NewCommand returns the query command.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query",
		Short: "SQL 한 문장을 실행한다 (DELETE·DROP·REPLACE·VACUUM은 허용 목록, ATTACH·여러 문장 등은 거절)",
		Long: `--db 파일에 SQL 한 문장을 실행한다.

읽기 문장(SELECT·VALUES·WITH … SELECT·EXPLAIN·읽기 전용 PRAGMA)은 파일을 읽기 전용(mode=ro)으로
열어 columns·rows를, 쓰기 문장(INSERT·UPDATE·CREATE TABLE/INDEX/VIEW·ALTER TABLE)은 rows_affected를
돌려준다. RETURNING이 붙은 쓰기는 반환 행도 돌려준다.

없는 DB 파일은 만들지 않는다(not_found). 새 빈 DB를 만들려면 --create.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sql, _ := cmd.Flags().GetString("sql")
			if strings.TrimSpace(sql) == "" {
				return errors.New("--sql이 비었습니다")
			}
			cfg, err := cliutil.Config(cmd)
			if err != nil {
				return err
			}

			// The guard runs before the file is opened, so a refused statement
			// never reaches SQLite (and never creates a file with --create).
			st, open, err := checkStatement(cmd, sql)
			if err != nil {
				return err
			}

			cfg.ReadOnly = st.ReadOnly
			cfg.Create, _ = cmd.Flags().GetBool("create")
			cfg.Open = open
			result, err := run(cmd, cfg, st, sql)
			if err != nil {
				return err
			}

			if !st.ReturnsRows {
				return cliutil.WriteResult(cmd, result, fmt.Sprintf("%d rows affected", result.RowsAffected))
			}
			return cliutil.WriteResult(cmd, result, table{result})
		},
	}

	cmd.Flags().String("sql", "", "실행할 SQL 한 문장 (필수)")
	cmd.Flags().Bool("create", false, "DB 파일이 없으면 빈 DB로 만든다 (기본: 없으면 not_found)")
	cliutil.AddDBFlags(cmd)
	_ = cmd.MarkFlagRequired("sql")

	return cmd
}

func run(cmd *cobra.Command, cfg sqlite.Config, st *sqlite.Statement, sql string) (*Result, error) {
	ctx := cliutil.Context(cmd)
	client, err := sqlite.Open(ctx, cfg)
	if err != nil {
		var nf *sqlite.NotFoundError
		if errors.As(err, &nf) {
			return nil, fmt.Errorf("%w — 새 DB를 만들려면 --create", err)
		}
		return nil, err
	}
	defer client.Close()

	if st.ReturnsRows {
		qr, err := client.Query(ctx, sql)
		if err != nil {
			return nil, err
		}
		return &Result{Columns: qr.Columns, Rows: qr.Rows}, nil
	}

	er, err := client.Exec(ctx, sql)
	if err != nil {
		return nil, err
	}
	return &Result{Columns: []string{}, Rows: [][]any{}, RowsAffected: er.RowsAffected}, nil
}

// checkStatement runs the pkg/sqlite guard. A deleting statement (DELETE,
// DROP, REPLACE, VACUUM) is opened only when a person allowed
// "query <KEYWORD>" for sqlite-cli in ~/.config/hive-cli/allow.yaml
// (pkg/guard); then the statement is checked again with the allowed keywords
// open, so every other rule (multiple statements, ATTACH, load_extension …)
// still applies. It returns the keywords it opened so the client guards with
// the same set.
func checkStatement(cmd *cobra.Command, sql string) (*sqlite.Statement, []string, error) {
	st, err := sqlite.Inspect(sql)
	var blocked *sqlite.BlockedError
	if err == nil || !errors.As(err, &blocked) || !slices.Contains(sqlite.Openable, blocked.Keyword) {
		return st, nil, err
	}
	var open []string
	for _, kw := range sqlite.Openable {
		if guard.Check(cliutil.BinName, guard.Op(cmd.CommandPath())+" "+kw, "") == nil {
			open = append(open, kw)
		}
	}
	if !slices.Contains(open, blocked.Keyword) {
		return nil, nil, guard.Check(cliutil.BinName, guard.Op(cmd.CommandPath())+" "+blocked.Keyword, reason(blocked.Keyword))
	}
	st, err = sqlite.Inspect(sql, open...)
	if err != nil {
		return nil, nil, err
	}
	return st, open, nil
}

func reason(keyword string) string {
	switch keyword {
	case "REPLACE":
		return "REPLACE는 충돌하는 행을 지우고 넣는다"
	case "VACUUM":
		return "VACUUM은 지운 데이터가 남은 빈 페이지를 없애고, VACUUM INTO는 다른 파일을 쓴다"
	default:
		return keyword + " 문장은 데이터·테이블을 지운다"
	}
}
