#!/usr/bin/env bash
# 각 CLI의 최신 Release에 올라간 Homebrew formula(<bin>.rb)를 탭 저장소 클론에 넣고 CLI마다 커밋한다.
# push는 하지 않는다 — 부른 쪽이 정한다(탭 push는 Actions가 아니라 사람·배포 할일이 한다).
#
# 사용: scripts/release/tap-sync.sh [--tap <탭 클론 경로>] <CLI 이름…>
# 환경변수:
#   TAP_DIR                탭 클론 경로(기본 <이 저장소>/../homebrew-tap). --tap이 앞선다
#   RELEASE_DOWNLOAD_BASE  formula를 내려받는 주소 바탕(기본 https://github.com/<저장소>/releases/download).
#                          <바탕>/<태그>/<bin>.rb를 받는다. 로컬 시험은 file://를 준다
#   CLIS_TSV               clis.tsv 경로(시험용)
#
# 최신 Release = 그 CLI의 정식(접미 없는) 태그 cli/<이름>/vX.Y.Z 중 semver 최대. 목록은 gh api(GH_TOKEN)로 읽는다.
# 탭에는 Formula/<bin>.rb로 쓰고 커밋 메시지는 "<bin> <버전>"이다. 내용이 같으면 커밋하지 않는다.
# 최신 Release에 formula가 없으면(패키징이 생기기 전의 옛 릴리스) 그 CLI는 건너뛰고 끝에 실패로 알린다.
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib.sh
. "$root/scripts/release/lib.sh"

tap="${TAP_DIR:-$root/../homebrew-tap}"
clis=()
while [ "$#" -gt 0 ]; do
  case "$1" in
    --tap) [ "$#" -ge 2 ] || { echo "--tap에 경로가 필요하다" >&2; exit 2; }; tap="$2"; shift 2 ;;
    -h|--help) sed -n '2,/^set -/p' "$0" | sed '$d; s/^# \{0,1\}//'; exit 0 ;;
    -*) echo "알 수 없는 옵션: $1" >&2; exit 2 ;;
    *) clis+=("$1"); shift ;;
  esac
done
[ "${#clis[@]}" -gt 0 ] || { echo "사용: $0 [--tap <탭 클론>] <CLI 이름…>" >&2; exit 2; }

[ -d "$tap/.git" ] || { echo "::error::탭 클론이 아니다: $tap (git clone <탭 저장소> 한 곳을 --tap이나 TAP_DIR로 준다)" >&2; exit 1; }
tap="$(cd "$tap" && pwd)"
repo="$(release_repo)"
base="${RELEASE_DOWNLOAD_BASE:-https://github.com/$repo/releases/download}"
base="${base%/}"

# 정식 Release 태그 전체 — 한 번만 읽는다(초안은 뺀다).
tags="$(gh api "repos/$repo/releases" --paginate --jq '.[] | select(.draft | not) | .tag_name')"

failed=()
for name in "${clis[@]}"; do
  row="$(cli_row "$name")"
  if [ -z "$row" ]; then echo "::error::clis.tsv에 $name 없음" >&2; failed+=("$name"); continue; fi
  IFS=$'\t' read -r _ bin _ <<< "$row"

  tag="$(grep -E "^cli/$name/v[0-9]+\.[0-9]+\.[0-9]+$" <<< "$tags" | sort -V | tail -1 || true)"
  if [ -z "$tag" ]; then echo "::error::$name: 정식 Release 태그가 없다" >&2; failed+=("$name"); continue; fi
  ver="${tag##*/v}"

  tmp="$(mktemp)"
  if ! curl -fsSL "$base/$tag/$bin.rb" -o "$tmp" 2>/dev/null; then
    rm -f "$tmp"
    echo "::error::$name: $tag Release에 $bin.rb가 없다(패키징 이전 릴리스 — 다음 릴리스를 기다린다)" >&2
    failed+=("$name"); continue
  fi
  # 받은 파일이 그 버전의 formula인지 — 엉뚱한 파일을 탭에 넣지 않는다.
  if ! grep -q "^  version \"$ver\"$" "$tmp" || ! grep -q '^class .* < Formula$' "$tmp"; then
    rm -f "$tmp"
    echo "::error::$name: 받은 $bin.rb가 $ver의 formula가 아니다" >&2
    failed+=("$name"); continue
  fi

  mkdir -p "$tap/Formula"
  dest="$tap/Formula/$bin.rb"
  if [ -f "$dest" ] && cmp -s "$tmp" "$dest"; then
    echo "$name: $bin $ver — 탭에 이미 있다"; rm -f "$tmp"; continue
  fi
  mv "$tmp" "$dest"; chmod 0644 "$dest"
  git -C "$tap" add "Formula/$bin.rb"
  git -C "$tap" commit -q -m "$bin $ver" -- "Formula/$bin.rb"
  echo "$name: $bin $ver — 탭에 커밋했다(push는 하지 않았다)"
done

[ "${#failed[@]}" -eq 0 ] || { echo "::error::탭에 넣지 못한 CLI: ${failed[*]}" >&2; exit 1; }
