#!/usr/bin/env bash
# plan.sh 테스트 — 임시 복제본에 태그·커밋을 만들어 대상·버전 규칙을 본다.
# 사용: scripts/release/plan_test.sh   (저장소 안에서)
set -uo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT
git clone -q --no-local "$root" "$t/r"
cd "$t/r" || exit 1
git config user.email test@example.com; git config user.name test
git tag -l | xargs -r git tag -d >/dev/null
# 작업 중인 plan.sh·lib.sh·clis.tsv로 돈다(커밋 전이어도)
cp "$root/scripts/release/plan.sh" "$root/scripts/release/lib.sh" "$root/scripts/release/clis.tsv" scripts/release/

pass=0; failn=0
check() { # <이름> <jq 식> <기대값> [plan 인자]
  local name="$1" expr="$2" want="$3"; shift 3
  local got
  got="$(CLIS_TSV="${tsv:-}" scripts/release/plan.sh "$@" 2>/dev/null | jq -c "$expr")"
  if [ "$got" = "$want" ]; then echo "ok   $name"; pass=$((pass + 1)); else echo "FAIL $name: $got (기대 $want)"; failn=$((failn + 1)); fi
}
tags() { jq -c '[.targets[] | select(.cli == "github" or .cli == "git") | .tag]'; }

check "태그 없으면 clis.tsv first" '[.targets[] | select(.cli=="github") | .tag]' '["cli/github/v0.5.2"]'
# 태그가 없어 모든 CLI가 대상이다. 기대값은 lib.sh를 거치지 않고 clis.tsv에서 직접 만든다(targets 열이 비면 4개).
matrix="$(awk -F'\t' '!/^#/ && NF {
  col = $5 == "" ? "darwin/arm64,darwin/amd64,linux/arm64,linux/amd64" : $5
  n = split(col, a, ","); for (i = 1; i <= n; i++) print $1 " " a[i] }' scripts/release/clis.tsv |
  LC_ALL=C sort | jq -Rsc 'split("\n") | map(select(length > 0))')"
check "빌드 매트릭스 = CLI마다 clis.tsv targets 대상" '[.builds[] | "\(.cli) \(.os)/\(.arch)"] | sort' "$matrix"

awk -F'\t' '!/^#/ && NF {print $1}' scripts/release/clis.tsv | while read -r n; do git tag "cli/$n/v0.9.0"; done
check "HEAD에 태그 있으면 건너뜀" '.targets|length' '0'

# 덜 끝난 릴리스 마무리(REPAIR_CHECK=1) — 가짜 gh: $t/fake/<repo>@<tag> 파일 내용이 자산 이름
mkdir -p "$t/bin" "$t/fake"
cat > "$t/bin/gh" <<'GH'
#!/usr/bin/env bash
# gh api repos/<owner>/<name>/releases/tags/<tag> --jq ...
path="${2#repos/}"; repo="${path%%/releases/tags/*}"; tag="${path#*/releases/tags/}"
[ "$repo" = "$GITHUB_REPOSITORY" ] && repo=self
f="$FAKE/$(printf '%s@%s' "$repo" "$tag" | tr '/' '_')"
[ -f "$f" ] && cat "$f" || exit 1
GH
chmod +x "$t/bin/gh"
all() { awk -F'\t' '!/^#/ && NF {print $1}' scripts/release/clis.tsv | while read -r n; do
  b="$(awk -F'\t' -v n="$n" '$1==n {print $2}' scripts/release/clis.tsv)"
  printf '%s\n' "$b-darwin-amd64" "$b-darwin-arm64" "$b-linux-amd64" "$b-linux-arm64" > "$t/fake/self@cli_${n}_v0.9.0"
done; }
all
repair() { CLIS_TSV="${tsv:-}" GITHUB_REPOSITORY=me/repo PATH="$t/bin:$PATH" FAKE="$t/fake" REPAIR_CHECK=1 scripts/release/plan.sh 2>/dev/null | jq -c "$1"; }
judge() { if [ "$2" = "$3" ]; then echo "ok   $1"; pass=$((pass + 1)); else echo "FAIL $1: $2 (기대 $3)"; failn=$((failn + 1)); fi; }
judge "자산이 다 있으면 마무리 대상 없음" "$(repair '.targets|length')" 0
head -2 "$t/fake/self@cli_github_v0.9.0" > "$t/fake/x" && mv "$t/fake/x" "$t/fake/self@cli_github_v0.9.0"
rm "$t/fake/self@cli_kafka_v0.9.0"
judge "자산 모자람·Release 없음은 그 태그로 마무리" "$(repair '[.targets[] | [.tag, .create_tag]]')" '[["cli/github/v0.9.0",false],["cli/kafka/v0.9.0",false]]' 
all
check "강제 실행은 HEAD 태그로 다시(create_tag=false)" '[.targets[] | [.tag, .create_tag]]' '[["cli/github/v0.9.0",false]]' github

echo x >> cli/github/README.md; git commit -qam "docs: github README"
check "문서만 바뀌면 건너뜀" '.targets|length' '0'
head -3 "$t/fake/self@cli_aws_v0.9.0" > "$t/fake/x" && mv "$t/fake/x" "$t/fake/self@cli_aws_v0.9.0"
judge "HEAD가 태그 뒤로 가도 빌드 경로가 그대로면 그 태그로 마무리" "$(repair '[.targets[] | [.tag, .create_tag, .last]]')" '[["cli/aws/v0.9.0",false,""]]'
all

echo "// x" >> cli/github/cmd/main.go; git commit -qam "fix: github 고침"
check "fix → patch, 바뀐 CLI만" '[.targets[].tag]' '["cli/github/v0.9.1"]'

echo "// y" >> cli/github/cmd/main.go; git commit -qam "feat(github): 기능"
check "feat → minor" '[.targets[].tag]' '["cli/github/v0.10.0"]'

echo "// z" >> cli/git/cmd/main.go; git commit -qam "feat!: git 깨지는 변경"
check "여러 CLI" '[.targets[].tag]' '["cli/git/v0.10.0","cli/github/v0.10.0"]'

echo "// p" >> pkg/mariadb/doc.go; git commit -qam "fix: pkg/mariadb"
check "clis.tsv paths(pkg/mariadb)도 본다" '[.targets[] | select(.cli=="mariadb") | .tag]' '["cli/mariadb/v0.9.1"]'

# git log 출력이 파이프 버퍼보다 크고 feat가 맨 앞이면 grep -q가 먼저 끝난다 — 버전이 매번 같아야 한다.
pad="$(printf 'x%.0s' $(seq 1 1000))"
for i in $(seq 1 80); do echo "// $i" >> cli/gitlab/cmd/main.go; git commit -qam "fix: $pad $i"; done
echo "// f" >> cli/gitlab/cmd/main.go; git commit -qam "feat(gitlab): 기능"
for i in 1 2 3 4 5 6 7 8 9 10; do
  check "큰 로그에서도 feat → minor(반복 $i)" '[.targets[] | select(.cli=="gitlab") | .tag]' '["cli/gitlab/v0.10.0"]'
done

git checkout -q -b side HEAD~1; echo "// s" >> cli/github/cmd/main.go; git commit -qam "fix: 옆 브랜치"; git tag cli/github/v0.12.0; git checkout -q -
check "기준은 HEAD 밖 태그까지 semver 최대값(역행 없음)" '[.targets[] | select(.cli=="github") | .tag]' '["cli/github/v0.12.1"]'
check "강제 실행은 변경 없어도 patch" '[.targets[].tag]' '["cli/kafka/v0.9.1"]' kafka
if scripts/release/plan.sh nope >/dev/null 2>&1; then echo "FAIL 없는 CLI 강제 실행은 실패"; failn=$((failn + 1)); else echo "ok   없는 CLI 강제 실행은 실패"; pass=$((pass + 1)); fi

# --- clis.tsv targets 열 + 패키지 릴리스 판정 — 시험용 clis.tsv(CLIS_TSV)로 본다.
#   plain    열 없음            → 4개 대상
#   emptycol 열이 있지만 비어 있음 → 4개 대상
#   mac      darwin/arm64,darwin/amd64 → darwin 2개, deb·rpm 없음
#   lin      linux/amd64        → linux 1개
tsv="$t/clis-alt.tsv"
{
  printf 'plain\tplain-cli\t0.1.0\t-\n'
  printf 'emptycol\temptycol-cli\t0.1.0\t-\t\n'
  printf 'mac\tmac-cli\t0.1.0\t-\tdarwin/arm64,darwin/amd64\n'
  printf 'lin\tlin-cli\t0.1.0\t-\tlinux/amd64\n'
} > "$tsv"
four='["darwin/arm64","darwin/amd64","linux/arm64","linux/amd64"]'
bt() { printf '[.builds[] | select(.cli=="%s") | "\\(.os)/\\(.arch)"]' "$1"; }
check "targets 열이 없으면 4개 대상" "$(bt plain)" "$four"
check "targets 열이 비어 있으면 4개 대상" "$(bt emptycol)" "$four"
check "targets가 darwin만이면 darwin 2개" "$(bt mac)" '["darwin/arm64","darwin/amd64"]'
check "targets가 linux/amd64 하나면 1개" "$(bt lin)" '["linux/amd64"]'
check "빌드 매트릭스는 CLI마다 자기 대상만(4+4+2+1)" '.builds|length' '11'
check "targets 열은 대상 목록(.targets)을 바꾸지 않는다" '[.targets[].cli]' '["plain","emptycol","mac","lin"]'
printf 'bad\tbad-cli\t0.1.0\t-\tdarwin/arm64,windows/amd64\n' > "$t/clis-bad.tsv"
if CLIS_TSV="$t/clis-bad.tsv" scripts/release/plan.sh >/dev/null 2>&1; then echo "FAIL 지원하지 않는 대상은 실패"; failn=$((failn + 1)); else echo "ok   지원하지 않는 대상은 실패"; pass=$((pass + 1)); fi

# 릴리스 판정 — 가짜 Release의 자산 이름은 일부러 손으로 적는다(plan.sh·package.sh가 같은 함수를 쓰므로 이름은 시험이 따로 잡는다)
for n in plain emptycol mac lin; do git tag "cli/$n/v0.9.0"; done
fake() { local n="$1"; shift; printf '%s\n' "$@" > "$t/fake/self@cli_${n}_v0.9.0"; }
plain_exe=(plain-cli-darwin-arm64 plain-cli-darwin-amd64 plain-cli-linux-arm64 plain-cli-linux-amd64)
plain_pkg=(plain-cli-v0.9.0-darwin-arm64.tar.gz plain-cli-v0.9.0-darwin-amd64.tar.gz plain-cli-v0.9.0-linux-arm64.tar.gz plain-cli-v0.9.0-linux-amd64.tar.gz
  plain-cli_0.9.0_arm64.deb plain-cli_0.9.0_amd64.deb plain-cli-0.9.0-1.aarch64.rpm plain-cli-0.9.0-1.x86_64.rpm plain-cli.rb SHA256SUMS)
mac_exe=(mac-cli-darwin-arm64 mac-cli-darwin-amd64)
mac_pkg=(mac-cli-v0.9.0-darwin-arm64.tar.gz mac-cli-v0.9.0-darwin-amd64.tar.gz mac-cli.rb SHA256SUMS)
lin_exe=(lin-cli-linux-amd64)
lin_pkg=(lin-cli-v0.9.0-linux-amd64.tar.gz lin-cli_0.9.0_amd64.deb lin-cli-0.9.0-1.x86_64.rpm lin-cli.rb SHA256SUMS)
alt_ok() {
  fake plain "${plain_exe[@]}" "${plain_pkg[@]}"
  fake emptycol emptycol-cli-darwin-arm64 emptycol-cli-darwin-amd64 emptycol-cli-linux-arm64 emptycol-cli-linux-amd64   # 패키지 없는 옛 Release
  fake mac "${mac_exe[@]}" "${mac_pkg[@]}"
  fake lin "${lin_exe[@]}" "${lin_pkg[@]}"
}
alt_ok
judge "패키지 Release·옛 Release가 각자 기준으로 다 있으면 마무리 대상 없음" "$(repair '.targets|length')" 0

alt_ok; fake plain "${plain_exe[@]}" "${plain_pkg[@]:0:7}" plain-cli.rb SHA256SUMS   # x86_64 rpm 하나만 없음
judge "패키지 Release에서 rpm 하나가 빠지면 마무리" "$(repair '[.targets[].cli]')" '["plain"]'
alt_ok; fake plain "${plain_exe[@]}" "${plain_pkg[@]:0:9}"   # SHA256SUMS만 없음 — 올리다 멈춘 모양
judge "SHA256SUMS(맨 마지막에 올린다)가 없으면 마무리" "$(repair '[.targets[].cli]')" '["plain"]'
alt_ok; fake plain "${plain_exe[@]}" "${plain_pkg[0]}"   # 실행 파일 + 패키지 하나 — 패키지 Release로 본다
judge "실행 파일에 패키지가 하나라도 섞이면 패키지 Release로 본다" "$(repair '[.targets[].cli]')" '["plain"]'
alt_ok; fake plain "${plain_exe[@]}"   # 실행 파일 4개뿐 — 패키징 이전의 옛 Release
judge "실행 파일 4개뿐인 옛 Release는 다시 빌드하지 않는다" "$(repair '[.targets[].cli]')" '[]'
alt_ok; fake plain "${plain_exe[0]}" "${plain_exe[1]}" "${plain_exe[2]}"
judge "옛 Release도 실행 파일이 모자라면 마무리" "$(repair '[.targets[].cli]')" '["plain"]'
alt_ok; fake mac "${mac_exe[@]}" "${mac_pkg[@]:0:2}" SHA256SUMS   # formula 없음
judge "darwin만인 CLI도 formula가 없으면 마무리" "$(repair '[.targets[].cli]')" '["mac"]'
alt_ok; fake mac "${mac_exe[@]}"
judge "darwin만인 CLI의 옛 Release(실행 파일 2개)는 그대로 둔다" "$(repair '[.targets[].cli]')" '[]'
alt_ok; fake mac mac-cli-darwin-arm64 "${mac_pkg[@]}"
judge "darwin만인 CLI도 실행 파일이 모자라면 마무리" "$(repair '[.targets[].cli]')" '["mac"]'
alt_ok; fake lin "${lin_exe[@]}" lin-cli-v0.9.0-linux-amd64.tar.gz lin-cli-0.9.0-1.x86_64.rpm lin-cli.rb SHA256SUMS   # deb 없음
judge "linux 대상이 있는데 deb가 없으면 마무리" "$(repair '[.targets[].cli]')" '["lin"]'
alt_ok; rm "$t/fake/self@cli_mac_v0.9.0"
judge "Release가 아예 없으면 마무리" "$(repair '[.targets[].cli]')" '["mac"]'
tsv=

echo "통과 $pass, 실패 $failn"
[ "$failn" -eq 0 ]
