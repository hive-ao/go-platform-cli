#!/usr/bin/env bash
# Actions를 못 쓸 때(분 소진 등) 사람 PC에서 공개 Release만 올린다. release.yml의 garble 빌드·문자열 점검·
# 출력 대조(linux/amd64 기계일 때)·공개 Release 단계와 같다. 비공개 태그·Release는 이미 있어야 한다.
#
# 사용: scripts/release/local-public.sh <name>...   (clis.tsv의 name, 예: aws github)
# 필요: go 1.26, garble v0.16.0, gh(hive-ao/hive-releases에 쓰기 권한으로 로그인), GOPRIVATE=github.com/hive-ao/*
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"
REPO="${PUBLIC_RELEASE_REPO:-hive-ao/hive-releases}"
export CGO_ENABLED=0 GOWORK=off GOPRIVATE="${GOPRIVATE:-github.com/hive-ao/*}"
host="$(go env GOOS)/$(go env GOARCH)"

for name in "$@"; do
  row="$(awk -F'\t' -v n="$name" '$1 == n' scripts/release/clis.tsv)"
  [ -n "$row" ] || { echo "clis.tsv에 $name 없음" >&2; exit 2; }
  IFS=$'\t' read -r _ bin prefix _ _ gogarble _ _ <<< "$row"
  tag="$(git tag --points-at HEAD --list "cli/$name/v*" | sort -V | tail -1)"
  [ -n "$tag" ] || { echo "$name: HEAD에 cli/$name/v* 태그가 없다 — 태그 커밋을 체크아웃하라" >&2; exit 2; }
  version="${tag##*/}"; pub="$prefix/$version"
  dist="$root/dist/local/$name"; mkdir -p "$dist/plain" "$dist/garble"

  for os in darwin linux; do
    for arch in arm64 amd64; do
      out="$bin-$os-$arch"
      (cd "cli/$name" && GOOS=$os GOARCH=$arch go build -ldflags="-s -w" -o "$dist/plain/$out" ./cmd/)
      (cd "cli/$name" && GOOS=$os GOARCH=$arch GOGARBLE="${gogarble/#-/}" \
        garble -literals build -trimpath -ldflags "-s -w" -o "$dist/garble/$out" ./cmd/)
      scripts/release/check-strings.sh --cli "$name" "$dist/plain/$out" "$dist/garble/$out"
      if [ "$os/$arch" = "$host" ] && [ "$host" = linux/amd64 ]; then
        "scripts/release/output-diff/$name.sh" "$dist/plain/$out" "$dist/garble/$out"
      fi
    done
  done
  chmod +x "$dist"/garble/*

  gh release view "$pub" --repo "$REPO" >/dev/null 2>&1 \
    || gh release create "$pub" --repo "$REPO" --target main --title "$pub" --notes "$bin $version" --latest=false
  gh release upload "$pub" "$dist"/garble/* --repo "$REPO" --clobber
  if [ "$(gh release view "$pub" --repo "$REPO" --json isDraft --jq .isDraft)" = true ]; then
    gh release edit "$pub" --repo "$REPO" --draft=false --latest=false
  fi
  echo "$pub: 자산 $(gh release view "$pub" --repo "$REPO" --json assets --jq '.assets | length')개"
done
