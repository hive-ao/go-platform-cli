#!/usr/bin/env bash
# package.sh 테스트 — 가짜 실행 파일(빌드 없이)로 dist를 만들어 자산 이름·내용·formula를 본다.
# 사용: scripts/release/package_test.sh   (nfpm이 PATH나 $(go env GOPATH)/bin에 있어야 한다 — make nfpm-install)
set -uo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT
if command -v go >/dev/null 2>&1; then PATH="$(go env GOPATH)/bin:$PATH"; fi
command -v nfpm >/dev/null 2>&1 || { echo "nfpm이 없다 — make nfpm-install" >&2; exit 2; }

pass=0; failn=0
judge() { # <이름> <얻은 값> <기대 값>
  if [ "$2" = "$3" ]; then echo "ok   $1"; pass=$((pass + 1)); else echo "FAIL $1: $2 (기대 $3)"; failn=$((failn + 1)); fi
}
ls_sorted() { (cd "$1" && ls | LC_ALL=C sort | tr '\n' ' ' | sed 's/ $//'); }

# 시험용 clis.tsv — package.sh는 bin·targets만 본다(cli/<이름> 디렉터리는 필요 없다)
export CLIS_TSV="$t/clis.tsv"
{
  printf 'plain\tplain-cli\t0.1.0\t-\n'
  printf 'mac\tmac-cli\t0.1.0\t-\tdarwin/arm64,darwin/amd64\n'
  printf 'mac1\tmac1-cli\t0.1.0\t-\tdarwin/arm64\n'
  printf 'lin\tlin-cli\t0.1.0\t-\tlinux/amd64\n'
  printf 'bad\tbad-cli\t0.1.0\t-\twindows/amd64\n'
  printf 'ga4\tga4-cli\t0.1.0\t-\n'
} > "$CLIS_TSV"

# fake_dist <dir> <바이너리> <os/arch…> — 실행 파일 흉내(셸 스크립트)
fake_dist() {
  local d="$1" bin="$2" x; shift 2; mkdir -p "$d"
  for x in "$@"; do printf '#!/bin/sh\necho %s %s\n' "$bin" "$x" > "$d/$bin-${x%/*}-${x#*/}"; chmod +x "$d/$bin-${x%/*}-${x#*/}"; done
}
run() { # <CLI> <버전> <dist> — 표준 출력·오류는 버린다
  RELEASE_BASE_URL="https://example.test/dl" "$root/scripts/release/package.sh" "$@" >/dev/null 2>&1
}

# 1) targets 열 없음 → 4개 대상: 실행 파일 4·tar.gz 4·deb 2·rpm 2·formula·SHA256SUMS
d="$t/plain"; fake_dist "$d" plain-cli darwin/arm64 darwin/amd64 linux/arm64 linux/amd64
run plain v1.2.3 "$d"; judge "plain: 종료 코드 0(v 접두 허용)" "$?" 0
judge "plain: 자산 이름" "$(ls_sorted "$d")" \
  "SHA256SUMS plain-cli-1.2.3-1.aarch64.rpm plain-cli-1.2.3-1.x86_64.rpm plain-cli-darwin-amd64 plain-cli-darwin-arm64 plain-cli-linux-amd64 plain-cli-linux-arm64 plain-cli-v1.2.3-darwin-amd64.tar.gz plain-cli-v1.2.3-darwin-arm64.tar.gz plain-cli-v1.2.3-linux-amd64.tar.gz plain-cli-v1.2.3-linux-arm64.tar.gz plain-cli.rb plain-cli_1.2.3_amd64.deb plain-cli_1.2.3_arm64.deb"
(cd "$d" && shasum -a 256 -c SHA256SUMS >/dev/null 2>&1); judge "plain: shasum -c 통과" "$?" 0
judge "plain: SHA256SUMS에 formula·자기 자신은 없다" "$(grep -cE '\.rb$|SHA256SUMS' "$d/SHA256SUMS")" 0
judge "plain: SHA256SUMS 줄 수 = 실행 파일 4 + tar.gz 4 + deb 2 + rpm 2" "$(wc -l < "$d/SHA256SUMS" | tr -d ' ')" 12
judge "plain: tar.gz는 <bin>·LICENSE 두 파일" "$(tar -tzf "$d/plain-cli-v1.2.3-linux-amd64.tar.gz" | LC_ALL=C sort | tr '\n' ' ')" "LICENSE plain-cli "
judge "plain: tar.gz 안 실행 파일은 dist의 것" "$(tar -xzOf "$d/plain-cli-v1.2.3-linux-amd64.tar.gz" plain-cli | sed -n 2p)" "echo plain-cli linux/amd64"
if command -v bsdtar >/dev/null 2>&1; then   # deb(ar)·rpm 안을 여는 데 bsdtar를 쓴다(우분투는 libarchive-tools)
  judge "plain: deb 안에 usr/bin/plain-cli" "$(bsdtar -xOf "$d/plain-cli_1.2.3_amd64.deb" data.tar.gz | bsdtar -tf - | grep -c '^\./usr/bin/plain-cli$')" 1
  judge "plain: rpm 안에 usr/bin/plain-cli" "$(bsdtar -tf "$d/plain-cli-1.2.3-1.x86_64.rpm" | grep -c '^\./usr/bin/plain-cli$')" 1
  judge "plain: deb 버전·아키텍처" "$(bsdtar -xOf "$d/plain-cli_1.2.3_arm64.deb" control.tar.gz | bsdtar -xOf - ./control | grep -E '^(Version|Architecture):' | tr '\n' ' ')" "Version: 1.2.3 Architecture: arm64 "
else
  echo "skip plain: deb·rpm 안 내용(bsdtar 없음)"
fi
f="$d/plain-cli.rb"
judge "plain: formula 클래스 이름" "$(grep -m1 '^class' "$f")" "class PlainCli < Formula"
judge "plain: formula는 darwin·linux 블록과 주소를 모두 가진다" "$(grep -cE '^  on_(macos|linux) do$' "$f")/$(grep -c '^      url "https://example.test/dl/plain-cli-v1.2.3-' "$f")" "2/4"
judge "plain: formula sha256이 SHA256SUMS와 같다" \
  "$(grep -A1 'darwin-arm64.tar.gz' "$f" | sed -n 's/.*sha256 "\(.*\)"/\1/p')" "$(awk '$2 == "plain-cli-v1.2.3-darwin-arm64.tar.gz" {print $1}' "$d/SHA256SUMS")"
judge "plain: formula에 depends_on :macos·:linux 없음" "$(grep -c 'depends_on' "$f")" 0
judge "plain: formula 문법(ruby -c)" "$(ruby -c "$f" 2>&1)" "Syntax OK"

# 2) darwin만 → 실행 파일·tar.gz 2개씩, deb·rpm 없음, formula에 on_linux 없음
d="$t/mac"; fake_dist "$d" mac-cli darwin/arm64 darwin/amd64
run mac 0.0.0-test "$d"; judge "mac: 종료 코드 0" "$?" 0
judge "mac: 자산 이름" "$(ls_sorted "$d")" "SHA256SUMS mac-cli-darwin-amd64 mac-cli-darwin-arm64 mac-cli-v0.0.0-test-darwin-amd64.tar.gz mac-cli-v0.0.0-test-darwin-arm64.tar.gz mac-cli.rb"
f="$d/mac-cli.rb"
judge "mac: formula에 on_linux 없음" "$(grep -c 'on_linux' "$f")" 0
judge "mac: formula에 depends_on :macos" "$(grep -c '^  depends_on :macos$' "$f")" 1
judge "mac: formula 문법(ruby -c)" "$(ruby -c "$f" 2>&1)" "Syntax OK"
(cd "$d" && shasum -a 256 -c SHA256SUMS >/dev/null 2>&1); judge "mac: shasum -c 통과" "$?" 0

# 3) 아키텍처 하나(darwin/arm64) → on_arm·on_intel 없이 depends_on arch
d="$t/mac1"; fake_dist "$d" mac1-cli darwin/arm64
run mac1 0.1.0 "$d"; judge "mac1: 종료 코드 0" "$?" 0
f="$d/mac1-cli.rb"
judge "mac1: formula는 depends_on arch: :arm64와 주소 하나" "$(grep -c 'depends_on arch: :arm64' "$f")/$(grep -c '^    url ' "$f")/$(grep -c 'on_intel' "$f")" "1/1/0"
judge "mac1: formula 문법(ruby -c)" "$(ruby -c "$f" 2>&1)" "Syntax OK"

# 4) linux만 → formula에 depends_on :linux, on_macos 없음, deb·rpm 한 쌍
d="$t/lin"; fake_dist "$d" lin-cli linux/amd64
run lin 0.1.0 "$d"; judge "lin: 종료 코드 0" "$?" 0
judge "lin: 자산 이름" "$(ls_sorted "$d")" "SHA256SUMS lin-cli-0.1.0-1.x86_64.rpm lin-cli-linux-amd64 lin-cli-v0.1.0-linux-amd64.tar.gz lin-cli.rb lin-cli_0.1.0_amd64.deb"
judge "lin: formula에 on_macos 없음·depends_on :linux" "$(grep -c 'on_macos' "$d/lin-cli.rb")/$(grep -c '^  depends_on :linux$' "$d/lin-cli.rb")" "0/1"

# 5) 숫자가 든 바이너리 이름의 클래스 이름
d="$t/ga4"; fake_dist "$d" ga4-cli darwin/arm64 darwin/amd64 linux/arm64 linux/amd64
run ga4 0.1.0 "$d"; judge "ga4: formula 클래스 이름" "$(grep -m1 '^class' "$d/ga4-cli.rb")" "class Ga4Cli < Formula"

# 6) 실패 — 실행 파일이 빠졌을 때·잘못된 대상·잘못된 버전·없는 CLI
d="$t/missing"; fake_dist "$d" plain-cli darwin/arm64
run plain 1.0.0 "$d"; judge "실행 파일이 빠지면 실패" "$([ $? -ne 0 ] && echo fail)" fail
d="$t/bad"; mkdir -p "$d"
run bad 1.0.0 "$d"; judge "지원하지 않는 대상이면 실패" "$([ $? -ne 0 ] && echo fail)" fail
run plain 1.0 "$t/plain"; judge "X.Y.Z가 아닌 버전이면 실패" "$([ $? -ne 0 ] && echo fail)" fail
run nope 1.0.0 "$t/plain"; judge "clis.tsv에 없는 CLI면 실패" "$([ $? -ne 0 ] && echo fail)" fail

# 7) 같은 dist에 다시 돌려도 같은 결과 — 덜 끝난 릴리스를 다시 올려도 formula 체크섬과 tar.gz가 어긋나지 않는다
d="$t/plain"; sums() { (cd "$d" && shasum -a 256 plain-cli.rb *.tar.gz *.deb *.rpm | cut -d' ' -f1 | tr '\n' ' '); }
before="$(sums)"; sleep 2
run plain 1.2.3 "$d"; judge "다시 돌려도 formula·tar.gz·deb·rpm이 같다" "$(sums)" "$before"

echo "통과 $pass, 실패 $failn"
[ "$failn" -eq 0 ]
