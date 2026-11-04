#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 JSON 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/gitlab.sh <일반 바이너리> <garble 바이너리>
# 가짜 설정 파일로 네트워크 없이 `config profile list --agent`를 두 바이너리에서 돌려 diff한다.
# garble이 json 태그 없는 필드 이름을 바꾸면 출력이 달라져 여기서 걸린다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

cat > "$work/config.yaml" <<'YAML'
default:
  host: "https://gitlab.example.com"
  token: "dummy-token"
  profile: work
profiles:
  work:
    host: "https://gitlab.work.example.com"
    token: "dummy-token-work"
  home:
    host: "https://gitlab.home.example.com"
    token: "dummy-token-home"
YAML

run() {
  GITLAB_CLI_PROFILE= "$1" --config "$work/config.yaml" config profile list --agent
}

run "$1" > "$work/plain.json"
run "$2" > "$work/garble.json"

if [ ! -s "$work/plain.json" ]; then
  echo "::error::일반 빌드본 출력이 비어 있다" >&2
  exit 1
fi
if ! diff -u "$work/plain.json" "$work/garble.json"; then
  echo "::error::일반 빌드본과 garble 빌드본의 JSON 출력이 다르다" >&2
  exit 1
fi
echo "JSON 대조 통과 ($(wc -c < "$work/plain.json") bytes)"
