// @author Seok Kyun. Choi.
// @since 2026-11-04
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-platform-cli/pkg/guard"
)

type envelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Error  struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// isolate points the allow file at an empty temp path so the developer's own
// ~/.config/hive-cli/allow.yaml never opens anything in tests.
func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Cleanup(guard.SetPathForTest(filepath.Join(dir, "allow.yaml")))
	return dir
}

func runAgent(t *testing.T, args ...string) (envelope, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := Run(append(args, "--agent"), &stdout, &stderr)
	var env envelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("stdout이 JSON이 아니다: %q (stderr %q)", stdout.String(), stderr.String())
	}
	return env, exit
}

func newDB(t *testing.T, dir string) string {
	t.Helper()
	db := filepath.Join(dir, "t.db")
	for _, sql := range []string{
		"CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, deleted_at TEXT)",
		"INSERT INTO users (name) VALUES ('a'), ('b')",
	} {
		if env, exit := runAgent(t, "query", "--db", db, "--create", "--sql", sql); exit != 0 {
			t.Fatalf("%s: exit=%d env=%+v", sql, exit, env)
		}
	}
	return db
}

// 거절 문장은 DB 파일을 열기 전에 blocked로 끝난다 — 없는 파일이어도, --create여도 만들지 않는다.
func TestBlockedBeforeOpen(t *testing.T) {
	dir := isolate(t)
	missing := filepath.Join(dir, "none.db")
	for _, sql := range []string{
		"DELETE FROM users",
		"drop table users",
		"REPLACE INTO users VALUES (1, 'x', NULL)",
		"INSERT OR REPLACE INTO users VALUES (1, 'x', NULL)",
		"VACUUM INTO '/tmp/copy.db'",
		"SELECT 1; SELECT 2",
		"select 1; delete from users",
		"ATTACH DATABASE '/tmp/x.db' AS x",
		"DETACH x",
		"SELECT load_extension('/tmp/x.so')",
		"CREATE TRIGGER tr AFTER INSERT ON users BEGIN SELECT 1 END",
		"PRAGMA journal_mode = WAL",
		"PRAGMA writable_schema",
		"BEGIN",
	} {
		t.Run(sql, func(t *testing.T) {
			env, exit := runAgent(t, "query", "--db", missing, "--create", "--sql", sql)
			if exit != 2 || env.Status != "error" || env.Error.Code != "blocked" {
				t.Errorf("exit=%d env=%+v", exit, env)
			}
			if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("거절된 문장이 DB 파일을 만들었다")
			}
		})
	}
}

func TestDeleteFollowsAllowList(t *testing.T) {
	dir := isolate(t)
	db := newDB(t, dir)

	env, exit := runAgent(t, "query", "--db", db, "--sql", "DELETE FROM users WHERE id = 1")
	if exit != 2 || env.Error.Code != "blocked" || !strings.Contains(env.Error.Message, "query DELETE") {
		t.Fatalf("기본 막힘: exit=%d env=%+v", exit, env)
	}

	if err := os.WriteFile(filepath.Join(dir, "allow.yaml"), []byte("sqlite-cli:\n  - query DELETE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env, exit = runAgent(t, "query", "--db", db, "--sql", "DELETE FROM users WHERE id = 1")
	if exit != 0 || string(env.Data) != `{"columns":[],"rows":[],"rows_affected":1}` {
		t.Fatalf("허용된 DELETE: exit=%d env=%+v data=%s", exit, env, env.Data)
	}
	for _, sql := range []string{"DROP TABLE users", "DELETE FROM users; SELECT 1", "ATTACH 'x.db' AS x"} {
		if env, exit := runAgent(t, "query", "--db", db, "--sql", sql); exit != 2 || env.Error.Code != "blocked" {
			t.Errorf("%q는 DELETE가 열려도 막혀야 한다: exit=%d env=%+v", sql, exit, env)
		}
	}
}

func TestMissingDBIsNotCreated(t *testing.T) {
	dir := isolate(t)
	missing := filepath.Join(dir, "none.db")
	for _, args := range [][]string{
		{"query", "--db", missing, "--sql", "SELECT 1"},
		{"query", "--db", missing, "--sql", "CREATE TABLE t (a)"},
		{"tables", "--db", missing},
		{"schema", "--db", missing},
	} {
		env, exit := runAgent(t, args...)
		if exit != 4 || env.Error.Code != "not_found" {
			t.Errorf("%v: exit=%d env=%+v", args, exit, env)
		}
		if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%v가 DB 파일을 만들었다", args)
		}
	}
}

func TestQueryReadWrite(t *testing.T) {
	dir := isolate(t)
	db := newDB(t, dir)

	env, exit := runAgent(t, "query", "--db", db, "--sql", "SELECT id, name, deleted_at FROM users ORDER BY id")
	if want := `{"columns":["id","name","deleted_at"],"rows":[[1,"a",null],[2,"b",null]],"rows_affected":0}`; exit != 0 || string(env.Data) != want {
		t.Errorf("select: exit=%d data=%s", exit, env.Data)
	}
	env, exit = runAgent(t, "query", "--db", db, "--sql", "UPDATE users SET name = 'c' WHERE id = 2")
	if exit != 0 || string(env.Data) != `{"columns":[],"rows":[],"rows_affected":1}` {
		t.Errorf("update: exit=%d data=%s", exit, env.Data)
	}
	env, exit = runAgent(t, "query", "--db", db, "--sql", "INSERT INTO users (name) VALUES ('d') RETURNING id, name")
	if exit != 0 || string(env.Data) != `{"columns":["id","name"],"rows":[[3,"d"]],"rows_affected":0}` {
		t.Errorf("returning: exit=%d data=%s", exit, env.Data)
	}
	env, exit = runAgent(t, "query", "--db", db, "--sql", "SELECT * FROM nope")
	if exit != 1 || env.Error.Code != "query" {
		t.Errorf("없는 테이블: exit=%d env=%+v", exit, env)
	}
}

func TestTablesAndSchema(t *testing.T) {
	dir := isolate(t)
	db := newDB(t, dir)
	if _, exit := runAgent(t, "query", "--db", db, "--sql", "CREATE VIEW v AS SELECT name FROM users"); exit != 0 {
		t.Fatal("create view")
	}

	env, exit := runAgent(t, "tables", "--db", db)
	if exit != 0 || string(env.Data) != `[{"name":"users","type":"table"},{"name":"v","type":"view"}]` {
		t.Errorf("tables: exit=%d data=%s", exit, env.Data)
	}
	env, exit = runAgent(t, "schema", "--db", db, "--table", "V")
	if exit != 0 || !strings.Contains(string(env.Data), `"sql":"CREATE VIEW v AS SELECT name FROM users"`) || strings.Contains(string(env.Data), "CREATE TABLE") {
		t.Errorf("schema --table: exit=%d data=%s", exit, env.Data)
	}
	env, exit = runAgent(t, "schema", "--db", db, "--table", "nope")
	if exit != 4 || env.Error.Code != "not_found" {
		t.Errorf("없는 테이블: exit=%d env=%+v", exit, env)
	}

	var stdout, stderr bytes.Buffer
	if exit := Run([]string{"schema", "--db", db}, &stdout, &stderr); exit != 0 {
		t.Fatalf("schema human: exit=%d %s", exit, stderr.String())
	}
	if want := "CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, deleted_at TEXT);\nCREATE VIEW v AS SELECT name FROM users;\n"; stdout.String() != want {
		t.Errorf("schema human = %q", stdout.String())
	}
}

func TestBlockedHumanMode(t *testing.T) {
	dir := isolate(t)
	var stdout, stderr bytes.Buffer
	exit := Run([]string{"query", "--db", filepath.Join(dir, "x.db"), "--sql", "DROP TABLE x"}, &stdout, &stderr)
	if exit != 2 || stdout.Len() != 0 {
		t.Errorf("exit=%d stdout=%q", exit, stdout.String())
	}
	if !strings.Contains(stderr.String(), "DROP") || strings.Count(strings.TrimSpace(stderr.String()), "\n") != 0 {
		t.Errorf("stderr가 한 줄 오류가 아니다: %q", stderr.String())
	}
}

func TestUsageErrorsAreJSONInAgentMode(t *testing.T) {
	dir := isolate(t)
	db := filepath.Join(dir, "x.db")
	for _, args := range [][]string{
		{"query"},
		{"query", "--db", db},
		{"query", "--db", db, "--sql", "  "},
		{"query", "--db", " ", "--sql", "SELECT 1"},
		{"query", "--db", db, "--sql", "SELECT 1", "--timeout", "0s"},
		{"query", "--db", db, "--sql", "SELECT 1", "--nope"},
		{"tables"},
	} {
		env, exit := runAgent(t, args...)
		if exit != 1 || env.Status != "error" || env.Error.Code != "usage" {
			t.Errorf("%v: exit=%d env=%+v", args, exit, env)
		}
	}
}
