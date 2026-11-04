#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본이 같은 JSON을 내는지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/dooray.sh <일반 바이너리> <garble 바이너리>
#
# 네트워크·실제 토큰 없이 JSON을 내는 `cache clear --agent`(더미 host·token)를 임시 HOME에서 돌린다.
# garble은 리플렉션으로 읽는 필드 이름을 바꿀 수 있어, json 태그가 빠진 출력 구조체가 있으면
# 이 대조에서 걸린다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi

home="$(mktemp -d)"
trap 'rm -rf "$home"' EXIT

run() { HOME="$home" "$1" cache clear --agent --host https://dooray.invalid --token dummy; }

plain="$(run "$1")"
garbled="$(run "$2")"

if [ "$plain" != "$garbled" ]; then
  echo "::error::일반 빌드와 garble 빌드의 JSON 출력이 다르다" >&2
  diff <(echo "$plain") <(echo "$garbled") >&2 || true
  exit 1
fi
echo "JSON 출력 동일: $plain"
