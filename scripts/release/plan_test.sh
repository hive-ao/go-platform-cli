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
# 작업 중인 plan.sh·clis.tsv로 돈다(커밋 전이어도)
cp "$root/scripts/release/plan.sh" "$root/scripts/release/clis.tsv" scripts/release/

pass=0; failn=0
check() { # <이름> <jq 식> <기대값> [plan 인자]
  local name="$1" expr="$2" want="$3"; shift 3
  local got
  got="$(PUBLIC_RELEASE_REPO='' scripts/release/plan.sh "$@" 2>/dev/null | jq -c "$expr")"
  if [ "$got" = "$want" ]; then echo "ok   $name"; pass=$((pass + 1)); else echo "FAIL $name: $got (기대 $want)"; failn=$((failn + 1)); fi
}
tags() { jq -c '[.targets[] | select(.cli == "github" or .cli == "git") | .tag]'; }

check "태그 없으면 clis.tsv first" '[.targets[] | select(.cli=="github") | .tag]' '["cli/github/v0.5.2"]'
check "heavy·gogarble 열이 매트릭스로" '[.builds[] | select(.cli=="aws") | [.heavy, .gogarble]] | unique' '[["-","github.com/hive-ao/*"]]'
check "빌드 매트릭스 = 대상 × 4" '(.builds|length) == (.targets|length)*4' 'true'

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
  b="$(awk -F'\t' -v n="$n" '$1==n {print $2}' scripts/release/clis.tsv)"; p="$(awk -F'\t' -v n="$n" '$1==n {print $3}' scripts/release/clis.tsv)"
  printf '%s\n' "$b-darwin-amd64" "$b-darwin-arm64" "$b-linux-amd64" "$b-linux-arm64" > "$t/fake/self@cli_${n}_v0.9.0"
  printf '%s\n' "$b-darwin-amd64" "$b-darwin-arm64" "$b-linux-amd64" "$b-linux-arm64" > "$t/fake/o_pub@${p}_v0.9.0"
done; }
all
repair() { GITHUB_REPOSITORY=me/repo PATH="$t/bin:$PATH" FAKE="$t/fake" REPAIR_CHECK=1 PUBLIC_RELEASE_REPO=o/pub scripts/release/plan.sh 2>/dev/null | jq -c "$1"; }
judge() { if [ "$2" = "$3" ]; then echo "ok   $1"; pass=$((pass + 1)); else echo "FAIL $1: $2 (기대 $3)"; failn=$((failn + 1)); fi; }
judge "자산이 다 있으면 마무리 대상 없음" "$(repair '.targets|length')" 0
head -2 "$t/fake/self@cli_github_v0.9.0" > "$t/fake/x" && mv "$t/fake/x" "$t/fake/self@cli_github_v0.9.0"
rm "$t/fake/o_pub@kafka-cli_v0.9.0"
judge "비공개 자산 모자람·공개 Release 없음은 그 태그로 마무리" "$(repair '[.targets[] | [.tag, .create_tag]]')" '[["cli/github/v0.9.0",false],["cli/kafka/v0.9.0",false]]' 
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
if PUBLIC_RELEASE_REPO='' scripts/release/plan.sh nope >/dev/null 2>&1; then echo "FAIL 없는 CLI 강제 실행은 실패"; failn=$((failn + 1)); else echo "ok   없는 CLI 강제 실행은 실패"; pass=$((pass + 1)); fi

echo "통과 $pass, 실패 $failn"
[ "$failn" -eq 0 ]
