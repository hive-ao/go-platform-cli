#!/usr/bin/env bash
# CLI 하나의 대상(기본 darwin·linux × arm64·amd64 4개)을 교차 빌드한다. publish-one.sh가 부른다.
# 대상은 clis.tsv의 선택 열 targets(쉼표로 가른 os/arch, 예: darwin/arm64,darwin/amd64)를 따른다 — 비면 4개 전부.
#
# 사용: scripts/release/build.sh <CLI 이름>
# 환경변수:
#   DIST       출력 디렉터리(기본 <저장소>/dist). DIST 아래 <바이너리>-<os>-<arch>
#   PARALLEL   동시에 빌드할 대상 수(기본 4, 메모리를 많이 쓰는 CLI는 아래 case가 정한 값). 메모리가 모자라면 줄인다
#   CLIS_TSV   clis.tsv 경로(시험용, 기본 이 디렉터리의 것)
#
# 모듈 하나만으로 빌드되는지(go.mod의 replace만으로) 보도록 GOWORK=off, CGO_ENABLED=0.
# 하나라도 실패하면 0이 아닌 코드로 끝난다.
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "사용: $0 <CLI 이름>" >&2
  exit 2
fi
name="$1"
root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"
# shellcheck source=lib.sh
. "$root/scripts/release/lib.sh"

row="$(cli_row "$name")"
[ -n "$row" ] || { echo "clis.tsv에 $name 없음" >&2; exit 2; }
IFS=$'\t' read -r _ bin _ _ targets_col <<< "$row"

dist="${DIST:-$root/dist}"
mkdir -p "$dist"
export CGO_ENABLED=0 GOWORK=off

# telegram은 gotd/td의 tg 패키지 컴파일이 대상 하나에 최대 5GB다(2026-12-11 실측 5.1GB·2분). 4개를 동시에
# 빌드하면 16GB 러너가 종료 신호를 받고 잡이 죽는다(release run 48677589967) — 이런 CLI는 하나씩 빌드한다.
case "$name" in
  telegram) default_parallel=1 ;;
  *) default_parallel=4 ;;
esac
parallel="${PARALLEL:-$default_parallel}"
target_list="$(cli_targets "${targets_col:-}")" || exit 2
targets=()
while read -r t; do targets+=("$t"); done <<< "$target_list"

build_one() { # <os/arch>
  local os="${1%/*}" arch="${1#*/}"
  (cd "cli/$name" && GOOS=$os GOARCH=$arch go build -ldflags="-s -w" -o "$dist/$bin-$os-$arch" ./cmd/)
}

# 동시 실행 상한을 지키며 대상마다 빌드한다. 실패한 대상은 모아 둔다.
pids=(); labels=(); failed=0
reap() { # 가장 오래된 빌드 하나를 기다린다
  if wait "${pids[0]}"; then echo "빌드 ${labels[0]} 끝"; else echo "::error::$name ${labels[0]} 빌드 실패" >&2; failed=1; fi
  pids=("${pids[@]:1}"); labels=("${labels[@]:1}")
}
for t in "${targets[@]}"; do
  [ "${#pids[@]}" -lt "$parallel" ] || reap
  build_one "$t" & pids+=($!); labels+=("$t")
done
while [ "${#pids[@]}" -gt 0 ]; do reap; done
[ "$failed" -eq 0 ] || exit 1

chmod +x "$dist"/*
echo "$name: 빌드 통과 ($dist)"
