#!/usr/bin/env bash
# CLI 하나를 릴리스한다: vet·test → 4개 대상 빌드 → 태그 → Release.
# publish.sh가 CLI마다 따로 프로세스로 부른다(`set -e`가 `if` 안에서 꺼지지 않게).
#
# 사용: scripts/release/publish-one.sh '<plan.sh targets 항목 JSON>'
#   {cli,bin,version,tag,create_tag,last,…}
# 환경변수:
#   GH_TOKEN             이 저장소 contents:write(Actions는 github.token) — 태그·Release
#   SKIP_TEST=1          vet·test를 건너뛴다
# GitHub API 5xx(2026-11-04 첫 실행)에 대비해 만들기·올리기는 다시 시도하고, 자산은 늘 --clobber로 올린다.
set -euo pipefail

[ "$#" -eq 1 ] || { echo "사용: $0 '<대상 JSON>'" >&2; exit 2; }
root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"
t="$1"
f() { jq -r ".$1" <<< "$t"; }
cli="$(f cli)"; tag="$(f tag)"
create_tag="$(f create_tag)"; last="$(f last)"

retry() { # <시도 수> <명령…> — 실패하면 10·20·…초 쉬고 다시
  local n="$1" i; shift
  for i in $(seq 1 "$n"); do
    "$@" && return 0
    echo "::warning::실패($i/$n): $*" >&2; sleep $((i * 10))
  done
  return 1
}

echo "::group::$cli $tag"
if [ "${SKIP_TEST:-}" != 1 ]; then
  (cd "cli/$cli" && GOWORK=off go vet ./... && GOWORK=off go test ./...)
fi

dist="$root/dist/$cli"
rm -rf "$dist"
DIST="$dist" scripts/release/build.sh "$cli"

if [ "$create_tag" = true ]; then
  if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
    [ "$(git rev-parse "$tag^{commit}")" = "$(git rev-parse HEAD)" ] || { echo "::error::$tag가 다른 커밋에 있다" >&2; exit 1; }
  else
    git tag "$tag"
  fi
  retry 5 git push origin "refs/tags/$tag"
fi

# Release — 만들기 뒤 서버 오류로 초안(draft)이 남을 수 있어 정식으로 바꾼다.
if [ -n "$last" ]; then
  notes="$(git log --format='- %s (%h)' "$last..$tag" -- "cli/$cli")"
else
  notes="go-platform-cli의 첫 $cli 릴리스(옛 go-$cli-cli에서 옮김)."
fi
flags=(); case "$tag" in *-*) flags+=(--prerelease) ;; esac
for i in 1 2 3 4 5; do
  gh release view "$tag" >/dev/null 2>&1 && break
  gh release create "$tag" --verify-tag --title "$tag" --notes "${notes:-변경 없음(강제 실행)}" --latest=false ${flags[@]+"${flags[@]}"} && break
  echo "::warning::Release 만들기 실패($i) — 다시 확인" >&2; sleep $((i * 10))
done
gh release view "$tag" >/dev/null
retry 5 gh release upload "$tag" "$dist"/* --clobber
if [ "$(gh release view "$tag" --json isDraft --jq .isDraft)" = true ]; then
  gh release edit "$tag" --draft=false --latest=false
fi

echo "::endgroup::"
rm -rf "$dist"
echo "$cli: $tag 릴리스 끝"
