#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 JSON 출력이 같은지 대조한다.
#
# 사용: scripts/release/output-diff/msgraph.sh <일반 바이너리> <garble 바이너리>
# 설정이 없는 빈 HOME에서 네트워크를 쓰지 않는 명령(`auth status --agent`·`config show --agent`)만
# 돌려 비교한다. 두 바이너리는 현재 기계에서 실행할 수 있어야 한다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
garbled="$(cd "$(dirname "$2")" && pwd)/$(basename "$2")"
source "$(dirname "$0")/_allow-closed.sh"

home="$(mktemp -d)"
trap 'rm -rf "$home"' EXIT

commands=(
  "auth status --agent"
  "config show --agent"
)

fail=0
for c in "${commands[@]}"; do
  # shellcheck disable=SC2086
  a="$(cd "$home" && env -i HOME="$home" PATH="$PATH" "$plain" $c)"
  b="$(cd "$home" && env -i HOME="$home" PATH="$PATH" "$garbled" $c)"
  if [ -z "$a" ]; then
    echo "::error::'$c' 일반 빌드본 출력이 비었다" >&2; fail=1; continue
  fi
  if [ "$a" != "$b" ]; then
    echo "::error::'$c' 출력이 일반 ↔ garble에서 다르다" >&2
    diff <(printf '%s\n' "$a") <(printf '%s\n' "$b") >&2 || true
    fail=1
  else
    echo "ok: $c"
  fi
done
exit "$fail"
