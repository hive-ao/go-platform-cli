#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본이 같은 JSON을 내는지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/aws.sh <일반 바이너리> <garble 바이너리>
#
# 네트워크·자격증명 없이 돌 수 있는 호출만 쓴다. 설정 파일(yaml 태그 해석)·성공 봉투·표/JSON/YAML 출력·
# 오류 봉투(프로필 누락)를 모두 거치므로, 난독화가 필드 이름을 바꾸면 여기서 드러난다.
# 바이너리는 실행 가능한 플랫폼(보통 linux-amd64)이어야 한다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"
garble="$2"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

cat > "$tmp/config.yaml" <<'YAML'
default:
  profile: beta
profiles:
  alpha:
    access_key_id: AKIAEXAMPLE0000000
    secret_access_key: dummy-secret-a
    region: ap-northeast-2
  beta:
    access_key_id: AKIAEXAMPLE0000001
    secret_access_key: dummy-secret-b
    region: us-east-1
YAML
chmod 600 "$tmp/config.yaml"
cfg="$tmp/config.yaml"

# 호출마다 "<이름>|<인자…>" 형태. 종료 코드까지 출력에 포함해 대조한다.
cases=(
  "agent|config profile list --agent --config $cfg"
  "json|config profile list --json --config $cfg"
  "yaml|config profile list --yaml --config $cfg"
  "table|config profile list --config $cfg"
  "empty|config profile list --agent --config $tmp/missing.yaml"
  "profile-error|whoami --agent --config $cfg --profile nope"
)

run() { # <바이너리> <인자…>
  local bin="$1"; shift
  # shellcheck disable=SC2068
  { "$bin" $@ 2>&1; echo "exit=$?"; } || true
}

fail=0
for c in "${cases[@]}"; do
  name="${c%%|*}"
  args="${c#*|}"
  run "$plain" $args | sed "s#$tmp#TMP#g" > "$tmp/plain.out"
  run "$garble" $args | sed "s#$tmp#TMP#g" > "$tmp/garble.out"
  if ! diff -u "$tmp/plain.out" "$tmp/garble.out" > "$tmp/diff.out"; then
    echo "::error::[$name] 일반·garble 출력이 다르다:" >&2
    sed 's/^/    /' "$tmp/diff.out" >&2
    fail=1
  elif [ ! -s "$tmp/plain.out" ] || ! grep -q '^exit=' "$tmp/plain.out"; then
    echo "::error::[$name] 출력이 비었다" >&2
    fail=1
  else
    echo "ok: $name"
  fi
done
exit "$fail"
