#!/usr/bin/env bash
# 옛 go-<이름>-cli 저장소에 옮긴 뒤 들어온 변경을 cli/<이름>에 더한다(이전 작업 전용 — 이전이 끝나면 지운다).
#
# 사용: scripts/migrate/sync-cli.sh <이름> <옮긴 옛 커밋>   (저장소 루트, 깨끗한 워킹트리에서)
#   <옮긴 옛 커밋>은 docs/design.md 「CLI 목록」의 출처 커밋(옛 저장소 main).
#
# 이 저장소 이력은 작성자 통일로 다시 썼기 때문에(2026-11-04) 옛 커밋과 공통 조상이 없어 git subtree pull이
# 통하지 않는다. 대신 옛 저장소에서 <옮긴 옛 커밋>..main diff를 만들어 cli/<이름>에 3-way로 적용한다
# (옮긴 시점 파일 내용은 같으므로 3-way 적용의 바탕 blob이 이 저장소에 있다). 커밋은 하지 않는다.
#
# - 저장소 단위 파일(.github·.gitlab-ci.yml·.gitmessage.txt·.gitignore·go.work*)은 빼고 적용한다.
# - 변경 로그는 merge-changelog.py --resync로 루트에 다시 합친다(이 CLI 항목을 걷어 내고 옛 최신판으로).
# - docs/design.md 「CLI 목록」 출처 칸에 `<head>`까지 동기화를 적는다.
# - scripts/release/·.github 변경은 적용하지 않고 목록만 보인다 — 루트 것에 반영할지 손으로 본다.
# - 모듈 경로는 옛 저장소 쪽 양 끝을 먼저 바꿔 놓고 diff한다(옮길 때와 같은 치환).
set -euo pipefail

name="$1"; base="$2"
repo="go-$name-cli"
url="https://github.com/hive-ao/$repo"
dir="cli/$name"
old_mod="github.com/hive-ao/$repo"
new_mod="github.com/hive-ao/go-platform-cli/cli/$name"

[ -z "$(git status --porcelain)" ] || { echo "워킹트리가 깨끗하지 않다" >&2; exit 1; }

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
git clone -q "$url" "$tmp/old"
head="$(git -C "$tmp/old" rev-parse HEAD)"
git -C "$tmp/old" cat-file -e "$base^{commit}" || { echo "옛 저장소에 $base 가 없다" >&2; exit 1; }
if [ "$(git -C "$tmp/old" rev-parse "$base")" = "$head" ]; then
  echo "$repo: $base 이후 변경 없음"; exit 0
fi

echo "== $repo ${base:0:7}..${head:0:7} 커밋"
git -C "$tmp/old" log --oneline "$base..$head"

# 옮길 때처럼 모듈 경로를 바꾼 판을 양 끝에 만들어 diff한다 — 그래야 diff의 바탕이 이 저장소 파일과 같다.
translate() { # <옛 커밋> → 경로를 바꾼 임시 커밋 해시를 출력
  git -C "$tmp/old" checkout -q --detach "$1"
  grep -rlF --include='*.go' "\"$old_mod" "$tmp/old" | xargs -r sed -i "s#\"$old_mod\\([/\"]\\)#\"$new_mod\\1#g"
  sed -i "s#^module $old_mod\$#module $new_mod#" "$tmp/old/go.mod"
  git -C "$tmp/old" add -A
  git -C "$tmp/old" -c user.name=sync -c user.email=sync@invalid commit -q --allow-empty -m "translate $1"
  git -C "$tmp/old" rev-parse HEAD
}
tb="$(translate "$base")"
th="$(translate "$head")"

excl=(':!.github' ':!.gitlab-ci.yml' ':!.gitmessage.txt' ':!.gitignore' ':!go.work' ':!go.work.sum'
      ':!CHANGELOG.md' ':!changelog.md' ':!changelog' ':!scripts/release')
git -C "$tmp/old" diff --binary "$tb" "$th" -- . "${excl[@]}" > "$tmp/code.patch"
if [ -s "$tmp/code.patch" ]; then
  git apply --index --directory="$dir" "$tmp/code.patch" || {
    echo "깨끗이 적용되지 않는다 — 3-way로 다시(충돌은 손으로)" >&2
    git apply -3 --directory="$dir" "$tmp/code.patch"
  }
fi
if grep -rnF --include='*.go' "$old_mod" "$dir" | grep -vE '^\S+:[0-9]+:\s*//'; then
  echo "옛 모듈 경로가 코드에 남았다" >&2; exit 1
fi

# 변경 로그 — 루트에서 이 CLI 항목을 걷어 내고 옛 최신판으로 다시 합친다
git -C "$tmp/old" checkout -q --detach "$head"
python3 scripts/migrate/merge-changelog.py "$name" --resync "$tmp/old"
git add -A CHANGELOG.md changelog

# docs/design.md 「CLI 목록」 출처 커밋
python3 - "$name" "${base:0:7}" "${head:0:7}" <<'PY'
import re, sys
name, base, head = sys.argv[1:]
p = 'docs/design.md'; s = open(p).read()
lines = s.split('\n')
for i, l in enumerate(lines):
    if l.startswith(f'| `cli/{name}` |'):
        cells = l.split('|')
        src = cells[4]
        src = re.sub(r', `[0-9a-f]{7}`까지 동기화', '', src).rstrip()
        cells[4] = f'{src}, `{head}`까지 동기화 '
        lines[i] = '|'.join(cells)
open(p, 'w').write('\n'.join(lines))
PY
git add docs/design.md

echo "== 손으로 볼 것(적용하지 않음) — 릴리스 스크립트·워크플로"
git -C "$tmp/old" diff --stat "$base" "$head" -- scripts/release .github || true
echo "== 적용 끝: $repo ${head:0:7} — make build vet test, 옛/새 바이너리 비교 뒤 커밋(출처 커밋 ${head:0:7} 기록)"
