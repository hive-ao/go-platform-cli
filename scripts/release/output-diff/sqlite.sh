#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/sqlite.sh <일반 바이너리> <garble 바이너리>
# 접속할 서버가 없다 — 임시 디렉터리의 DB 파일만 쓴다(출력과 종료 코드 모두 비교).
# 두 바이너리는 같은 경로의 DB를 매번 새로 만들어 쓴다(메시지의 경로까지 같게).
#   1. query --sql "DROP TABLE t" --agent      — 가드가 파일을 열기 전에 거절하는 blocked 봉투(종료 2)
#   2. 없는 DB 파일에 query --agent            — not_found 봉투(종료 4), 파일을 만들지 않음
#   3. query --create로 만든 DB에 CREATE·INSERT RETURNING·SELECT, tables·schema — 성공 봉투·표
#   4. --help                                  — cobra 명령 트리
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"; garble="$2"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
# 개발자의 허용 목록이 끼어들지 않게 없는 파일을 가리킨다.
export HIVE_CLI_ALLOW_FILE="$tmp/allow.yaml"
db="$tmp/t.db"

run() { # <바이너리> <인자…>
  local bin="$1"; shift
  local out code=0
  out="$("$bin" "$@" 2>&1)" || code=$?
  printf '%s\nexit=%s\n' "$out" "$code"
}

# 새 DB에 표를 만들고 쓰고 읽는다. 바이너리마다 같은 경로에서 새로 시작한다.
session() { # <바이너리>
  local bin="$1"
  rm -f "$db"
  run "$bin" query --db "$db" --create --sql "CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, deleted_at TEXT)" --agent
  run "$bin" query --db "$db" --sql "INSERT INTO users (name) VALUES ('a'), ('b') RETURNING id, name" --agent
  run "$bin" query --db "$db" --sql "SELECT id, name, deleted_at FROM users ORDER BY id"
  run "$bin" query --db "$db" --sql "UPDATE users SET name = 'c' WHERE id = 2" --json
  run "$bin" tables --db "$db" --agent
  run "$bin" schema --db "$db"
}

fail=0
compare() { # <이름> <기대 문자열> <일반 출력> <garble 출력>
  local name="$1" want="$2" a="$3" b="$4"
  if [ "$a" != "$b" ]; then
    echo "::error::$name: 일반·garble 출력이 다르다" >&2
    diff <(printf '%s\n' "$a") <(printf '%s\n' "$b") | head -20 >&2 || true
    fail=1; return
  fi
  if ! printf '%s\n' "$a" | grep -qF -- "$want"; then
    echo "::error::$name: 출력에 '$want'가 없다(대조가 의미 없다)" >&2
    printf '%s\n' "$a" | head -5 >&2
    fail=1; return
  fi
  echo "ok $name — 동일"
}
check() { # <이름> <기대 문자열> <인자…>
  local name="$1" want="$2"; shift 2
  compare "$name" "$want" "$(run "$plain" "$@")" "$(run "$garble" "$@")"
}

check "blocked 봉투" '"code":"blocked"' query --db "$tmp/none.db" --sql "DROP TABLE t" --agent
check "not_found 봉투" '"code":"not_found"' query --db "$tmp/none.db" --sql "SELECT 1" --agent
if [ -e "$tmp/none.db" ]; then
  echo "::error::없는 DB 파일이 만들어졌다" >&2
  fail=1
fi
compare "query·tables·schema" '"rows_affected": 1' "$(session "$plain")" "$(session "$garble")"
check "--help" 'Available Commands' --help
exit "$fail"
