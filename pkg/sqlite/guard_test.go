// @author Seok Kyun. Choi.
// @since 2026-11-04
package sqlite

import (
	"errors"
	"testing"
)

func TestCheckStatement(t *testing.T) {
	tests := []struct {
		name    string
		stmt    string
		blocked bool
		keyword string
	}{
		// 통과
		{"select", "SELECT * FROM users", false, ""},
		{"lower select", "select 1", false, ""},
		{"trailing semicolon", "SELECT 1;", false, ""},
		{"trailing semicolon and comment", "SELECT 1; -- done\n/* x */ ", false, ""},
		{"identifier deleted_at", "SELECT deleted_at, drop_count, vacuumed FROM t", false, ""},
		{"keyword in string", "SELECT 'DELETE FROM t; DROP TABLE t'", false, ""},
		{"doubled quote", "SELECT 'it''s delete'", false, ""},
		{"double quoted identifier", `SELECT "delete" FROM "drop"`, false, ""},
		{"backtick identifier", "SELECT `delete` FROM `attach`", false, ""},
		{"bracket identifier", "SELECT [delete] FROM [drop table]", false, ""},
		{"line comment", "SELECT 1 -- DROP TABLE t", false, ""},
		{"line comment without space", "SELECT 1--DROP TABLE t", false, ""},
		{"block comment", "SELECT /* DELETE */ 1", false, ""},
		{"split by comment", "SELECT 1 DR/**/OP", false, ""},
		{"replace function", "SELECT replace(name, 'a', 'b') FROM t", false, ""},
		{"replace function with space", "UPDATE t SET a = REPLACE (a, 'x', 'y')", false, ""},
		{"blob literal", "SELECT X'0102'", false, ""},
		{"values", "VALUES (1, 2), (3, 4)", false, ""},
		{"paren select union", "(SELECT 1) UNION (SELECT 2)", false, ""},
		{"with select", "WITH x AS (SELECT 1 AS a) SELECT a FROM x", false, ""},
		{"with recursive", "WITH RECURSIVE c(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM c WHERE n < 3) SELECT n FROM c", false, ""},
		{"with materialized", "WITH a AS MATERIALIZED (SELECT 1), b AS NOT MATERIALIZED (SELECT 2) SELECT * FROM a, b", false, ""},
		{"with insert", "WITH x AS (SELECT 1) INSERT INTO t SELECT * FROM x", false, ""},
		{"with update", "WITH x AS (SELECT 1) UPDATE t SET a = 1", false, ""},
		{"explain", "EXPLAIN SELECT * FROM t", false, ""},
		{"explain query plan", "EXPLAIN QUERY PLAN SELECT * FROM t WHERE a = 1", false, ""},
		{"explain insert", "EXPLAIN INSERT INTO t VALUES (1)", false, ""},
		{"insert", "INSERT INTO t (a) VALUES (1)", false, ""},
		{"insert returning", "INSERT INTO t (a) VALUES (1) RETURNING id", false, ""},
		{"upsert do update", "INSERT INTO t (id, a) VALUES (1, 2) ON CONFLICT (id) DO UPDATE SET a = excluded.a", false, ""},
		{"insert or ignore", "INSERT OR IGNORE INTO t VALUES (1)", false, ""},
		{"update", "UPDATE t SET a = 1 WHERE id = 2", false, ""},
		{"create table", "CREATE TABLE IF NOT EXISTS t (id INTEGER PRIMARY KEY, name TEXT)", false, ""},
		{"create temp table as", "CREATE TEMP TABLE t AS SELECT 1", false, ""},
		{"create unique index", "CREATE UNIQUE INDEX i ON t (a)", false, ""},
		{"create view", "CREATE VIEW v AS SELECT * FROM t", false, ""},
		{"alter add column", "ALTER TABLE t ADD COLUMN c TEXT", false, ""},
		{"alter rename", "ALTER TABLE t RENAME TO u", false, ""},
		{"pragma bare", "PRAGMA user_version", false, ""},
		{"pragma schema bare", "PRAGMA main.journal_mode;", false, ""},
		{"pragma table_info", "PRAGMA table_info(users)", false, ""},
		{"pragma table_info string", "PRAGMA main.table_info('users')", false, ""},
		{"pragma integrity_check", "PRAGMA integrity_check", false, ""},
		{"pragma function in select", "SELECT * FROM pragma_table_info('t')", false, ""},

		// 거절 — 지우는 키워드(열 수 있다)
		{"delete", "DELETE FROM t", true, "DELETE"},
		{"lower mixed delete", "dElEtE from t", true, "DELETE"},
		{"drop", "DROP TABLE t", true, "DROP"},
		{"drop after comment", "/*x*/DROP TABLE t", true, "DROP"},
		{"drop after line comment", "-- hi\nDROP TABLE t", true, "DROP"},
		{"alter drop column", "ALTER TABLE t DROP COLUMN c", true, "DROP"},
		{"replace into", "REPLACE INTO t VALUES (1)", true, "REPLACE"},
		{"insert or replace", "INSERT OR REPLACE INTO t VALUES (1)", true, "REPLACE"},
		{"update or replace", "UPDATE OR REPLACE t SET a = 1", true, "REPLACE"},
		{"on conflict replace column", "CREATE TABLE t (a UNIQUE ON CONFLICT REPLACE)", true, "REPLACE"},
		{"on delete cascade", "CREATE TABLE c (p REFERENCES p(id) ON DELETE CASCADE)", true, "DELETE"},
		{"vacuum", "VACUUM", true, "VACUUM"},
		{"vacuum into", "VACUUM INTO '/tmp/x.db'", true, "VACUUM"},
		{"explain delete", "EXPLAIN DELETE FROM t", true, "DELETE"},
		{"delete in cte", "WITH x AS (SELECT 1) DELETE FROM t", true, "DELETE"},
		{"backslash is not escape", `SELECT 'it\' AS x DROP`, true, "DROP"},

		// 거절 — 늘 막힘
		{"attach", "ATTACH DATABASE '/tmp/x.db' AS x", true, "ATTACH"},
		{"attach inside select", "SELECT 1 FROM t WHERE ATTACH", true, "ATTACH"},
		{"detach", "DETACH x", true, "DETACH"},
		{"load_extension", "SELECT load_extension('/tmp/evil.so')", true, "LOAD_EXTENSION"},
		{"fts3_tokenizer", "SELECT fts3_tokenizer('x')", true, "FTS3_TOKENIZER"},
		{"create trigger", "CREATE TRIGGER tr AFTER INSERT ON t BEGIN SELECT 1; END", true, ""},
		{"create trigger single", "CREATE TEMP TRIGGER tr AFTER INSERT ON t BEGIN SELECT 1 END", true, "TRIGGER"},
		{"create virtual", "CREATE VIRTUAL TABLE v USING fts5(a)", true, "VIRTUAL"},
		{"pragma assign", "PRAGMA journal_mode = DELETE", true, "DELETE"},
		{"pragma assign wal", "PRAGMA journal_mode = WAL", true, "PRAGMA"},
		{"pragma call assign", "PRAGMA journal_mode(WAL)", true, "PRAGMA"},
		{"pragma user_version set", "PRAGMA user_version = 3", true, "PRAGMA"},
		{"pragma writable_schema", "PRAGMA writable_schema", true, "PRAGMA"},
		{"pragma optimize", "PRAGMA optimize", true, "PRAGMA"},
		{"pragma wal_checkpoint", "PRAGMA wal_checkpoint(TRUNCATE)", true, "PRAGMA"},
		{"pragma trailing junk", "PRAGMA table_info(t) x", true, "PRAGMA"},
		{"pragma no name", "PRAGMA", true, "PRAGMA"},
		{"explain explain", "EXPLAIN EXPLAIN SELECT 1", true, "EXPLAIN"},
		{"alter not table", "ALTER VIEW v RENAME TO w", true, "ALTER"},

		// 거절 — 허용 목록 밖 선두
		{"begin", "BEGIN", true, "BEGIN"},
		{"reindex", "REINDEX t", true, "REINDEX"},
		{"analyze", "ANALYZE", true, "ANALYZE"},
		{"truncate", "TRUNCATE TABLE t", true, "TRUNCATE"},
		{"with nothing", "WITH x AS (SELECT 1)", true, "WITH"},
		{"with malformed", "WITH SELECT 1", true, "WITH"},
		{"paren pragma", "(PRAGMA user_version)", true, "PRAGMA"},

		// 거절 — 구조
		{"empty", "", true, ""},
		{"comment only", "-- nothing", true, ""},
		{"string first", "'SELECT 1'", true, ""},
		{"two statements", "SELECT 1; SELECT 2", true, ""},
		{"two statements delete", "SELECT 1; DELETE FROM t", true, ""},
		{"double semicolon", "SELECT 1;;", true, ""},
		{"unterminated string", "SELECT 'abc", true, ""},
		{"unterminated identifier", `SELECT "abc`, true, ""},
		{"unterminated bracket", "SELECT [abc", true, ""},
		{"unterminated comment", "SELECT 1 /* x", true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckStatement(tt.stmt)
			if !tt.blocked {
				if err != nil {
					t.Fatalf("CheckStatement(%q) = %v, want nil", tt.stmt, err)
				}
				return
			}
			var be *BlockedError
			if !errors.As(err, &be) {
				t.Fatalf("CheckStatement(%q) = %v, want *BlockedError", tt.stmt, err)
			}
			if be.Keyword != tt.keyword {
				t.Errorf("Keyword = %q, want %q (reason %s)", be.Keyword, tt.keyword, be.Reason)
			}
			if be.Reason == "" {
				t.Error("Reason is empty")
			}
		})
	}
}

func TestCheckStatementOpen(t *testing.T) {
	tests := []struct {
		name string
		stmt string
		open []string
		ok   bool
	}{
		{"delete opened", "DELETE FROM t WHERE id = 1", []string{"DELETE"}, true},
		{"delete opened lower", "delete from t", []string{" delete "}, true},
		{"delete returning", "DELETE FROM t RETURNING id", []string{"DELETE"}, true},
		{"drop not opened by delete", "DROP TABLE t", []string{"DELETE"}, false},
		{"drop opened", "DROP TABLE IF EXISTS t", []string{"DROP"}, true},
		{"replace opened", "REPLACE INTO t VALUES (1)", []string{"REPLACE"}, true},
		{"insert or replace opened", "INSERT OR REPLACE INTO t VALUES (1)", []string{"REPLACE"}, true},
		{"vacuum opened", "VACUUM", []string{"VACUUM"}, true},
		{"vacuum into opened", "VACUUM INTO '/tmp/x.db'", []string{"VACUUM"}, true},
		{"with delete opened", "WITH x AS (SELECT 1) DELETE FROM t WHERE id IN x", []string{"DELETE"}, true},
		{"explain delete opened", "EXPLAIN QUERY PLAN DELETE FROM t", []string{"DELETE"}, true},
		{"multi stays blocked", "DELETE FROM t; SELECT 1", []string{"DELETE"}, false},
		{"attach not openable", "ATTACH 'x.db' AS x", []string{"DELETE", "DROP", "REPLACE", "VACUUM", "ATTACH"}, false},
		{"load_extension not openable", "SELECT load_extension('x')", []string{"LOAD_EXTENSION"}, false},
		{"trigger not openable", "CREATE TRIGGER tr AFTER INSERT ON t BEGIN DELETE FROM u END", []string{"DELETE"}, false},
		{"pragma assign not openable", "PRAGMA journal_mode = DELETE", []string{"DELETE"}, false},
		{"unknown open ignored", "BEGIN", []string{"BEGIN"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckStatementOpen(tt.stmt, tt.open...)
			if tt.ok && err != nil {
				t.Errorf("CheckStatementOpen(%q, %v) = %v, want nil", tt.stmt, tt.open, err)
			}
			if !tt.ok && err == nil {
				t.Errorf("CheckStatementOpen(%q, %v) = nil, want blocked", tt.stmt, tt.open)
			}
		})
	}
}

func TestInspectKinds(t *testing.T) {
	tests := []struct {
		stmt        string
		main        string
		readOnly    bool
		returnsRows bool
	}{
		{"SELECT 1", "SELECT", true, true},
		{"VALUES (1)", "VALUES", true, true},
		{"WITH x AS (SELECT 1) SELECT * FROM x", "SELECT", true, true},
		{"WITH x AS (SELECT 1) INSERT INTO t SELECT * FROM x", "INSERT", false, false},
		{"EXPLAIN QUERY PLAN SELECT 1", "SELECT", true, true},
		{"EXPLAIN INSERT INTO t VALUES (1)", "INSERT", true, true},
		{"PRAGMA table_info(t)", "PRAGMA", true, true},
		{"INSERT INTO t VALUES (1)", "INSERT", false, false},
		{"INSERT INTO t VALUES (1) RETURNING id", "INSERT", false, true},
		{"UPDATE t SET a = 1", "UPDATE", false, false},
		{"CREATE TABLE t (a)", "CREATE", false, false},
	}
	for _, tt := range tests {
		st, err := Inspect(tt.stmt)
		if err != nil {
			t.Errorf("Inspect(%q): %v", tt.stmt, err)
			continue
		}
		if st.Main != tt.main || st.ReadOnly != tt.readOnly || st.ReturnsRows != tt.returnsRows {
			t.Errorf("Inspect(%q) = %+v, want main=%s ro=%v rows=%v", tt.stmt, st, tt.main, tt.readOnly, tt.returnsRows)
		}
	}
}
