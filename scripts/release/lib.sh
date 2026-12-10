#!/usr/bin/env bash
# 릴리스 스크립트가 같이 쓰는 함수 — source해서 쓴다(직접 실행하지 않는다).
# build.sh(빌드 대상)·package.sh(만드는 자산)·plan.sh(기대 자산)·tap-sync.sh가 같은 규칙을 봐야 하므로
# 대상 목록과 자산 이름은 여기 한 곳에 둔다.
#
# 환경변수: CLIS_TSV  clis.tsv 경로(기본 이 디렉터리의 clis.tsv — 시험이 다른 파일로 바꾼다)

RELEASE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIS_TSV="${CLIS_TSV:-$RELEASE_DIR/clis.tsv}"

# 빌드할 수 있는 대상 전부 — clis.tsv targets 열이 비면 이 전부를 만든다.
ALL_TARGETS="darwin/arm64 darwin/amd64 linux/arm64 linux/amd64"

# cli_row <name> — clis.tsv에서 그 CLI의 행(탭 그대로). 없으면 아무것도 내지 않는다.
cli_row() { awk -F'\t' -v n="$1" '!/^#/ && $1 == n' "$CLIS_TSV"; }

# cli_targets [<targets 열>] — 한 줄에 os/arch 하나. 열이 비면 ALL_TARGETS 전부.
# 열은 쉼표로 가른 os/arch(예: darwin/arm64,darwin/amd64). 지원하지 않는 값이면 1.
cli_targets() {
  local col="${1:-}" t
  if [ -z "$col" ]; then printf '%s\n' $ALL_TARGETS; return 0; fi
  local IFS=,
  for t in $col; do
    case " $ALL_TARGETS " in
      *" $t "*) echo "$t" ;;
      *) echo "::error::지원하지 않는 빌드 대상 '$t' — darwin·linux × arm64·amd64만(예: darwin/arm64,darwin/amd64)" >&2; return 1 ;;
    esac
  done | awk '!seen[$0]++'
  [ "${PIPESTATUS[0]}" -eq 0 ]
}

# rpm_arch <amd64|arm64> — rpm 파일 이름의 아키텍처
rpm_arch() { case "$1" in amd64) echo x86_64 ;; arm64) echo aarch64 ;; *) return 1 ;; esac; }

# 패키지 자산 이름 한 개 — package_assets와 package.sh가 같은 식을 쓴다. <ver>은 v를 뗀 버전.
tgz_name() { echo "$1-v$2-$3-$4.tar.gz"; }              # <bin> <ver> <os> <arch>
deb_name() { echo "$1_$2_$3.deb"; }                      # <bin> <ver> <amd64|arm64>
rpm_name() { echo "$1-$2-1.$(rpm_arch "$3").rpm"; }      # <bin> <ver> <amd64|arm64>

# exe_assets <바이너리> [<targets 열>] — 실행 파일 자산 이름(<바이너리>-<os>-<arch>)
exe_assets() {
  local bin="$1" targets t
  targets="$(cli_targets "${2:-}")" || return 1
  while read -r t; do echo "$bin-${t%/*}-${t#*/}"; done <<< "$targets"
}

# package_assets <바이너리> <버전(v 없이)> [<targets 열>] — 패키지 자산 이름.
# tar.gz는 대상마다, deb·rpm은 linux 대상만, formula와 SHA256SUMS는 하나씩.
package_assets() {
  local bin="$1" ver="$2" targets t os arch
  targets="$(cli_targets "${3:-}")" || return 1
  while read -r t; do
    os="${t%/*}"; arch="${t#*/}"
    tgz_name "$bin" "$ver" "$os" "$arch"
    if [ "$os" = linux ]; then
      deb_name "$bin" "$ver" "$arch"
      rpm_name "$bin" "$ver" "$arch"
    fi
  done <<< "$targets"
  echo "$bin.rb"
  echo SHA256SUMS
}

# release_repo — 이 저장소 owner/name. Actions는 GITHUB_REPOSITORY, 로컬은 origin URL에서.
release_repo() {
  printf '%s' "${GITHUB_REPOSITORY:-$(git remote get-url origin 2>/dev/null | sed -E 's#^.*github\.com[:/]##; s#\.git$##')}"
}

# cli_desc <name> <bin> — 패키지 설명 한 줄. 루트 README.md의 CLI 표 「하는 일」 첫 마디(" — " 앞)를 쓴다.
# 표에 행이 없으면(새 CLI) 바이너리 이름으로 대신한다. 따옴표·역따옴표·역슬래시는 뺀다(formula·yaml에 그대로 넣는다).
cli_desc() {
  local d
  d="$(awk -F'|' -v k="| [cli/$1](cli/$1) |" 'index($0, k) == 1 {print $4; exit}' "$RELEASE_DIR/../../README.md" 2>/dev/null \
    | sed -E 's/^ +//; s/ +$//; s/ — .*$//' | tr -d '`"\\')"
  if [ -n "$d" ]; then printf '%s' "$d"; else printf '%s — go-platform-cli의 %s CLI' "$2" "$1"; fi
}

# sha256_of <파일…> — "<해시>  <파일>" 줄(sha256sum이 없는 맥은 shasum)
sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$@"; else shasum -a 256 "$@"; fi
}
