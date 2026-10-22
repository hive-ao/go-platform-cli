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

		// 거절 — 키워드
		{"delete", "DELETE FROM t", true, "DELETE"},
		{"lower mixed", "dElEtE from t", true, "DELETE"},
		{"drop", "DROP TABLE t", true, "DROP"},
		{"truncate", "TRUNCATE TABLE t", true, "TRUNCATE"},
		{"tabs newlines", "\n\t DROP\t\nTABLE t", true, "DROP"},
		{"comment before keyword", "/*x*/DROP TABLE t", true, "DROP"},
		{"keyword after line comment", "-- hi\nDELETE FROM t", true, "DELETE"},
		{"keyword after string", "SELECT 'a' FROM t WHERE x IN (SELECT 1) DELETE", true, "DELETE"},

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
