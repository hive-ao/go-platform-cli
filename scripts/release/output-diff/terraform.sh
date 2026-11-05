#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/terraform.sh <일반 바이너리> <garble 바이너리>
# terraform·네트워크 없이 도는 것만 쓴다(출력과 종료 코드 모두 비교).
#   1. apply --agent                       — 허용 목록이 없어 막힌 not_allowed 오류 봉투(종료 3)
#   2. --help                              — cobra 명령 트리
#   3. TERRAFORM_CLI_BIN=<가짜 terraform>   — 미리 적어 둔 JSON을 내는 셸 스크립트로
#      plan --agent(plan -json 스트림 요약), output --agent(민감 값 가림), validate --agent(진단 포함 오류)
#   4. 없는 terraform 경로로 version --agent — not_found 오류 봉투(종료 4)
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"; garble="$2"
source "$(dirname "$0")/_allow-closed.sh"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
export LC_ALL=C

fake="$work/terraform"
cat > "$fake" <<'FAKE'
#!/bin/sh
for a in "$@"; do
  case "$a" in
    -*) ;;
    plan)
      cat <<'J'
{"@level":"info","type":"version","terraform":"1.9.8","ui":"1.2"}
{"@level":"info","type":"planned_change","change":{"resource":{"addr":"terraform_data.a"},"action":"create"}}
{"@level":"info","type":"planned_change","change":{"resource":{"addr":"terraform_data.b"},"action":"delete"}}
{"@level":"info","type":"change_summary","changes":{"add":1,"change":0,"import":0,"remove":1,"operation":"plan"}}
J
      exit 2 ;;
    output)
      echo '{"name":{"sensitive":false,"type":"string","value":"hello"},"pw":{"sensitive":true,"type":"string","value":"hunter2"}}'
      exit 0 ;;
    validate)
      echo '{"format_version":"1.0","valid":false,"error_count":1,"warning_count":0,"diagnostics":[{"severity":"error","summary":"Unclosed configuration block","detail":"no closing brace","range":{"filename":"main.tf","start":{"line":1,"column":14}}}]}'
      exit 1 ;;
    *) echo "unexpected $a" >&2; exit 9 ;;
  esac
done
FAKE
chmod +x "$fake"

run() { # <바이너리> <인자…>
  local bin="$1"; shift
  local out code=0
  out="$(env TERRAFORM_CLI_BIN="$fake" "$bin" "$@" 2>&1)" || code=$?
  printf '%s\nexit=%s\n' "$out" "$code"
}

fail=0
check() { # <이름> <기대 문자열> <인자…>
  local name="$1" want="$2"; shift 2
  local a b
  a="$(run "$plain" "$@")"; b="$(run "$garble" "$@")"
  if [ "$a" != "$b" ]; then
    echo "::error::$name: 일반·garble 출력이 다르다" >&2
    diff <(printf '%s\n' "$a") <(printf '%s\n' "$b") | head -20 >&2 || true
    fail=1; return
  fi
  if ! printf '%s\n' "$a" | grep -qF -- "$want"; then
    echo "::error::$name: 출력에 '$want'가 없다(대조가 의미 없다)" >&2
    printf '%s\n' "$a" | head -5 >&2
    fail=1; return
  fi
  echo "ok $name — 동일"
}

check "not_allowed 봉투" '"code": "not_allowed"' apply --agent
check "--help" 'Available Commands' --help
check "plan 요약" '"has_changes": true' plan --agent
check "output 가림" '"redacted": true' output --agent
check "validate 진단" '"summary": "Unclosed configuration block"' validate --agent
check "not_found 봉투" '"code": "not_found"' --terraform-bin "$work/none" version --agent
exit "$fail"
