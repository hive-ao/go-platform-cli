#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본이 같은 JSON을 내는지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/grafana.sh <일반 바이너리> <garble 바이너리>
# 네트워크 없이 도는 두 경우를 비교한다(출력과 종료 코드 모두).
#   1. 임시 설정 파일의 `config profile list --agent --json` — 성공 봉투와 json 태그 필드
#   2. 주소·토큰이 빈 설정의 `datasource list --agent --json` — 「설정 필요」 오류 봉투
# garble은 필드 이름도 바꾸므로 출력 구조체의 json 태그가 빠진 필드가 있으면 여기서 어긋난다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"; garble="$2"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

cat > "$tmp/full.yaml" <<'YAML'
default:
  profile: ops
  host: https://legacy.invalid
  token: dummy-default
profiles:
  ops:
    host: https://ops.invalid
    token: dummy-ops
  dev:
    host: https://dev.invalid
    token: dummy-dev
YAML
: > "$tmp/empty.yaml"

# 이 명령들은 환경변수 설정을 읽으므로 비운 채로 돌린다.
run() {
  local bin="$1"; shift
  local out code=0
  out="$(env -u GRAFANA_CLI_PROFILE -u GRAFANA_CLI_HOST -u GRAFANA_CLI_TOKEN "$bin" "$@" 2>&1)" || code=$?
  printf '%s\nexit=%s\n' "$out" "$code"
}

fail=0
check() {
  local name="$1"; shift
  local a b
  a="$(run "$plain" "$@")"; b="$(run "$garble" "$@")"
  if [ "$a" != "$b" ]; then
    echo "::error::$name: 일반·garble 출력이 다르다" >&2
    diff <(printf '%s\n' "$a") <(printf '%s\n' "$b") | head -20 >&2 || true
    fail=1; return
  fi
  if ! printf '%s\n' "$a" | sed '$d' | jq -e . >/dev/null 2>&1; then
    echo "::error::$name: 출력이 JSON이 아니다(대조가 의미 없다)" >&2
    printf '%s\n' "$a" | head -5 >&2
    fail=1; return
  fi
  echo "ok $name — 동일"
}

check "config profile list" config profile list --agent --json --config "$tmp/full.yaml"
check "설정 필요 오류 봉투" datasource list --agent --json --config "$tmp/empty.yaml"
exit "$fail"
