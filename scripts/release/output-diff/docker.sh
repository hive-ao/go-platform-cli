#!/usr/bin/env bash
# 일반 빌드본과 garble 빌드본의 출력이 같은지 대조한다. 다르면 종료 코드 1.
#
# 사용: scripts/release/output-diff/docker.sh <일반 바이너리> <garble 바이너리>
# Docker 데몬 없이 도는 것만 쓴다(출력과 종료 코드 모두 비교).
#   1. rm x --agent                    — 허용 목록이 없어 막히는 not_allowed 봉투(종료 2, docker를 부르지 않는다)
#   2. --help                          — cobra 명령 트리
#   3. ps --all --agent                — 가짜 docker(DOCKER_CLI_DOCKER_BIN)가 내는 JSON 줄을 읽는 성공 봉투
#   4. top web --agent                 — 가짜 docker의 표를 나누는 성공 봉투
#   5. ps --agent (데몬 꺼짐)          — 가짜 docker의 데몬 연결 실패를 daemon 봉투로(종료 6)
# 임시 디렉터리 경로가 메시지에 섞이므로 두 빌드가 같은 경로를 쓴다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용: $0 <일반 바이너리> <garble 바이너리>" >&2
  exit 2
fi
plain="$1"; garble="$2"
source "$(dirname "$0")/_allow-closed.sh"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fake="$work/docker"
cat > "$fake" <<'EOF'
#!/bin/sh
# 가짜 docker — 받은 하위 명령에 따라 정해 둔 출력을 낸다.
case "$1" in
  ps)
    if [ -n "$FAKE_DAEMON_DOWN" ]; then
      echo "Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?" >&2
      exit 1
    fi
    printf '%s\n' '{"Command":"\"sleep 300\"","ID":"336d1389f209","Image":"busybox","Names":"web","Ports":"0.0.0.0:8080->80/tcp","State":"running","Status":"Up 2 minutes"}'
    printf '%s\n' '{"Command":"\"nginx -g daemon off;\"","ID":"9a1b2c3d4e5f","Image":"nginx:1.27","Names":"proxy","Ports":"","State":"exited","Status":"Exited (0) 1 hour ago"}'
    ;;
  top)
    printf '%s\n' 'UID                 PID                 PPID                C                   STIME               TTY                 TIME                CMD'
    printf '%s\n' 'root                15846               15821               0                   15:44               ?                   00:00:00            sleep 300'
    ;;
  *) echo "가짜 docker: 모르는 명령 $1" >&2; exit 1 ;;
esac
EOF
chmod +x "$fake"

run() { # <바이너리> <인자…>
  local bin="$1"; shift
  local out code=0
  out="$(env -u DOCKER_HOST -u DOCKER_CONTEXT DOCKER_CLI_DOCKER_BIN="$fake" "$bin" "$@" 2>&1)" || code=$?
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

check "not_allowed 봉투" '"code": "not_allowed"' rm x --agent
check "--help" 'Available Commands' --help
check "ps JSON 줄 파싱" '"Names": "proxy"' ps --all --agent
check "top 표 파싱" '"sleep 300"' top web --agent
FAKE_DAEMON_DOWN=1 check "daemon 봉투" '"code": "daemon"' ps --agent
exit "$fail"
