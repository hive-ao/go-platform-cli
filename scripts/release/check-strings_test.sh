#!/usr/bin/env bash
# check-strings.sh 테스트. 사용: scripts/release/check-strings_test.sh
#
# 가짜 키는 실행 중에 조각을 이어 만든다 — 이 파일 자체가 비밀 스캐너에 걸리지 않게.
set -uo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
cs="$here/check-strings.sh"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT

pass=0; failn=0
ok() { echo "ok   $1"; pass=$((pass + 1)); }
ng() { echo "FAIL $1"; failn=$((failn + 1)); }
# expect <이름> <기대 종료 코드> <명령…>  — 출력은 $t/out
expect() {
  local name="$1" want="$2"; shift 2
  local rc=0
  "$@" > "$t/out" 2>&1 || rc=$?
  if [ "$rc" -eq "$want" ]; then ok "$name (종료 $rc)"; else ng "$name (종료 $rc, 기대 $want)"; sed 's/^/     /' "$t/out"; fi
}
# seen <이름> <고정 문자열> — 마지막 출력에 그 문자열이 있어야 한다
seen() { if grep -qF -- "$2" "$t/out"; then ok "$1"; else ng "$1"; fi; }

aws_key="AKIA""QWERTYUIOPASDFGH"            # AKIA + 16
gh_key="ghp""_""$(printf 'a%.0s' $(seq 36))"
slack_key="xox""b-1234-""abcdef"
sonar_key="sq""p_""$(printf 'f%.0s' $(seq 40))"

filler() { seq 1 "$1" | sed 's/^/filler line /'; }

# 깨끗한 파일
filler 1000 > "$t/clean"
expect "깨끗한 파일은 통과" 0 "$cs" "$t/clean"

# 앞쪽에 키 하나, 아주 뒤쪽에 다른 키 — 첫 일치에서 멈추면 뒤의 패턴을 놓친다.
{ echo "$aws_key"; filler 200000; echo "$gh_key"; } > "$t/two"
expect "앞·뒤 키 둘 다 실패" 1 "$cs" "$t/two"
seen "앞쪽 키 패턴 이름 보고" 'aws-access-key'
seen "뒤쪽 키(20만 줄 뒤) 패턴 이름 보고" 'github-token'

# 같은 패턴이 여러 번 — 건수를 끝까지 센다
{ for _ in 1 2 3 4 5; do echo "$aws_key"; filler 10000; done; } > "$t/many"
expect "여러 번 나온 키" 1 "$cs" "$t/many"
seen "건수를 끝까지 셈(5건)" '5건'

# 걸린 값은 로그에 없다
{ filler 10; echo "token=$aws_key"; echo "$gh_key"; echo "$slack_key"; } > "$t/leak"
expect "값 노출 점검 대상 실패" 1 "$cs" "$t/leak"
if grep -qF -e "${aws_key:4}" -e "${gh_key:4}" -e "${slack_key:5}" -e "QWER" "$t/out"; then ng "걸린 값이 로그에 나오지 않음"; else ok "걸린 값이 로그에 나오지 않음"; fi

# 앞에 영숫자가 붙은 진짜 키(Go는 문자열을 구분자 없이 이어 둔다) — 걸려야 한다
{ filler 10; echo "configToken${gh_key}baseURL"; } > "$t/glued"
expect "앞뒤에 영숫자가 붙은 키도 실패" 1 "$cs" "$t/glued"

# garble 난독화 이름표처럼 수천 자 무작위 영숫자 덩어리 안의 우연한 일치 — 건너뛴다(notice)
blob="$(head -c 6000 /dev/urandom | base64 -w0 | tr -dc 'A-Za-z0-9' | head -c 3000)"
{ filler 10; echo "${blob}${gh_key}${blob}"; } > "$t/blob"
expect "난독화 이름표 안 우연한 일치는 통과" 0 "$cs" "$t/blob"
seen "건너뛴 건수를 알림" '건너뛴다'
{ echo "${blob}${gh_key}${blob}"; echo "$aws_key"; } > "$t/blob2"
expect "이름표 안 일치가 있어도 진짜 키는 실패" 1 "$cs" "$t/blob2"
seen "진짜 키 패턴 보고" 'aws-access-key'

# 없는 파일·빈 파일·인자 없음
expect "없는 파일은 실패" 1 "$cs" "$t/nope"
: > "$t/empty"
expect "빈 파일은 실패" 1 "$cs" "$t/empty"
expect "인자 없음은 사용 오류" 2 "$cs"
expect "빈 글롭(없는 파일)과 깨끗한 파일 섞임도 실패" 1 "$cs" "$t/clean" "$t/dist-nothing-*"

# CLI별 패턴
echo "$sonar_key" > "$t/sonar"
expect "공통 패턴만으로는 sonar 토큰 통과" 0 "$cs" "$t/sonar"
expect "--cli sonar 는 sonar 토큰 실패" 1 "$cs" --cli sonar "$t/sonar"
seen "CLI별 패턴 이름 보고" 'sonar:sonar-token'
expect "없는 CLI는 사용 오류" 2 "$cs" --cli nope "$t/clean"

# 추가 패턴 환경변수
echo "corp-secret-123" > "$t/extra"
expect "RELEASE_DENY_PATTERNS 일치는 실패" 1 env RELEASE_DENY_PATTERNS='corp-secret-[0-9]+' "$cs" "$t/extra"
expect "RELEASE_DENY_PATTERNS가 잘못된 ERE면 오류" 2 env RELEASE_DENY_PATTERNS='(' "$cs" "$t/clean"

# clis.tsv의 모든 CLI 패턴이 올바른 ERE
while IFS=$'\t' read -r name _; do
  case "$name" in ''|'#'*) continue ;; esac
  expect "clis.tsv $name 패턴 올바름" 0 "$cs" --cli "$name" "$t/clean"
done < "$here/clis.tsv"

echo "통과 $pass, 실패 $failn"
[ "$failn" -eq 0 ]
