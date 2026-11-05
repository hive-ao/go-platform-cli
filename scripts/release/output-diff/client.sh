#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/client.sh <일반 바이너리> <garble 바이너리>
# 바깥 네트워크 없이 도는 것만 쓴다(출력과 종료 코드 모두 비교). 소요 시간 필드가 나오는 성공 결과는 쓰지 않는다.
#   1. http DELETE --agent            — 허용 목록이 막는 not_allowed 봉투(종료 2). 실제 허용 파일이 있으면 _allow-closed.sh가 멈춘다
#   2. http GET 127.0.0.1:1 --agent   — 닫힌 포트, network 봉투(종료 6)
#   3. tcp 127.0.0.1:1 --agent        — 닫힌 포트, network 봉투(종료 6)
#   4. http TRACE --agent             — 지원하지 않는 메서드, usage 봉투(종료 1)
#   5. dns --type BOGUS --agent       — usage 봉투(종료 1)
#   6. ws http:// --agent             — usage 봉투(종료 1)
#   7. --help · http --help           — cobra 명령 트리·플래그
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"; garble="$2"
source "$(dirname "$0")/_allow-closed.sh"

run() { # <바이너리> <인자…>
  local bin="$1"; shift
  local out code=0
  out="$(env -u HTTPS_PROXY -u HTTP_PROXY -u https_proxy -u http_proxy -u NO_PROXY -u no_proxy \
    "$bin" "$@" 2>&1)" || code=$?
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

check "not_allowed 봉투" '"code":"not_allowed"' http DELETE http://127.0.0.1:1/x --agent
check "http network 봉투" '"code":"network"' http GET http://127.0.0.1:1/ --agent
check "tcp network 봉투" '"code":"network"' tcp 127.0.0.1:1 --agent
check "http usage 봉투" '"code":"usage"' http TRACE http://127.0.0.1:1/ --agent
check "dns usage 봉투" '"code":"usage"' dns example.com --type BOGUS --agent
check "ws usage 봉투" '"code":"usage"' ws http://127.0.0.1:1/ --agent
check "--help" 'Available Commands' --help
check "http --help" '--max-body' http --help
exit "$fail"
