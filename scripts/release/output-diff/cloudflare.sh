#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 JSON 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 오류 봉투는 stderr로 나오므로 stdout·stderr를 합쳐 대조한다.
# 네트워크 없이 JSON이 나오는 경로는 인증 오류 봉투다 — 빈 HOME·API 토큰 없이
# 명령을 --agent로 돌리면 {"status":"error","error":{"code":"auth",…}}가 나온다.
# 난독화가 json 태그·필드 이름을 깨뜨리면 이 봉투가 달라진다.
#
# 사용: scripts/release/output-diff/cloudflare.sh <일반 바이너리> <garble 바이너리>
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
garbled="$(cd "$(dirname "$2")" && pwd)/$(basename "$2")"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir "$work/home"

# 대조할 명령. 인증 단계에서 끝나 네트워크를 타지 않는 것만 둔다.
commands=(
  "zone list --agent"
  "dns list example.com --agent"
)

fail=0
for c in "${commands[@]}"; do
  for name in plain garbled; do
    bin="${!name}"
    # shellcheck disable=SC2086
    (cd "$work" && env -i HOME="$work/home" PATH="$PATH" "$bin" $c >"$work/$name.out" 2>&1) || true
  done
  if ! grep -q '"code": "auth"' "$work/plain.out"; then
    echo "::error::'$c' 가 인증 오류 JSON을 내지 않았다 — 대조 명령을 고쳐야 한다:" >&2
    sed 's/^/    /' "$work/plain.out" >&2
    fail=1
    continue
  fi
  if ! diff -u "$work/plain.out" "$work/garbled.out"; then
    echo "::error::'$c' 의 JSON 출력이 일반 빌드와 garble 빌드에서 다르다" >&2
    fail=1
  else
    echo "동일: $c"
  fi
done
exit "$fail"
