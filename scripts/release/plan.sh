#!/usr/bin/env bash
# 이번에 릴리스할 CLI와 버전을 정한다. release.yml의 plan 잡이 부른다(로컬에서도 돈다).
#
# 사용: scripts/release/plan.sh [<CLI 이름>]
#   이름 없음  변경 검사 — 마지막 태그 cli/<x>/vX.Y.Z 이후 그 CLI 빌드 경로가 바뀐 CLI만
#   이름 있음  그 CLI만, 변경 검사 없이(workflow_dispatch 강제 실행)
# 환경변수: PUBLIC_RELEASE_REPO(있으면 같은 공개 태그가 이미 있는지 본다)
#           REPAIR_CHECK=1(release.yml) — 건너뛸 CLI라도 그 태그의 비공개 Release나 공개 Release에 자산
#           4개가 다 없으면 그 태그로 다시 빌드·업로드한다(덜 끝난 릴리스 마무리, gh·GH_TOKEN 필요).
#           태그 뒤 빌드 경로가 바뀌지 않았을 때만 오므로 같은 코드로 빌드된다.
#
# 출력(stdout, JSON 한 줄): {"targets":[…],"builds":[…]}
#   targets: CLI마다 {cli,bin,prefix,gogarble,heavy,version,tag,pub,create_tag,last}
#   builds : targets × darwin·linux × arm64·amd64 — 빌드 매트릭스
# 진행 설명은 stderr.
#
# 버전: 마지막 태그(그 CLI의 모든 태그 중 semver 최대값)가 있으면 그 뒤 커밋 제목(빌드 경로를 건드린 것)에 feat(feat:·feat(…):·feat!:)가 있으면
# minor, 아니면 patch. 태그가 아직 없으면 clis.tsv의 first. HEAD에 이미 그 CLI 태그가 있으면 변경 검사에서는
# 건너뛰고, 강제 실행이면 그 태그로 다시 빌드·업로드한다(create_tag=false).
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
force="${1:-}"
log() { echo "$*" >&2; }

# 이 저장소 owner/name — Actions는 GITHUB_REPOSITORY, 로컬은 origin URL에서.
self_repo="${GITHUB_REPOSITORY:-$(git remote get-url origin 2>/dev/null | sed -E 's#^.*github\.com[:/]##; s#\.git$##')}"

# complete <태그> <공개 태그> <바이너리> — 비공개·공개 Release에 <바이너리>-{darwin,linux}-{arm64,amd64}가
# 다 있으면 0. REPAIR_CHECK가 없으면 늘 0(검사 안 함). REST(gh api)로 읽는다 — gh release view는 GraphQL을 쓴다.
# 초안(draft) Release는 태그 이름으로 조회되지 않아(404) 덜 끝난 것으로 본다 — 릴리스 잡이 정식으로 바꾼다.
complete() {
  [ "${REPAIR_CHECK:-}" = 1 ] || return 0
  local tag="$1" pub="$2" bin="$3" want n
  want="$(printf '%s\n' "$bin-darwin-amd64" "$bin-darwin-arm64" "$bin-linux-amd64" "$bin-linux-arm64")"
  n="$(gh api "repos/$self_repo/releases/tags/$tag" --jq '.assets[].name' 2>/dev/null | sort | comm -12 - <(echo "$want"))"
  [ "$(printf '%s' "$n" | grep -c .)" -eq 4 ] || { log "  $tag: 비공개 Release 자산이 4개가 아니다"; return 1; }
  if [ -n "${PUBLIC_RELEASE_REPO:-}" ]; then
    n="$(gh api "repos/$PUBLIC_RELEASE_REPO/releases/tags/$pub" --jq '.assets[].name' 2>/dev/null | sort | comm -12 - <(echo "$want"))"
    [ "$(printf '%s' "$n" | grep -c .)" -eq 4 ] || { log "  $pub: 공개 Release 자산이 4개가 아니다"; return 1; }
  fi
  return 0
}

if [ -n "$force" ] && ! awk -F'\t' -v n="$force" '!/^#/ && $1 == n {f=1} END {exit !f}' "$here/clis.tsv"; then
  echo "::error::clis.tsv에 CLI '$force'가 없다" >&2
  exit 1
fi

targets="[]"
while IFS=$'\t' read -r name bin prefix first paths gogarble heavy _deny; do
  case "$name" in ''|'#'*) continue ;; esac
  [ -z "$force" ] || [ "$force" = "$name" ] || continue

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
      if complete "$head_tag" "$prefix/v$version" "$bin"; then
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
    if complete "$last" "$prefix/v$version" "$bin"; then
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
  pub="$prefix/v$version"
  if [ "$create" = false ]; then
    last="$(git tag --list "cli/$name/v*" | sort -V | awk -v t="$tag" '$0 == t {print p; exit} {p = $0}')"
  fi
  if [ "$create" = true ]; then
    if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
      echo "::error::$name: 태그 $tag가 이미 있다(HEAD 밖)" >&2; exit 1
    fi
    if [ -n "${PUBLIC_RELEASE_REPO:-}" ] && \
       [ -n "$(git ls-remote --tags "https://github.com/$PUBLIC_RELEASE_REPO" "refs/tags/$pub")" ]; then
      echo "::error::$name: 공개 저장소 $PUBLIC_RELEASE_REPO에 $pub가 이미 있다 — 같은 공개 태그를 두 번 올리지 않는다" >&2
      exit 1
    fi
  fi

  targets="$(jq -c --arg cli "$name" --arg bin "$bin" --arg prefix "$prefix" --arg gogarble "$gogarble" --arg heavy "$heavy" \
    --arg version "$version" --arg tag "$tag" --arg pub "$pub" --argjson create "$create" --arg last "$last" \
    '. + [{cli:$cli, bin:$bin, prefix:$prefix, gogarble:$gogarble, heavy:$heavy, version:$version, tag:$tag, pub:$pub, create_tag:$create, last:$last}]' \
    <<< "$targets")"
done < "$here/clis.tsv"

jq -c '{targets: ., builds: [.[] as $t | ("darwin", "linux") as $os | ("arm64", "amd64") as $arch
  | {cli: $t.cli, bin: $t.bin, gogarble: $t.gogarble, heavy: $t.heavy, os: $os, arch: $arch}]}' <<< "$targets"
