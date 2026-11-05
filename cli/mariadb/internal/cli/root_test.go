// @author Seok Kyun. Choi.
// @since 2026-10-22
package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

type envelope struct {
	Status string `json:"status"`
	Error  struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"MARIADB_HOST", "MARIADB_PORT", "MARIADB_USER", "MARIADB_PASSWORD", "MARIADB_DATABASE"} {
		t.Setenv(k, "")
	}
	t.Setenv("MARIADB_CLI_PROFILE", "")
	t.Setenv("HOME", t.TempDir())
}

func runAgent(t *testing.T, args ...string) (envelope, int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := Run(append(args, "--agent"), &stdout, &stderr)
	var env envelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("stdout이 JSON이 아니다: %q (stderr %q)", stdout.String(), stderr.String())
	}
	return env, exit, stderr.String()
}

// 거절 문장은 접속 값이 없어도(=접속을 시도할 수 없어도) blocked로 끝나야 한다.
// 포트 1은 닫혀 있어 접속을 시도했다면 network가 나온다.
func TestBlockedBeforeConnect(t *testing.T) {
	cases := []string{
		"DELETE FROM users",
		"drop table users",
		"TRUNCATE TABLE users",
		"SELECT 1; SELECT 2",
		"select 1; delete from users",
		"EXECUTE IMMEDIATE CONCAT('DR','OP TABLE t')",
		"CREATE OR REPLACE TABLE t (id INT)",
		"CALL purge_all()",
		"RENAME TABLE a TO b",
		"SET GLOBAL max_connections = 1",
		"WITH x AS (SELECT 1) UPDATE t SET a = 1",
		"SELECT * FROM t INTO OUTFILE '/tmp/x'",
	}
	for _, sql := range cases {
		t.Run(sql, func(t *testing.T) {
			clearEnv(t)
			env, exit, _ := runAgent(t, "query", "--sql", sql)
			if exit != 2 || env.Status != "error" || env.Error.Code != "blocked" {
				t.Errorf("접속 값 없음: exit=%d env=%+v", exit, env)
			}

			env, exit, _ = runAgent(t, "query", "--sql", sql, "--host", "127.0.0.1", "--port", "1", "--user", "u")
			if exit != 2 || env.Error.Code != "blocked" {
				t.Errorf("닫힌 포트: exit=%d env=%+v", exit, env)
			}
		})
	}
}

func TestBlockedHumanMode(t *testing.T) {
	clearEnv(t)
	var stdout, stderr bytes.Buffer
	exit := Run([]string{"query", "--sql", "DROP DATABASE x"}, &stdout, &stderr)
	if exit != 2 {
		t.Errorf("exit = %d, want 2", exit)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout에 출력이 있다: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "DROP") || strings.Count(strings.TrimSpace(stderr.String()), "\n") != 0 {
		t.Errorf("stderr가 한 줄 오류가 아니다: %q", stderr.String())
	}
}

func TestMissingConfig(t *testing.T) {
	clearEnv(t)
	env, exit, _ := runAgent(t, "query", "--sql", "SELECT 1")
	if exit != 1 || env.Error.Code != "config" || !strings.Contains(env.Error.Message, "MARIADB_HOST") {
		t.Errorf("호스트 없음: exit=%d env=%+v", exit, env)
	}

	t.Setenv("MARIADB_HOST", "127.0.0.1")
	env, exit, _ = runAgent(t, "query", "--sql", "SELECT 1")
	if exit != 1 || env.Error.Code != "config" || !strings.Contains(env.Error.Message, "MARIADB_USER") {
		t.Errorf("사용자 없음: exit=%d env=%+v", exit, env)
	}
}

func TestConnectFailureIsNetwork(t *testing.T) {
	clearEnv(t)
	env, exit, _ := runAgent(t, "query", "--sql", "SELECT 1", "--host", "127.0.0.1", "--port", "1", "--user", "u", "--timeout", "2s")
	if exit != 6 || env.Error.Code != "network" {
		t.Errorf("exit=%d env=%+v", exit, env)
	}
}

func TestUsageErrorsAreJSONInAgentMode(t *testing.T) {
	clearEnv(t)
	for _, args := range [][]string{
		{"query"},
		{"query", "--sql", "  "},
		{"query", "--sql", "SELECT 1", "--nope"},
	} {
		env, exit, _ := runAgent(t, args...)
		if exit != 1 || env.Status != "error" || env.Error.Code != "usage" {
			t.Errorf("%v: exit=%d env=%+v", args, exit, env)
		}
	}
}

// 거절 문장이면 없는 설정 파일 오류보다 가드 오류가 먼저 나온다.
func TestGuardBeforeConfigFile(t *testing.T) {
	clearEnv(t)
	env, exit, _ := runAgent(t, "query", "--sql", "DROP TABLE t", "--config", "/nonexistent/config.yaml")
	if exit != 2 || env.Error.Code != "blocked" {
		t.Errorf("exit=%d env=%+v", exit, env)
	}
}

func TestConfigFileFlagMissingIsConfigError(t *testing.T) {
	clearEnv(t)
	env, exit, _ := runAgent(t, "query", "--sql", "SELECT 1", "--config", "/nonexistent/config.yaml")
	if exit != 1 || env.Error.Code != "config" {
		t.Errorf("exit=%d env=%+v", exit, env)
	}
}
