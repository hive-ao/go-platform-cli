// @author Seok Kyun. Choi.
// @since 2026-10-22
package mariadb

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
		{"trailing semicolon", "SELECT 1;", false, ""},
		{"trailing semicolon and comment", "SELECT 1; -- done\n/* x */ ", false, ""},
		{"identifier deleted_at", "SELECT deleted_at, drop_count FROM t", false, ""},
		{"update", "UPDATE t SET a = 1 WHERE id = 2", false, ""},
		{"keyword in single quote", "SELECT 'DELETE FROM t'", false, ""},
		{"keyword in double quote", `SELECT "drop table t"`, false, ""},
		{"escaped quote then keyword", `SELECT 'it\'s drop'`, false, ""},
		{"doubled quote then keyword", "SELECT 'it''s delete'", false, ""},
		{"backtick identifier", "SELECT `delete` FROM `drop`", false, ""},
		{"line comment dashes", "SELECT 1 -- DROP TABLE t", false, ""},
		{"line comment hash", "SELECT 1 # DELETE", false, ""},
		{"block comment", "SELECT /* TRUNCATE */ 1", false, ""},
		{"split by comment is two tokens", "SELECT 1 DR/**/OP", false, ""},
		{"semicolon in string", "SELECT 'a;b'", false, ""},
		{"minus not comment", "SELECT 1--DROP", true, "DROP"},
		{"lower select", "select 1", false, ""},
		{"show", "SHOW TABLES", false, ""},
		{"desc", "DESC t", false, ""},
		{"describe", "DESCRIBE t", false, ""},
		{"explain", "EXPLAIN SELECT * FROM t", false, ""},
		{"values", "VALUES (1, 2), (3, 4)", false, ""},
		{"help", "HELP 'SELECT'", false, ""},
		{"insert", "INSERT INTO t (a) VALUES (1)", false, ""},
		{"insert select", "INSERT INTO t SELECT * FROM u", false, ""},
		{"paren select union", "(SELECT 1) UNION (SELECT 2)", false, ""},
		{"comment then paren select", "/* x */ ((SELECT 1))", false, ""},
		{"with select", "WITH x AS (SELECT 1 AS a) SELECT a FROM x", false, ""},
		{"with recursive cols", "WITH RECURSIVE x (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM x WHERE n < 3) SELECT n FROM x", false, ""},
		{"with two ctes", "with `a` as (select 1), b as (select 2) select * from a, b;", false, ""},
		{"with update inside cte body text", "WITH x AS (SELECT 'UPDATE') SELECT * FROM x", false, ""},

		// 거절 — 키워드
		{"delete", "DELETE FROM t", true, "DELETE"},
		{"lower mixed", "dElEtE from t", true, "DELETE"},
		{"drop", "DROP TABLE t", true, "DROP"},
		{"truncate", "TRUNCATE TABLE t", true, "TRUNCATE"},
		{"tabs newlines", "\n\t DROP\t\nTABLE t", true, "DROP"},
		{"comment before keyword", "/*x*/DROP TABLE t", true, "DROP"},
		{"keyword after line comment", "-- hi\nDELETE FROM t", true, "DELETE"},
		{"keyword after string", "SELECT 'a' FROM t WHERE x IN (SELECT 1) DELETE", true, "DELETE"},
		{"execute immediate", "EXECUTE IMMEDIATE CONCAT('DR','OP TABLE t')", true, "EXECUTE"},
		{"execute inside select", "SELECT 1 FROM t WHERE EXECUTE", true, "EXECUTE"},
		{"prepare", "PREPARE s FROM 'SELECT 1'", true, "PREPARE"},
		{"call", "CALL purge_all()", true, "CALL"},
		{"select into outfile", "SELECT * FROM t INTO OUTFILE '/tmp/x'", true, "OUTFILE"},
		{"select into dumpfile", "SELECT 1 INTO DUMPFILE '/tmp/x'", true, "DUMPFILE"},
		{"explain delete", "EXPLAIN DELETE FROM t", true, "DELETE"},
		{"delete inside cte", "WITH x AS (DELETE FROM t) SELECT 1", true, "DELETE"},

		// 거절 — 허용 목록 밖 선두 키워드
		{"create or replace", "CREATE OR REPLACE TABLE t (id INT)", true, "CREATE"},
		{"rename", "RENAME TABLE a TO b", true, "RENAME"},
		{"alter", "ALTER TABLE t ADD c INT", true, "ALTER"},
		{"replace", "REPLACE INTO t VALUES (1)", true, "REPLACE"},
		{"load", "LOAD DATA INFILE '/tmp/x' INTO TABLE t", true, "LOAD"},
		{"handler", "HANDLER t OPEN", true, "HANDLER"},
		{"set", "SET GLOBAL max_connections = 1", true, "SET"},
		{"use", "USE mysql", true, "USE"},
		{"analyze", "ANALYZE UPDATE t SET a = 1", true, "ANALYZE"},
		{"table", "TABLE t", true, "TABLE"},
		{"paren create", "(CREATE TABLE t (id INT))", true, "CREATE"},
		{"lead after comment", "-- x\nGRANT ALL ON *.* TO u", true, "GRANT"},

		// 거절 — WITH 본 문장
		{"with update", "WITH x AS (SELECT 1) UPDATE t SET a = 1", true, "UPDATE"},
		{"with insert", "WITH x AS (SELECT 1) INSERT INTO t SELECT * FROM x", true, "INSERT"},
		{"with recursive update", "WITH RECURSIVE x (n) AS (SELECT 1) UPDATE t SET a = 1", true, "UPDATE"},
		{"with no as", "WITH x SELECT 1", true, "WITH"},
		{"with unclosed group", "WITH x AS (SELECT 1", true, "WITH"},
		{"with nothing after", "WITH x AS (SELECT 1)", true, "WITH"},

		// 거절 — 선두 단어 없음
		{"empty", "", true, ""},
		{"comment only", "-- nothing\n/* x */", true, ""},
		{"semicolon only", ";", true, ""},
		{"leading string", "'SELECT 1'", true, ""},
		{"leading backtick", "`select`", true, ""},
		{"paren only", "(", true, ""},

		// 거절 — 구조
		{"executable comment", "SELECT 1 /*! DROP TABLE t */", true, ""},
		{"mariadb executable comment", "SELECT 1 /*M! DROP TABLE t */", true, ""},
		{"executable comment version", "/*!50000 SELECT 1 */", true, ""},
		{"multi statement", "SELECT 1; SELECT 2", true, ""},
		{"double semicolon", "SELECT 1;;", true, ""},
		{"statement after semicolon string", "SELECT 1; 'x'", true, ""},
		{"unterminated single", "SELECT 'abc", true, ""},
		{"unterminated double", `SELECT "abc`, true, ""},
		{"unterminated backtick", "SELECT `abc", true, ""},
		{"unterminated block comment", "SELECT 1 /* abc", true, ""},
		{"trailing backslash in string", `SELECT 'abc\`, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckStatement(tt.stmt)
			if !tt.blocked {
				if err != nil {
					t.Fatalf("통과해야 함: %v", err)
				}
				return
			}
			var be *BlockedError
			if !errors.As(err, &be) {
				t.Fatalf("*BlockedError 기대, got %v", err)
			}
			if be.Keyword != tt.keyword {
				t.Fatalf("Keyword = %q, want %q", be.Keyword, tt.keyword)
			}
		})
	}
}

func TestQueryExecGuardFirst(t *testing.T) {
	c, err := NewClient(Config{Host: "127.0.0.1", Port: 1, User: "u"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	var be *BlockedError
	if _, err := c.Query(t.Context(), "DELETE FROM t"); !errors.As(err, &be) {
		t.Fatalf("Query: *BlockedError 기대, got %v", err)
	}
	if _, err := c.Exec(t.Context(), "DROP TABLE t"); !errors.As(err, &be) {
		t.Fatalf("Exec: *BlockedError 기대, got %v", err)
	}
}

func TestNewClientValidation(t *testing.T) {
	if _, err := NewClient(Config{User: "u"}); err == nil {
		t.Fatal("Host 없으면 오류여야 함")
	}
	if _, err := NewClient(Config{Host: "h"}); err == nil {
		t.Fatal("User 없으면 오류여야 함")
	}
}

func TestCheckStatementOpen(t *testing.T) {
	cases := []struct {
		sql  string
		open []string
		ok   bool
	}{
		{"DELETE FROM t WHERE id = 1", nil, false},
		{"DELETE FROM t WHERE id = 1", []string{"delete"}, true},
		{"DELETE FROM t", []string{"DROP"}, false},
		{"DROP TABLE t", []string{"DROP"}, true},
		{"TRUNCATE t", []string{"TRUNCATE"}, true},
		{"SELECT 1; DELETE FROM t", []string{"DELETE"}, false},
		{"EXECUTE s", []string{"EXECUTE", "DELETE"}, false},
		{"CALL p()", []string{"CALL"}, false},
		{"SELECT * INTO OUTFILE '/x' FROM t", []string{"OUTFILE"}, false},
		{"UPDATE t SET a = (SELECT 1) WHERE id IN (SELECT id FROM u)", nil, true},
		{"CREATE TABLE t (a int)", []string{"CREATE"}, false},
		{"ALTER TABLE t ADD COLUMN IF NOT EXISTS c INT NULL COMMENT 'x' AFTER b", nil, false},
		{"ALTER TABLE t ADD COLUMN c INT", []string{"alter"}, true},
		{"ALTER TABLE t ADD c INT, ADD UNIQUE KEY IF NOT EXISTS u (a, c)", []string{"ALTER"}, true},
		{"ALTER TABLE t DROP INDEX u", []string{"ALTER"}, false},
		{"ALTER TABLE t DROP INDEX u", []string{"ALTER", "DROP"}, true},
		{"ALTER TABLE t ADD c INT; DROP TABLE t", []string{"ALTER", "DROP"}, false},
	}
	for _, c := range cases {
		err := CheckStatementOpen(c.sql, c.open...)
		if (err == nil) != c.ok {
			t.Errorf("%q open=%v: err=%v want ok=%v", c.sql, c.open, err, c.ok)
		}
	}
}
