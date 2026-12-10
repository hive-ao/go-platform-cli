#!/usr/bin/env bash
# tap-sync.sh 테스트 — 가짜 gh(Release 태그 목록)와 file:// 내려받기 바탕, 임시 탭 클론으로 본다.
# 사용: scripts/release/tap-sync_test.sh
set -uo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT

pass=0; failn=0
judge() { # <이름> <얻은 값> <기대 값>
  if [ "$2" = "$3" ]; then echo "ok   $1"; pass=$((pass + 1)); else echo "FAIL $1: $2 (기대 $3)"; failn=$((failn + 1)); fi
}

# 가짜 gh — `gh api repos/<r>/releases --paginate --jq …`에 $FAKE_TAGS 파일의 태그 이름을 낸다.
mkdir -p "$t/bin"
cat > "$t/bin/gh" <<'GH'
#!/usr/bin/env bash
[ "$1" = api ] && [ "$2" = "repos/me/repo/releases" ] || { echo "가짜 gh: 모르는 호출 $*" >&2; exit 1; }
cat "$FAKE_TAGS"
GH
chmod +x "$t/bin/gh"

export CLIS_TSV="$t/clis.tsv" GITHUB_REPOSITORY=me/repo FAKE_TAGS="$t/tags" RELEASE_DOWNLOAD_BASE="file://$t/dl"
export PATH="$t/bin:$PATH"
{
  printf 'a\ta-cli\t0.1.0\t-\n'
  printf 'b\tb-cli\t0.1.0\t-\n'
  printf 'c\tc-cli\t0.1.0\t-\n'
} > "$CLIS_TSV"

# formula(<bin>, <ver>)를 릴리스 내려받기 자리에 둔다
release() {
  local name="$1" bin="$2" ver="$3"
  mkdir -p "$t/dl/cli/$name/v$ver"
  printf 'class X < Formula\n  version "%s"\nend\n' "$ver" > "$t/dl/cli/$name/v$ver/$bin.rb"
}
tags() { printf '%s\n' "$@" > "$t/tags"; }

# 탭 — 원격(bare)을 달아 push가 안 되는지도 본다
git init -q --bare "$t/remote.git"
git init -q "$t/tap"
git -C "$t/tap" config user.email test@example.com; git -C "$t/tap" config user.name test
git -C "$t/tap" remote add origin "$t/remote.git"
echo "tap" > "$t/tap/README.md"; git -C "$t/tap" add README.md; git -C "$t/tap" commit -qm init
git -C "$t/tap" push -q origin HEAD:refs/heads/main
sync() { "$root/scripts/release/tap-sync.sh" --tap "$t/tap" "$@" >/dev/null 2>&1; }
count() { git -C "$t/tap" rev-list --count HEAD; }
subjects() { git -C "$t/tap" log --format=%s -n "$1" | tr '\n' '|'; }
remote_head() { git -C "$t/remote.git" rev-parse refs/heads/main; }
remote0="$(remote_head)"

# 1) 최신 정식 태그(semver 최대, 접미 태그는 제외)의 formula를 CLI마다 커밋한다
release a a-cli 0.9.0; release a a-cli 0.10.0; release a a-cli 0.11.0-rc.1; release b b-cli 1.0.0
tags cli/a/v0.9.0 cli/a/v0.10.0 cli/a/v0.11.0-rc.1 cli/b/v1.0.0 cli/c/v0.1.0
sync a b; judge "정상 종료" "$?" 0
judge "a는 0.10.0(0.9.0·접미 태그 아님)" "$(grep -c 'version "0.10.0"' "$t/tap/Formula/a-cli.rb")" 1
judge "b도 들어간다" "$(grep -c 'version "1.0.0"' "$t/tap/Formula/b-cli.rb")" 1
judge "CLI마다 커밋 하나(메시지 <bin> <버전>)" "$(count)/$(subjects 2)" "3/b-cli 1.0.0|a-cli 0.10.0|"
judge "push는 하지 않는다" "$(remote_head)" "$remote0"

# 2) 다시 돌려도 새 커밋이 없다
sync a b; judge "다시 돌려도 정상 종료" "$?" 0
judge "내용이 같으면 커밋하지 않는다" "$(count)" 3

# 3) 새 Release가 나오면 그 formula만 새 커밋 — 탭에 스테이징해 둔 남의 파일은 섞이지 않는다
release a a-cli 0.10.1; tags cli/a/v0.9.0 cli/a/v0.10.0 cli/a/v0.10.1 cli/b/v1.0.0 cli/c/v0.1.0
echo x > "$t/tap/other.txt"; git -C "$t/tap" add other.txt
sync a; judge "새 버전 정상 종료" "$?" 0
judge "새 버전 커밋 하나" "$(count)/$(subjects 1)" "4/a-cli 0.10.1|"
judge "그 커밋에는 formula만 담긴다" "$(git -C "$t/tap" show --name-only --format= HEAD | tr '\n' ' ')" "Formula/a-cli.rb "
judge "남의 스테이징은 그대로 남는다" "$(git -C "$t/tap" diff --cached --name-only | tr '\n' ' ')" "other.txt "
git -C "$t/tap" reset -q other.txt; rm "$t/tap/other.txt"

# 4) 최신 Release에 formula가 없으면(옛 릴리스) 그 CLI만 실패하고 나머지는 계속한다
release a a-cli 0.10.2; tags cli/a/v0.10.2 cli/b/v1.0.0 cli/c/v0.1.0
sync c a; judge "formula 없는 CLI가 있으면 실패 코드" "$([ $? -ne 0 ] && echo fail)" fail
judge "나머지(a)는 계속 처리한다" "$(subjects 1)" "a-cli 0.10.2|"
judge "formula 없는 CLI(c)는 탭에 없다" "$([ -e "$t/tap/Formula/c-cli.rb" ] && echo 있다 || echo 없다)" 없다

# 5) 잘못된 입력
sync nope; judge "clis.tsv에 없는 CLI면 실패" "$([ $? -ne 0 ] && echo fail)" fail
"$root/scripts/release/tap-sync.sh" --tap "$t/없는곳" a >/dev/null 2>&1; judge "탭 클론이 아니면 실패" "$([ $? -ne 0 ] && echo fail)" fail
"$root/scripts/release/tap-sync.sh" --tap "$t/tap" >/dev/null 2>&1; judge "CLI 이름이 없으면 실패" "$([ $? -ne 0 ] && echo fail)" fail
# 받은 파일의 버전이 태그와 다르면 탭에 넣지 않는다
mkdir -p "$t/dl/cli/b/v1.0.1"; printf 'class X < Formula\n  version "9.9.9"\nend\n' > "$t/dl/cli/b/v1.0.1/b-cli.rb"
tags cli/b/v1.0.1; before="$(count)"
sync b; judge "버전이 어긋난 formula는 거절" "$([ $? -ne 0 ] && echo fail)/$(count)" "fail/$before"

echo "통과 $pass, 실패 $failn"
[ "$failn" -eq 0 ]
