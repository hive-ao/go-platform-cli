#!/usr/bin/env bash
# 옛 go-<이름>-cli 저장소를 cli/<이름>으로 옮긴다(이전 작업 전용 — 이전이 끝나면 지운다).
#
# 사용: scripts/migrate/import-cli.sh <이름> <바이너리>   (저장소 루트, 깨끗한 워킹트리에서)
#
# 1) git subtree add --prefix=cli/<이름> <옛 저장소> main  — 이력 보존 병합 커밋
# 2) 정리(커밋은 하지 않는다): 모듈 경로·import 치환, 변경 로그 합치기, .github·.gitlab-ci.yml·
#    .gitmessage.txt·.gitignore 삭제, scripts/release 정리(출력 대조 스크립트만 루트로), go.work·Makefile 등록.
set -euo pipefail

name="$1"; bin="$2"
repo="go-$name-cli"
url="https://github.com/hive-ao/$repo"
dir="cli/$name"
old_mod="github.com/hive-ao/$repo"
new_mod="github.com/hive-ao/go-platform-cli/cli/$name"

[ -z "$(git status --porcelain)" ] || { echo "워킹트리가 깨끗하지 않다" >&2; exit 1; }
[ ! -e "$dir" ] || { echo "$dir 이 이미 있다" >&2; exit 1; }

git fetch -q "$url" main
sha="$(git rev-parse FETCH_HEAD)"
git subtree add --prefix="$dir" FETCH_HEAD -m "chore: $repo main ${sha:0:7}을 $dir로 subtree 병합

git subtree add --prefix=$dir $url main

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01YKkXvWFnGBxy8JCMKwCJ2k" >/dev/null

# 모듈 경로·import
sed -i "s#^module $old_mod\$#module $new_mod#" "$dir/go.mod"
grep -rlF --include='*.go' "\"$old_mod" "$dir" | xargs -r sed -i "s#\"$old_mod\\([/\"]\\)#\"$new_mod\\1#g"
if grep -rnF --include='*.go' --include=go.mod "$old_mod" "$dir" | grep -vE '^\S+:[0-9]+:\s*//'; then
  echo "옛 모듈 경로가 코드에 남았다" >&2; exit 1
fi

# 변경 로그
python3 scripts/migrate/merge-changelog.py "$name"
for f in CHANGELOG.md changelog.md changelog; do
  [ -e "$dir/$f" ] && git rm -rq "$dir/$f"
done

# 저장소 단위 파일 — 루트·통합 워크플로가 대신한다
for f in .github .gitlab-ci.yml .gitmessage.txt .gitignore go.work go.work.sum; do
  if git ls-files --error-unmatch "$dir/$f" >/dev/null 2>&1; then git rm -rq "$dir/$f"; fi
done

# scripts/release — 문자열 점검은 루트 한 벌, 출력 대조는 루트 scripts/release/output-diff/<이름>.sh
if [ -d "$dir/scripts/release" ]; then
  mkdir -p scripts/release/output-diff
  for f in "$dir"/scripts/release/*; do
    b="$(basename "$f")"
    case "$b" in
      check-strings.sh) git rm -q "$f" ;;
      *diff*.sh) git mv "$f" "scripts/release/output-diff/$name.sh" ;;
      testdata)
        mkdir -p scripts/release/output-diff/testdata
        for t in "$f"/*; do git mv "$t" "scripts/release/output-diff/testdata/$name-$(basename "$t")"; done ;;
      *) echo "모르는 릴리스 파일: $f" >&2; exit 1 ;;
    esac
  done
fi
if [ -d "$dir/scripts" ] && [ -z "$(git ls-files "$dir/scripts")" ]; then rm -rf "$dir/scripts"; fi

# go.work · Makefile
python3 - "$name" <<'PY'
import re, sys
name = sys.argv[1]
w = open('go.work').read()
m = re.search(r'use \((.*?)\)', w, re.S)
uses = set(x.strip() for x in m.group(1).split() if x.strip())
uses.add(f'./cli/{name}')
w = w[:m.start()] + 'use (\n' + ''.join(f'\t{u}\n' for u in sorted(uses)) + ')' + w[m.end():]
open('go.work', 'w').write(w)
mk = open('Makefile').read()
m = re.search(r'^CLIS\s*:=\s*(.*)$', mk, re.M)
clis = set(m.group(1).split()); clis.add(f'cli/{name}')
mk = mk[:m.start()] + 'CLIS    := ' + ' '.join(sorted(clis)) + mk[m.end():]
open('Makefile', 'w').write(mk)
PY
echo "가져옴: $repo ${sha:0:7} → $dir (바이너리 $bin)"
