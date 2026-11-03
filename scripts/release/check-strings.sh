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

fail=0
for f in "$@"; do
  hit="$(strings -a "$f" | grep -E -- "$regex" | head -3 || true)"
  if [ -n "$hit" ]; then
    echo "::error::$f 에 금지 패턴이 들어 있다:" >&2
    echo "$hit" | sed 's/^/    /' >&2
    fail=1
  fi
done
exit "$fail"
