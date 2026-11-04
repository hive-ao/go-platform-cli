// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package schema holds the read-only helpers tables and schema. Both open the
// database read-only (mode=ro) and run fixed, guarded SELECTs on
// sqlite_schema.
package schema

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hive-ao/go-platform-cli/pkg/sqlite"

	"github.com/hive-ao/go-platform-cli/cli/sqlite/internal/cli/cliutil"
)

// Table is one row of tables.
type Table struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Object is one row of schema: a CREATE statement as SQLite stored it.
type Object struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Table string `json:"table"`
	SQL   string `json:"sql"`
}

type tableList []Table

// Header implements output.Tabler.
func (tableList) Header() []string { return []string{"NAME", "TYPE"} }

// Rows implements output.Tabler.
func (l tableList) Rows() [][]string {
	out := make([][]string, len(l))
	for i, t := range l {
		out[i] = []string{t.Name, t.Type}
	}
	return out
}

// sqlText renders schema for a person like sqlite3's .schema: one statement
// per object, each ending in ";".
type sqlText []Object

func (s sqlText) String() string {
	parts := make([]string, len(s))
	for i, o := range s {
		parts[i] = o.SQL + ";"
	}
	return strings.Join(parts, "\n")
}

// NewTablesCommand returns the tables command.
func NewTablesCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tables",
		Short: "테이블·뷰 목록 (읽기 전용으로 연다, sqlite_ 내부 테이블 제외)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rows, err := querySchema(cmd,
				"SELECT name, type FROM sqlite_schema WHERE type IN ('table', 'view') AND name NOT LIKE 'sqlite\\_%' ESCAPE '\\' ORDER BY name")
			if err != nil {
				return err
			}
			list := tableList{}
			for _, r := range rows {
				list = append(list, Table{Name: str(r[0]), Type: str(r[1])})
			}
			return cliutil.WriteResult(cmd, list, list)
		},
	}
	cliutil.AddDBFlags(cmd)
	return cmd
}

// NewSchemaCommand returns the schema command.
func NewSchemaCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schema",
		Short: "CREATE 문 (테이블·인덱스·뷰·트리거, --table이면 그 테이블과 딸린 것만)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("table")
			q := "SELECT type, name, tbl_name, sql FROM sqlite_schema WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite\\_%' ESCAPE '\\'"
			var args2 []any
			if name != "" {
				q += " AND tbl_name = ? COLLATE NOCASE"
				args2 = append(args2, name)
			}
			// Tables and views first, then what hangs off them, in creation order.
			q += " ORDER BY CASE type WHEN 'table' THEN 0 WHEN 'view' THEN 1 WHEN 'index' THEN 2 ELSE 3 END, rowid"
			rows, err := querySchema(cmd, q, args2...)
			if err != nil {
				return err
			}
			if name != "" && len(rows) == 0 {
				return &cliutil.NotFoundError{Message: fmt.Sprintf("테이블·뷰 %s가 없습니다", name)}
			}
			objs := sqlText{}
			for _, r := range rows {
				objs = append(objs, Object{Type: str(r[0]), Name: str(r[1]), Table: str(r[2]), SQL: str(r[3])})
			}
			return cliutil.WriteResult(cmd, []Object(objs), objs)
		},
	}
	cmd.Flags().String("table", "", "이 테이블·뷰와 그 인덱스·트리거만")
	cliutil.AddDBFlags(cmd)
	return cmd
}

func querySchema(cmd *cobra.Command, q string, args ...any) ([][]any, error) {
	cfg, err := cliutil.Config(cmd)
	if err != nil {
		return nil, err
	}
	cfg.ReadOnly = true
	ctx := cliutil.Context(cmd)
	client, err := sqlite.Open(ctx, cfg)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	res, err := client.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return res.Rows, nil
}

func str(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
