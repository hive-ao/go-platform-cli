#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 JSON 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/ga4.sh <일반 바이너리> <garble 바이너리>
# 네트워크·자격증명 없이 JSON을 내는 경로만 쓴다 — 설정 파일이 없을 때의 오류 봉투,
# config profile list --agent. garble은 json 태그 없는 필드 이름을 바꾸므로 출력 구조체가
# 태그를 잃으면 여기서 걸린다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
garbled="$(cd "$(dirname "$2")" && pwd)/$(basename "$2")"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/empty" "$work/example"
cat > "$work/example/config.yaml" <<'YAML'
default:
  default_property: "123456789"
  timeout: 30
profiles:
  work:
    credentials_file: /nonexistent/work-key.json
    default_property: "987654321"
YAML

# 이름 | HOME | 인자…
run() {
  local bin="$1" home="$2"; shift 2
  HOME="$home" GA4_CLI_PROFILE= "$bin" "$@" 2>&1 || true
}

fail=0
check() {
  local name="$1" home="$2"; shift 2
  local a b
  a="$(run "$plain" "$home" "$@")"
  b="$(run "$garbled" "$home" "$@")"
  if [ "$a" != "$b" ]; then
    echo "::error::JSON 출력이 다르다: $name" >&2
    diff <(echo "$a") <(echo "$b") | sed 's/^/    /' >&2 || true
    fail=1
  elif ! echo "$a" | grep -q '{'; then
    echo "::error::JSON을 내지 않았다: $name — 출력: $a" >&2
    fail=1
  else
    echo "ok: $name"
  fi
}

check "설정 없음 오류 봉투" "$work/empty" --agent account summaries
check "profile list (설정 없음)" "$work/empty" --agent config profile list
check "profile list (프로필 여럿)" "$work/example" --agent --config "$work/example/config.yaml" config profile list
exit "$fail"
