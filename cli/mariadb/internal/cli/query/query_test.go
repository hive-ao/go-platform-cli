// @author Seok Kyun. Choi.
// @since 2026-10-22
package query

import (
	"encoding/json"
	"testing"
)

func TestReturnsRows(t *testing.T) {
	cases := map[string]bool{
		"SELECT 1":                             true,
		"  select * from t":                    true,
		"(SELECT 1) UNION (SELECT 2)":          true,
		"/* c */ SHOW TABLES":                  true,
		"-- c\nDESC t":                         true,
		"# c\nexplain select 1":                true,
		"WITH x AS (SELECT 1) SELECT * FROM x": true,
		"INSERT INTO t VALUES (1)":             false,
		"UPDATE t SET a = 1":                   false,
		"SET @a = 1":                           false,
		"CREATE TABLE t (a int)":               false,
		"SELECTED":                             false,
		"":                                     false,
	}
	for sql, want := range cases {
		if got := returnsRows(sql); got != want {
			t.Errorf("returnsRows(%q) = %v, want %v", sql, got, want)
		}
	}
}

func TestResultJSONHasEmptyArrays(t *testing.T) {
	b, err := json.Marshal(&Result{Columns: []string{}, Rows: [][]any{}, RowsAffected: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(b), `{"columns":[],"rows":[],"rows_affected":3}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestResultTableShowsNull(t *testing.T) {
	r := &Result{Columns: []string{"a", "b"}, Rows: [][]any{{int64(1), nil}}}
	rows := table{r}.Rows()
	if rows[0][0] != "1" || rows[0][1] != "NULL" {
		t.Errorf("rows = %v", rows)
	}
}
