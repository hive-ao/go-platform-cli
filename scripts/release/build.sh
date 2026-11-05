#!/usr/bin/env bash
# CLI 하나의 4개 대상(darwin·linux × arm64·amd64)을 일반·garble로 교차 빌드하고 점검한다.
# release.yml(publish-one.sh)과 local-public.sh가 같이 부른다 — 빌드·점검 루프는 여기 한 벌뿐이다.
#
# 사용: scripts/release/build.sh <CLI 이름>
# 환경변수:
#   DIST       출력 디렉터리(기본 <저장소>/dist). DIST/plain·DIST/garble 아래 <바이너리>-<os>-<arch>
#   PARALLEL   동시에 빌드할 대상 수(기본 4, heavy 열이 yes면 1). 메모리가 모자라면 줄인다
#
# 하는 일: 일반 빌드(-s -w) + garble 빌드(-literals -trimpath, GOGARBLE는 clis.tsv gogarble) →
#   check-strings.sh(일반·garble 모두) → 이 기계가 linux/amd64이면 그 바이너리로 output-diff.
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

row="$(awk -F'\t' -v n="$name" '!/^#/ && $1 == n' scripts/release/clis.tsv)"
[ -n "$row" ] || { echo "clis.tsv에 $name 없음" >&2; exit 2; }
IFS=$'\t' read -r _ bin _ _ _ gogarble heavy _ <<< "$row"

dist="${DIST:-$root/dist}"
mkdir -p "$dist/plain" "$dist/garble"
export CGO_ENABLED=0 GOWORK=off GOPRIVATE="${GOPRIVATE:-github.com/hive-ao/*}"
if [ "$gogarble" != "-" ]; then export GOGARBLE="$gogarble"; fi

parallel="${PARALLEL:-4}"
if [ "$heavy" = yes ]; then
  # 의존성까지 전부 난독화할 때의 메모리 완화(지금은 쓰는 CLI 없음).
  export GOFLAGS=-p=1 GOGC=50 GOMAXPROCS=2
  parallel=1
fi

targets=()
for os in darwin linux; do
  for arch in arm64 amd64; do targets+=("$os/$arch"); done
done

build_one() { # <os/arch>
  local os="${1%/*}" arch="${1#*/}" out="$bin-${1%/*}-${1#*/}"
  (cd "cli/$name" && GOOS=$os GOARCH=$arch go build -ldflags="-s -w" -o "$dist/plain/$out" ./cmd/)
  (cd "cli/$name" && GOOS=$os GOARCH=$arch garble -literals build -trimpath -ldflags "-s -w" -o "$dist/garble/$out" ./cmd/)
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

for t in "${targets[@]}"; do
  out="$bin-${t%/*}-${t#*/}"
  scripts/release/check-strings.sh --cli "$name" "$dist/plain/$out" "$dist/garble/$out"
done
if [ "$(go env GOOS)/$(go env GOARCH)" = linux/amd64 ]; then
  out="$bin-linux-amd64"
  "scripts/release/output-diff/$name.sh" "$dist/plain/$out" "$dist/garble/$out"
else
  echo "::notice::$(go env GOOS)/$(go env GOARCH)라 출력 대조(linux/amd64)는 건너뛴다" >&2
fi
chmod +x "$dist"/plain/* "$dist"/garble/*
echo "$name: 빌드·점검 통과 ($dist)"
