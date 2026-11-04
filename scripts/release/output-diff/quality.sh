#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 --agent JSON 출력이 같은지 대조한다.
#
# 사용: scripts/release/output-diff/quality.sh <일반 바이너리> <garble 바이너리>
# 두 바이너리는 현재 기계에서 실행되는 것이어야 한다. 네트워크·저장소 상태에 기대지 않도록
# 고정 보고서(testdata/lcov.info)로 성공 봉투를, 보고서가 없는 빈 git 저장소로 오류 봉투(not_found)를 낸다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"; garble="$2"
root="$(cd "$(dirname "$0")/../../.." && pwd)"
report="$root/scripts/release/output-diff/testdata/quality-lcov.info"
empty="$(mktemp -d)"
trap 'rm -rf "$empty"' EXIT
git -C "$empty" init -q

run_cases() {
  local bin="$1"
  "$bin" --agent coverage summary --path "$root" --report "$report"
  "$bin" --agent coverage summary --path "$empty" || true
}

a="$(run_cases "$plain")"
b="$(run_cases "$garble")"

if ! printf '%s' "$a" | grep -q '"status": "ok"' || ! printf '%s' "$a" | grep -q '"code": "not_found"'; then
  echo "::error::일반 빌드본의 출력이 기대와 다르다(성공·not_found 봉투 모두 있어야 한다):" >&2
  printf '%s\n' "$a" | head -30 >&2
  exit 1
fi
if [ "$a" != "$b" ]; then
  echo "::error::일반 ↔ garble JSON 출력이 다르다" >&2
  diff <(printf '%s\n' "$a") <(printf '%s\n' "$b") | head -30 >&2 || true
  exit 1
fi
echo "ok quality-cli — JSON 출력 동일"
