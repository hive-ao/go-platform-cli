#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 JSON 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/slack.sh <일반 바이너리> <garble 바이너리>
# 네트워크·토큰 없이 JSON이 나오는 두 경우를 대조한다.
#   1. config profile list --json  (임시 설정 파일의 프로필 이름·기본 여부)
#   2. channel list --agent        (토큰이 없을 때의 오류 봉투 — 표준 오류로 나온다)
# 임시 HOME에서 돌려 사용자 설정(~/.slack-cli)을 읽지 않고, SLACK_CLI_* 환경변수는 비운다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
garbled="$(cd "$(dirname "$2")" && pwd)/$(basename "$2")"

home="$(mktemp -d)"
trap 'rm -rf "$home"' EXIT
mkdir -p "$home/.slack-cli"
cat > "$home/.slack-cli/config.yaml" <<'YAML'
default:
  profile: work
profiles:
  work: {bot_token: ""}
  personal: {bot_token: ""}
YAML

# 한 바이너리로 케이스 하나를 돌려 출력(표준 출력+표준 오류)과 종료 코드를 낸다.
run_case() {
  local bin="$1"; shift
  local rc=0 out
  out="$(env -i PATH="$PATH" HOME="$home" "$bin" "$@" 2>&1)" || rc=$?
  printf '%s\nexit=%s\n' "$out" "$rc"
}

fail=0
check() {
  local name="$1"; shift
  local a b
  a="$(run_case "$plain" "$@")"
  b="$(run_case "$garbled" "$@")"
  if [ "$(printf '%s\n' "$a" | head -1)" = "" ] || ! printf '%s' "$a" | grep -q '{'; then
    echo "::error::$name: 일반 빌드본이 JSON을 내지 않았다" >&2
    printf '%s\n' "$a" | head -5 >&2
    fail=1; return
  fi
  if [ "$a" != "$b" ]; then
    echo "::error::$name: 일반·garble 출력이 다르다" >&2
    diff <(printf '%s\n' "$a") <(printf '%s\n' "$b") | head -20 >&2 || true
    fail=1; return
  fi
  echo "ok $name"
}

check "config profile list --json" config profile list --json
check "channel list --agent (오류 봉투)" channel list --agent
exit "$fail"
