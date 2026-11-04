#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본이 같은 출력을 내는지 대조한다. 다르면 종료 코드 1.
#
# 네트워크 없이 도는 두 가지를 비교한다.
#   - config profile list --agent : JSON 출력(구조체 json 태그·설정 로딩이 난독화 뒤에도 같은가)
#   - 루트 --help                  : cobra 명령 트리
#
# 사용: scripts/release/output-diff/github.sh <일반 바이너리> <garble 바이너리>
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"; garbled="$2"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cat > "$tmp/config.yaml" <<'YAML'
default:
  profile: work
profiles:
  work:
    token: dummy-work
    host: https://ghe.example.com
  home:
    token: dummy-home
YAML

run() {
  GITHUB_CLI_PROFILE="" "$1" config profile list --agent --config "$tmp/config.yaml"
  "$1" --help
}

run "$plain" > "$tmp/plain.out"
run "$garbled" > "$tmp/garble.out"

if ! grep -q '"name"' "$tmp/plain.out"; then
  echo "::error::일반 빌드본 출력에 프로필 JSON이 없다:" >&2
  head -20 "$tmp/plain.out" >&2
  exit 1
fi
if ! diff -u "$tmp/plain.out" "$tmp/garble.out"; then
  echo "::error::일반 빌드본과 garble 빌드본의 출력이 다르다" >&2
  exit 1
fi
echo "OK: 일반·garble 출력 동일 ($(wc -l < "$tmp/plain.out") 줄)"
