#!/usr/bin/env bash
# 이번에 릴리스할 CLI와 버전을 정한다. release.yml의 plan 잡이 부른다(로컬에서도 돈다).
#
# 사용: scripts/release/plan.sh [<CLI 이름>]
#   이름 없음  변경 검사 — 마지막 태그 cli/<x>/vX.Y.Z 이후 그 CLI 빌드 경로가 바뀐 CLI만
#   이름 있음  그 CLI만, 변경 검사 없이(workflow_dispatch 강제 실행)
# 환경변수: REPAIR_CHECK=1(release.yml) — 건너뛸 CLI라도 그 태그의 Release에 있어야 할 자산이
#           다 없으면 그 태그로 다시 빌드·업로드한다(덜 끝난 릴리스 마무리, gh·GH_TOKEN 필요).
#           태그 뒤 빌드 경로가 바뀌지 않았을 때만 오므로 같은 코드로 빌드된다.
#           있어야 할 자산은 그 Release가 만들어진 방식을 따른다 — complete() 참고.
#           CLIS_TSV  clis.tsv 경로(시험용, 기본 이 디렉터리의 것)
#
# 출력(stdout, JSON 한 줄): {"targets":[…],"builds":[…]}
#   targets: CLI마다 {cli,bin,version,tag,create_tag,last}
#   builds : CLI마다 clis.tsv targets 열의 대상(없으면 darwin·linux × arm64·amd64) — 빌드 매트릭스
# 진행 설명은 stderr.
#
# 버전: 마지막 태그(그 CLI의 모든 태그 중 semver 최대값)가 있으면 그 뒤 커밋 제목(빌드 경로를 건드린 것)에 feat(feat:·feat(…):·feat!:)가 있으면
# minor, 아니면 patch. 태그가 아직 없으면 clis.tsv의 first. HEAD에 이미 그 CLI 태그가 있으면 변경 검사에서는
# 건너뛰고, 강제 실행이면 그 태그로 다시 빌드·업로드한다(create_tag=false).
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
# shellcheck source=lib.sh
. "$here/lib.sh"
force="${1:-}"
log() { echo "$*" >&2; }

# 이 저장소 owner/name — Actions는 GITHUB_REPOSITORY, 로컬은 origin URL에서.
self_repo="$(release_repo)"

# complete <태그> <바이너리> <targets 열> — 그 Release에 있어야 할 자산이 다 있으면 0.
# REPAIR_CHECK가 없으면 늘 0(검사 안 함). REST(gh api)로 읽는다 — gh release view는 GraphQL을 쓴다.
# 있어야 할 자산은 Release가 만들어진 방식을 따른다:
#   - 실행 파일(<바이너리>-<os>-<arch>)이 아닌 자산이 하나라도 있으면 패키지까지 올리던 릴리스 —
#     실행 파일·tar.gz·deb·rpm·formula·SHA256SUMS를 그 CLI의 targets 열대로 모두 본다.
#   - 실행 파일뿐이면 패키징이 생기기 전의 옛 릴리스 — 실행 파일만 본다(다시 빌드하지 않는다).
# 패키지는 올리는 순서가 정해져 있다(publish-one.sh: 패키지 → 실행 파일 → SHA256SUMS). 그래서 올리다 멈춘
# 릴리스는 실행 파일만 있는 모양이 되지 않는다.
# 초안(draft) Release는 태그 이름으로 조회되지 않아(404) 덜 끝난 것으로 본다 — 릴리스 잡이 정식으로 바꾼다.
complete() {
  [ "${REPAIR_CHECK:-}" = 1 ] || return 0
  local tag="$1" bin="$2" col="$3" have want missing
  have="$(gh api "repos/$self_repo/releases/tags/$tag" --jq '.assets[].name' 2>/dev/null | LC_ALL=C sort)" || have=""
  [ -n "$have" ] || { log "  $tag: Release가 없거나 자산이 비었다"; return 1; }
  want="$(exe_assets "$bin" "$col")"
  # have 중 실행 파일 이름이 아닌 줄이 있으면 패키지 릴리스다(-v: 안 맞는 줄, -x: 줄 전체, -F: 글자 그대로).
  if grep -qvxF -f <(exe_assets "$bin") <<< "$have"; then
    want="$want"$'\n'"$(package_assets "$bin" "${tag##*/v}" "$col")"
  fi
  missing="$(LC_ALL=C comm -13 <(printf '%s\n' "$have") <(printf '%s\n' "$want" | LC_ALL=C sort))"
  [ -z "$missing" ] || { log "  $tag: Release에 없는 자산: $(echo $missing)"; return 1; }
  return 0
}

if [ -n "$force" ] && ! awk -F'\t' -v n="$force" '!/^#/ && $1 == n {f=1} END {exit !f}' "$CLIS_TSV"; then
  echo "::error::clis.tsv에 CLI '$force'가 없다" >&2
  exit 1
fi

targets="[]"
builds="[]"
while IFS=$'\t' read -r name bin first paths targets_col; do
  case "$name" in ''|'#'*) continue ;; esac
  [ -z "$force" ] || [ "$force" = "$name" ] || continue
  # 빌드 대상 — 잘못된 값이면 이 CLI를 고르기 전에 멈춘다(cli_targets가 오류를 낸다).
  target_list="$(cli_targets "${targets_col:-}")" || exit 1

  watch=("cli/$name/cmd" "cli/$name/internal" "cli/$name/go.mod" "cli/$name/go.sum")
  if [ "$paths" != "-" ]; then
    for p in $paths; do watch+=("$p"); done
  fi

  head_tag="$(git tag --points-at HEAD --list "cli/$name/v*" | sort -V | tail -1)"
  # 기준은 HEAD에서 닿는 태그가 아니라 그 CLI의 모든 태그 중 semver 최대값 — 옛 go-dooray-cli는 main 밖
  # 브랜치에만 있던 v0.4.0을 git describe가 못 보고 v0.3.1을 내 버전이 역행했다.
  last="$(git tag --list "cli/$name/v*" | sort -V | tail -1)"
  create=true
  if [ -n "$head_tag" ]; then
    version="${head_tag##*/v}"; create=false
    if [ -z "$force" ]; then
      if complete "$head_tag" "$bin" "${targets_col:-}"; then
        log "$name: HEAD에 이미 $head_tag — 건너뛴다"; continue
      fi
      log "$name: $head_tag 릴리스가 덜 끝났다 — 그 태그로 다시 빌드·업로드한다"
    else
      log "$name: HEAD의 $head_tag로 다시 빌드·업로드한다"
    fi
  elif [ -z "$last" ]; then
    version="$first"
    log "$name: 이 저장소 태그 없음 — 첫 버전 $version (clis.tsv)"
  elif [ -z "$force" ] && [ -z "$(git diff --name-only "$last" HEAD -- "${watch[@]}")" ]; then
    version="${last##*/v}"; create=false
    if complete "$last" "$bin" "${targets_col:-}"; then
      log "$name: $last 이후 빌드 경로 변경 없음 — 건너뛴다"; continue
    fi
    log "$name: $last 릴리스가 덜 끝났다 — 빌드 경로가 그대로라 그 태그로 다시 빌드·업로드한다"
  else
    base="${last##*/v}"; base="${base%%-*}"
    IFS=. read -r major minor patch <<< "$base"
    # git log 출력을 끝까지 받은 뒤 검사한다 — grep -q가 먼저 끝나 SIGPIPE(141)가 pipefail로 새지 않게.
    subjects="$(git log --format=%s "$last..HEAD" -- "${watch[@]}")"
    if grep -Eq '^feat(\([^)]*\))?!?:' <<< "$subjects"; then
      minor=$((minor + 1)); patch=0
    else
      patch=$((patch + 1))
    fi
    version="$major.$minor.$patch"
    log "$name: $last → v$version"
  fi

  tag="cli/$name/v$version"
  if [ "$create" = false ]; then
    last="$(git tag --list "cli/$name/v*" | sort -V | awk -v t="$tag" '$0 == t {print p; exit} {p = $0}')"
  fi
  if [ "$create" = true ]; then
    if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
      echo "::error::$name: 태그 $tag가 이미 있다(HEAD 밖)" >&2; exit 1
    fi
  fi

  targets="$(jq -c --arg cli "$name" --arg bin "$bin" \
    --arg version "$version" --arg tag "$tag" --argjson create "$create" --arg last "$last" \
    '. + [{cli:$cli, bin:$bin, version:$version, tag:$tag, create_tag:$create, last:$last}]' \
    <<< "$targets")"
  builds="$(jq -c --arg cli "$name" --arg bin "$bin" \
    --argjson ts "$(printf '%s\n' "$target_list" | jq -Rsc 'split("\n") | map(select(length > 0))')" \
    '. + [$ts[] | {cli: $cli, bin: $bin, os: (split("/")[0]), arch: (split("/")[1])}]' <<< "$builds")"
done < "$CLIS_TSV"

jq -nc --argjson targets "$targets" --argjson builds "$builds" '{targets: $targets, builds: $builds}'
