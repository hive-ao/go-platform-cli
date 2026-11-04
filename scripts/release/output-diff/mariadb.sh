#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/mariadb.sh <일반 바이너리> <garble 바이너리>
# DB 접속 없이 도는 것만 쓴다(출력과 종료 코드 모두 비교).
#   1. query --sql "DROP TABLE t" --agent  — 가드가 접속 전에 거절하는 blocked 오류 봉투(종료 2)
#   2. 호스트 없는 query --agent           — config 오류 봉투(종료 1)
#   3. --help                              — cobra 명령 트리
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"; garble="$2"

run() { # <바이너리> <인자…>
  local bin="$1"; shift
  local out code=0
  out="$(env -u MARIADB_HOST -u MARIADB_PORT -u MARIADB_USER -u MARIADB_DATABASE -u MARIADB_PASSWORD "$bin" "$@" 2>&1)" || code=$?
  printf '%s\nexit=%s\n' "$out" "$code"
}

fail=0
check() { # <이름> <기대 문자열> <인자…>
  local name="$1" want="$2"; shift 2
  local a b
  a="$(run "$plain" "$@")"; b="$(run "$garble" "$@")"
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

check "blocked 봉투" '"code":"blocked"' query --sql "DROP TABLE t" --agent
check "config 봉투" '"code":"config"' query --sql "SELECT 1" --agent
check "--help" 'Available Commands' --help
exit "$fail"
