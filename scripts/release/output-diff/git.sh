#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 --agent JSON 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/git.sh <일반 바이너리> <garble 바이너리>
# 두 바이너리는 현재 머신에서 실행 가능해야 한다(CI에서는 linux-amd64).
# 대조 명령은 네트워크 없이 결정적인 두 가지다.
#   1. 임시 git 저장소에 `--path <repo> --agent status` (성공 봉투)
#   2. 없는 경로에 `--path <없는 경로> --agent status` (오류 봉투)
# 루트 명령은 플래그를 직접 파싱하므로 `--path`를 `--agent`보다 앞에 둔다.
# 경로가 출력에 섞이므로 임시 디렉터리 경로는 두 빌드가 같은 값을 쓴다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
garbled="$(cd "$(dirname "$2")" && pwd)/$(basename "$2")"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
repo="$work/repo"
missing="$work/missing"
git init -q "$repo"
export LC_ALL=C

run() { # <바이너리> <경로> — 종료 코드까지 출력에 포함한다
  local rc=0
  "$1" --path "$2" --agent status || rc=$?
  echo "exit=$rc"
}

fail=0
for case_path in "$repo" "$missing"; do
  run "$plain" "$case_path" > "$work/plain.out" 2>&1 || true
  run "$garbled" "$case_path" > "$work/garble.out" 2>&1 || true
  if ! diff -u "$work/plain.out" "$work/garble.out"; then
    echo "::error::일반 ↔ garble JSON 출력이 다르다 (경로: $case_path)" >&2
    fail=1
  fi
done
# 비교가 빈 출력끼리의 일치가 되지 않도록 성공 봉투가 실제로 JSON인지 본다.
run "$plain" "$repo" > "$work/check.out" 2>&1 || true
grep -q '"status": "success"' "$work/check.out" || { echo "::error::성공 봉투가 나오지 않았다" >&2; fail=1; }
run "$plain" "$missing" > "$work/check.out" 2>&1 || true
grep -q '"status": "error"' "$work/check.out" || { echo "::error::오류 봉투가 나오지 않았다" >&2; fail=1; }
exit "$fail"
