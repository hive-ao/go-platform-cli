#!/usr/bin/env bash
# 일반 빌드와 garble 빌드가 같은 출력을 내는지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/sonar.sh <일반 바이너리> <garble 바이너리>
# 네트워크·설정 없이 --agent JSON을 내는 명령(organization 없는 cloud → invalid_argument, 종료 3)의
# stdout·stderr(오류 JSON은 stderr)와 종료 코드를 비교한다. garble이 임베드한 SDK 타입·cliutil 봉투의 json 태그를 깨면 여기서 걸린다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"; garble="$2"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT

cases=(
  "--agent --config $tmp/none.yaml --url https://sonarcloud.io --type cloud project list"
  "--agent --config $tmp/none.yaml --url https://sonarcloud.io --type cloud qualitygate status --project x"
)

fail=0
for args in "${cases[@]}"; do
  for which in plain garble; do
    bin="${!which}"; rc=0
    # shellcheck disable=SC2086
    "$bin" $args >"$tmp/$which.out" 2>&1 </dev/null || rc=$?
    echo "$rc" >"$tmp/$which.rc"
  done
  if ! diff -u "$tmp/plain.out" "$tmp/garble.out" || ! diff -u "$tmp/plain.rc" "$tmp/garble.rc"; then
    echo "::error::출력 불일치: $args" >&2; fail=1
  elif [ ! -s "$tmp/plain.out" ]; then
    echo "::error::대조 명령이 아무 출력도 내지 않았다: $args" >&2; fail=1
  else
    echo "일치: $args (종료 $(cat "$tmp/plain.rc"))"
  fi
done
exit "$fail"
