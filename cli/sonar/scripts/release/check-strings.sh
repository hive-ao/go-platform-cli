#!/usr/bin/env bash
# 바이너리에 비밀 값이 박혀 있는지 문자열로 점검한다. 걸리면 종료 코드 1.
#
# 사용: scripts/release/check-strings.sh <바이너리…>
# 추가 패턴: 환경변수 RELEASE_DENY_PATTERNS(ERE, 여러 개는 | 로 잇는다)를 내장 패턴에 더한다.
set -euo pipefail

if [ "$#" -eq 0 ]; then
  echo "사용: $0 <바이너리…>" >&2
  exit 2
fi

patterns=(
  'AKIA[0-9A-Z]{16}'
  '-----BEGIN [A-Z ]*PRIVATE KEY-----'
  'gh[pousr]_[A-Za-z0-9]{36}'
  'github_pat_'
  'glpat-'
  'xox[abprs]-'
)
if [ -n "${RELEASE_DENY_PATTERNS:-}" ]; then
  patterns+=("$RELEASE_DENY_PATTERNS")
fi
regex="$(IFS='|'; echo "${patterns[*]}")"

# 패턴이 잘못되면 grep이 2로 끝나 "안 걸림"과 구분되지 않으므로 먼저 검증한다.
rc=0; grep -E -- "$regex" </dev/null >/dev/null 2>&1 || rc=$?
if [ "$rc" -gt 1 ]; then
  echo "::error::금지 패턴(RELEASE_DENY_PATTERNS 포함)이 올바른 ERE가 아니다" >&2
  exit 2
fi

fail=0
for f in "$@"; do
  # 없는 파일은 strings 실패(rc=1)가 grep의 "0건"(rc=1)과 구분되지 않아 통과하므로 먼저 막는다.
  if [ ! -f "$f" ]; then
    echo "::error::$f 파일이 없다" >&2
    fail=1
    continue
  fi
  rc=0
  count="$(strings -a "$f" | grep -E -c -- "$regex")" || rc=$?
  if [ "$rc" -gt 1 ]; then
    echo "::error::$f 점검 중 오류(grep 종료 $rc)" >&2
    fail=1
  elif [ "$count" -gt 0 ]; then
    # 걸린 값은 로그에 남기지 않는다 — 위치만 알린다.
    echo "::error::$f 에 금지 패턴과 맞는 문자열이 ${count}줄 들어 있다" >&2
    fail=1
  fi
done
exit "$fail"
