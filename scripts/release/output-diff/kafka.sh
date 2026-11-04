#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 JSON 출력(--agent)이 같은지 대조한다.
#
# 사용: scripts/release/output-diff/kafka.sh <일반 바이너리> <garble 바이너리>
# 네트워크 없이 도는 `config profile list --agent`를 프로필이 여럿인 임시 설정에 돌린다.
# garble은 리플렉션에 쓰이는 이름을 바꿀 수 있어 json 태그가 빠진 필드가 있으면 키가 달라진다.
# 두 출력이 다르거나 기대 키(name·bootstrap_servers·default)가 없으면 종료 코드 1.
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
  bootstrap_servers: ["localhost:9092"]
  profile: prod
profiles:
  prod:
    bootstrap_servers: ["prod-1:9092", "prod-2:9092"]
    client_id: release-check
  dev:
    bootstrap_servers: ["dev-1:9092"]
YAML

run() { "$1" --config "$tmp/config.yaml" config profile list --agent; }

a="$(run "$plain")"
b="$(run "$garbled")"

fail=0
if [ "$a" != "$b" ]; then
  echo "::error::config profile list --agent 출력이 일반 빌드와 garble 빌드에서 다르다" >&2
  diff <(printf '%s\n' "$a") <(printf '%s\n' "$b") >&2 || true
  fail=1
fi
for key in name bootstrap_servers default; do
  if ! printf '%s' "$b" | grep -q "\"$key\""; then
    echo "::error::garble 빌드 출력에 \"$key\" 키가 없다" >&2
    fail=1
  fi
done
[ "$fail" -eq 0 ] && echo "json-diff: 일치 ($(printf '%s' "$b" | wc -c | tr -d ' ')바이트)"
exit "$fail"
