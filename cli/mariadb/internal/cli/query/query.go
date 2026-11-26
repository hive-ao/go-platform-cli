// @author Seok Kyun. Choi.
// @since 2026-10-22
package query

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hive-ao/go-platform-cli/pkg/guard"

	"github.com/hive-ao/go-platform-cli/pkg/output"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/mariadb"

	"github.com/hive-ao/go-platform-cli/cli/mariadb/internal/cli/cliutil"
	"github.com/hive-ao/go-platform-cli/cli/mariadb/internal/config"
)

// rowKeywords are leading keywords of statements that return a result set
// and therefore go through Client.Query. Everything else goes through
// Client.Exec and reports rows_affected.
var rowKeywords = map[string]bool{
	"SELECT":   true,
	"SHOW":     true,
	"DESCRIBE": true,
	"DESC":     true,
	"EXPLAIN":  true,
	"WITH":     true,
	"VALUES":   true,
	"TABLE":    true,
	"HELP":     true,
	"ANALYZE":  true,
	"CHECK":    true,
	"CHECKSUM": true,
}

// Result is the data part of the success envelope. Columns and Rows are empty
// arrays (never null) for statements without a result set.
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
		Short: "SQL 한 문장을 실행한다 (허용 목록 밖 문장·DELETE·DROP 등·여러 문장은 거절)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sql, _ := cmd.Flags().GetString("sql")
			if strings.TrimSpace(sql) == "" {
				return errors.New("--sql이 비었습니다")
			}

			// The guard runs before the connection values are even read, so a
			// refused statement never reaches the server.
			open, err := openedFor(cmd, sql)
			if err != nil {
				return err
			}

			cfg, err := config.LoadWithWarn(cmd.Flags(), cmd.ErrOrStderr())
			if err != nil {
				return err
			}

			result, err := run(cmd.Context(), cfg, sql, open)
			if err != nil {
				return err
			}

			if cliutil.AgentMode(cmd) {
				return cliutil.WriteResult(cmd.OutOrStdout(), true, result)
			}
			if j, _ := cmd.Flags().GetBool("json"); j {
				return output.Write(cmd.OutOrStdout(), output.FormatJSON, result)
			}
			if len(result.Columns) == 0 {
				return cliutil.WriteResult(cmd.OutOrStdout(), false, fmt.Sprintf("%d rows affected", result.RowsAffected))
			}
			return cliutil.WriteResult(cmd.OutOrStdout(), false, table{result})
		},
	}

	cmd.Flags().String("sql", "", "실행할 SQL 한 문장 (필수)")
	cmd.Flags().String("host", "", "DB 호스트 (기본값: "+config.EnvHost+" → 설정 파일)")
	cmd.Flags().Int("port", config.DefaultPort, "DB 포트 (기본값: "+config.EnvPort+" → 설정 파일 → 3306)")
	cmd.Flags().String("user", "", "DB 사용자 (기본값: "+config.EnvUser+" → 설정 파일)")
	cmd.Flags().String("database", "", "데이터베이스 (기본값: "+config.EnvDatabase+" → 설정 파일)")
	cmd.Flags().Duration("timeout", config.DefaultTimeout, "접속·실행 제한 시간 (기본값: 설정 파일의 timeout(초) → 30s)")
	_ = cmd.MarkFlagRequired("sql")

	return cmd
}

func run(ctx context.Context, cfg *config.Config, sql string, open []string) (*Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	client, err := mariadb.NewClient(mariadb.Config{
		Host:           cfg.Host,
		Port:           cfg.Port,
		User:           cfg.User,
		Password:       cfg.Password,
		Database:       cfg.Database,
		TimeoutSeconds: cfg.TimeoutSeconds(),
		Open:           open,
	})
	if err != nil {
		return nil, &config.MissingError{Message: err.Error()}
	}
	defer client.Close()

	if err := client.Ping(ctx); err != nil {
		return nil, &cliutil.ConnectError{Err: err}
	}

	if returnsRows(sql) {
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

// returnsRows reports whether stmt starts with a keyword in rowKeywords,
// skipping leading whitespace, comments and opening parentheses.
func returnsRows(stmt string) bool {
	s := stmt
	for {
		s = strings.TrimLeft(s, " \t\r\n\v\f(")
		switch {
		case strings.HasPrefix(s, "#"), strings.HasPrefix(s, "-- "), strings.HasPrefix(s, "--\t"), strings.HasPrefix(s, "--\n"):
			nl := strings.IndexByte(s, '\n')
			if nl < 0 {
				return false
			}
			s = s[nl+1:]
		case strings.HasPrefix(s, "/*"):
			end := strings.Index(s[2:], "*/")
			if end < 0 {
				return false
			}
			s = s[2+end+2:]
		default:
			end := strings.IndexFunc(s, func(r rune) bool {
				return !(r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'))
			})
			if end < 0 {
				end = len(s)
			}
			return rowKeywords[strings.ToUpper(s[:end])]
		}
	}
}

// checkStatement runs the pkg/mariadb guard. A deleting statement
// (DELETE/DROP/TRUNCATE) or a schema change (ALTER) is opened only when a
// person allowed "query <KEYWORD>"
// for mariadb-cli in ~/.config/hive-cli/allow.yaml (pkg/guard); then the
// statement is checked again with that keyword open, so every other rule
// (multiple statements, EXECUTE/CALL/OUTFILE …) still applies.
func checkStatement(cmd *cobra.Command, sql string) error {
	_, err := openedFor(cmd, sql)
	return err
}

// openedFor runs the guard like checkStatement and also returns the keywords
// it opened, so the client's own guard (pkg/mariadb Client) lets the same
// statement through.
func openedFor(cmd *cobra.Command, sql string) ([]string, error) {
	err := mariadb.CheckStatement(sql)
	var blocked *mariadb.BlockedError
	if err == nil || !errors.As(err, &blocked) || !slices.Contains(mariadb.Openable, blocked.Keyword) {
		return nil, err
	}
	var open []string
	for _, kw := range mariadb.Openable {
		if guard.Check(cliutil.BinName, guard.Op(cmd.CommandPath())+" "+kw, "") == nil {
			open = append(open, kw)
		}
	}
	if !slices.Contains(open, blocked.Keyword) {
		reason := blocked.Keyword + " 문장은 데이터·테이블을 지운다"
		if blocked.Keyword == "ALTER" {
			reason = "ALTER 문장은 테이블 구조를 바꾼다"
		}
		return nil, guard.Check(cliutil.BinName, guard.Op(cmd.CommandPath())+" "+blocked.Keyword, reason)
	}
	return open, mariadb.CheckStatementOpen(sql, open...)
}
