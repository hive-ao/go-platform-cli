#!/usr/bin/env bash
# CLI 하나의 릴리스 패키지를 만든다 — tar.gz(대상마다)·deb·rpm(linux 대상만)·Homebrew formula·SHA256SUMS.
# publish-one.sh가 build.sh 다음에 부른다. dist에 이미 있는 실행 파일(<바이너리>-<os>-<arch>)에 패키지를 더한다.
#
# 사용: scripts/release/package.sh <CLI 이름> <버전> <dist>
#   버전은 v를 떼도 붙여도 된다(0.5.2·v0.5.2·0.0.0-test). 대상은 clis.tsv의 targets 열을 따른다(build.sh와 같다).
# 환경변수:
#   RELEASE_BASE_URL  formula에 넣는 내려받기 주소 바탕(기본 https://github.com/<저장소>/releases/download/<태그>).
#                     로컬 시험은 file://<dist 절대 경로>를 준다
#   CLIS_TSV          clis.tsv 경로(시험용, 기본 이 디렉터리의 것)
#   SOURCE_DATE_EPOCH 패키지에 박는 시각(초). 없으면 HEAD 커밋 시각 — 같은 실행 파일이면 같은 바이트가 나온다
#
# 만드는 것(<ver>은 v를 뗀 버전, 이름 규칙은 lib.sh):
#   <bin>-v<ver>-<os>-<arch>.tar.gz       <bin>과 LICENSE 두 파일
#   <bin>_<ver>_<amd64|arm64>.deb         linux 대상만(nfpm). /usr/bin/<bin>, 의존성 없음
#   <bin>-<ver>-1.<x86_64|aarch64>.rpm    같음
#   <bin>.rb                              Homebrew formula(packaging/homebrew/formula.rb.tmpl). linux 대상이
#                                         없으면 on_linux 대신 depends_on :macos
#   SHA256SUMS                            tar.gz·deb·rpm·실행 파일 줄
# 끝에 dist에 lib.sh가 말하는 자산(plan.sh가 기대하는 것과 같다)이 다 있는지 본다 — 하나라도 없으면 실패한다.
set -euo pipefail

# nfpm 버전 — Makefile의 nfpm-install이 이 줄을 읽어 설치한다(release.yml도 그 대상을 쓴다). 올리면 이 줄만 고친다.
# v2.46.3은 go.mod가 Go 1.25면 되어 Actions의 1.26.x로 그대로 빌드된다. v2.47 이후는 더 높은 Go를 요구해
# go install이 toolchain을 따로 내려받는다(2026-12-10 확인: v2.47·v2.48 → 1.26.4, v2.49 → 1.27.4).
NFPM_VERSION="v2.46.3"

if [ "$#" -ne 3 ]; then
  echo "사용: $0 <CLI 이름> <버전> <dist>" >&2
  exit 2
fi
name="$1"; ver="${2#v}"; dist="$3"
root="$(cd "$(dirname "$0")/../.." && pwd)"
# shellcheck source=lib.sh
. "$root/scripts/release/lib.sh"

[[ "$ver" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || { echo "버전은 X.Y.Z(-접미) 모양이어야 한다: $2" >&2; exit 2; }
[ -d "$dist" ] || { echo "dist가 없다: $dist" >&2; exit 2; }
dist="$(cd "$dist" && pwd)"

row="$(cli_row "$name")"
[ -n "$row" ] || { echo "clis.tsv에 $name 없음" >&2; exit 2; }
IFS=$'\t' read -r _ bin _ _ targets_col <<< "$row"
targets_col="${targets_col:-}"
target_list="$(cli_targets "$targets_col")" || exit 2

# 일을 시작하기 전에 빠진 것부터 본다 — 실행 파일·nfpm·LICENSE.
for a in $(exe_assets "$bin" "$targets_col"); do
  [ -f "$dist/$a" ] || { echo "::error::$dist에 $a가 없다 — build.sh를 먼저 돌린다" >&2; exit 1; }
done
if command -v go >/dev/null 2>&1; then PATH="$(go env GOPATH)/bin:$PATH"; fi
if grep -q '^linux/' <<< "$target_list" && ! command -v nfpm >/dev/null 2>&1; then
  echo "::error::nfpm이 없다 — make nfpm-install ($NFPM_VERSION)" >&2
  exit 1
fi
[ -f "$root/LICENSE" ] || { echo "::error::$root/LICENSE가 없다" >&2; exit 1; }

tag="cli/$name/v$ver"
repo="$(release_repo)"
base="${RELEASE_BASE_URL:-https://github.com/$repo/releases/download/$tag}"
base="${base%/}"
desc="$(cli_desc "$name" "$bin")"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# fill <템플릿> — 템플릿의 @키@를 T_<키> 환경 변수로 바꿔 표준 출력으로 낸다(perl — 값에 &·줄바꿈이 있어도 그대로).
fill() {
  perl -pe 's/@([A-Z_]+)@/exists $ENV{"T_$1"} ? $ENV{"T_$1"} : "\@$1\@"/ge' "$1"
}

if tar --version 2>/dev/null | grep -q 'GNU tar'; then
  tar_owner=(--owner=0 --group=0 --numeric-owner)
else
  tar_owner=(--uid 0 --gid 0 --numeric-owner)   # bsdtar(맥)
fi
export COPYFILE_DISABLE=1                        # 맥 tar가 ._ 파일을 끼우지 않게

# 같은 실행 파일이면 같은 패키지가 나오게 시각을 고정한다 — 덜 끝난 릴리스를 다시 올릴 때 formula 체크섬과
# tar.gz가 어긋나지 않는다. 기준은 SOURCE_DATE_EPOCH, 없으면 HEAD 커밋 시각(nfpm도 이 값을 따른다).
epoch="${SOURCE_DATE_EPOCH:-$(git -C "$root" log -1 --format=%ct 2>/dev/null || true)}"
export SOURCE_DATE_EPOCH="${epoch:-946684800}"

# 1) tar.gz(대상마다)와 deb·rpm(linux 대상만)
while read -r t; do
  os="${t%/*}"; arch="${t#*/}"
  stage="$work/stage-$os-$arch"
  mkdir -p "$stage"
  install -m 0755 "$dist/$bin-$os-$arch" "$stage/$bin"
  install -m 0644 "$root/LICENSE" "$stage/LICENSE"
  perl -e 'utime $ARGV[0], $ARGV[0], @ARGV[1 .. $#ARGV]' "$SOURCE_DATE_EPOCH" "$stage/$bin" "$stage/LICENSE"
  tar "${tar_owner[@]}" -cf - -C "$stage" "$bin" LICENSE | gzip -n > "$dist/$(tgz_name "$bin" "$ver" "$os" "$arch")"
  echo "tar.gz: $(tgz_name "$bin" "$ver" "$os" "$arch")"

  [ "$os" = linux ] || continue
  cfg="$work/nfpm-$arch.yaml"
  T_BIN="$bin" T_ARCH="$arch" T_VERSION="$ver" T_MAINTAINER="${repo%%/*}" \
    T_DESC="$(jq -Rn --arg d "$desc" '$d')" T_HOMEPAGE="https://github.com/$repo" \
    T_BIN_FILE="$stage/$bin" T_LICENSE_FILE="$stage/LICENSE" \
    fill "$root/packaging/nfpm/nfpm.yaml.tmpl" > "$cfg"
  nfpm package --config "$cfg" --packager deb --target "$dist/$(deb_name "$bin" "$ver" "$arch")" >/dev/null
  nfpm package --config "$cfg" --packager rpm --target "$dist/$(rpm_name "$bin" "$ver" "$arch")" >/dev/null
  echo "deb·rpm: $(deb_name "$bin" "$ver" "$arch") $(rpm_name "$bin" "$ver" "$arch")"
done <<< "$target_list"

# 2) SHA256SUMS — tar.gz·deb·rpm·실행 파일(이 CLI 릴리스의 자산만. dist의 다른 파일은 넣지 않는다)
sum_files="$( { exe_assets "$bin" "$targets_col"; package_assets "$bin" "$ver" "$targets_col" | grep -vxF -e "$bin.rb" -e SHA256SUMS; } | LC_ALL=C sort)"
# shellcheck disable=SC2086 # 파일 이름에 공백이 없다
(cd "$dist" && sha256_of $sum_files > SHA256SUMS)

# 3) Homebrew formula — 대상별 tar.gz 주소·체크섬. SHA256SUMS에서 체크섬을 읽는다.
sum_of() { awk -v f="$1" '$2 == f {print $1}' "$dist/SHA256SUMS"; }
brew_arch() { case "$1" in arm64) echo on_arm ;; amd64) echo on_intel ;; esac; }
brew_arch_sym() { case "$1" in arm64) echo ":arm64" ;; amd64) echo ":intel" ;; esac; }
# os_block <darwin|linux> <on_macos|on_linux> — 그 os의 대상이 없으면 아무것도 내지 않는다.
os_block() {
  local os="$1" fn="$2" archs a file
  archs="$(grep "^$os/" <<< "$target_list" | sed 's#.*/##' || true)"
  [ -n "$archs" ] || return 0
  echo "  $fn do"
  if [ "$(grep -c . <<< "$archs")" -eq 1 ]; then
    # 한 아키텍처뿐이면 on_arm·on_intel 없이 쓰고 다른 쪽은 설치를 막는다.
    file="$(tgz_name "$bin" "$ver" "$os" "$archs")"
    echo "    depends_on arch: $(brew_arch_sym "$archs")"
    echo "    url \"$base/$file\""
    echo "    sha256 \"$(sum_of "$file")\""
  else
    for a in arm64 amd64; do
      file="$(tgz_name "$bin" "$ver" "$os" "$a")"
      echo "    $(brew_arch "$a") do"
      echo "      url \"$base/$file\""
      echo "      sha256 \"$(sum_of "$file")\""
      echo "    end"
    done
  fi
  echo "  end"
}
blocks=""
for pair in darwin:on_macos linux:on_linux; do
  b="$(os_block "${pair%%:*}" "${pair##*:}")"
  [ -z "$b" ] || blocks+=$'\n'"$b"$'\n'
done
has_darwin=0; has_linux=0
grep -q '^darwin/' <<< "$target_list" && has_darwin=1
grep -q '^linux/' <<< "$target_list" && has_linux=1
depends=""
if [ "$has_darwin" = 1 ] && [ "$has_linux" = 0 ]; then depends=$'\n'"  depends_on :macos"$'\n'; fi
if [ "$has_linux" = 1 ] && [ "$has_darwin" = 0 ]; then depends=$'\n'"  depends_on :linux"$'\n'; fi
class="$(perl -e 'my $s = shift; $s =~ s/(^|[-_.])([a-zA-Z0-9])/uc($2)/ge; print $s' "$bin")"
T_BIN="$bin" T_CLASS="$class" T_DESC="$desc" T_HOMEPAGE="https://github.com/$repo" T_VERSION="$ver" \
  T_BLOCKS="$blocks" T_DEPENDS="$depends" \
  fill "$root/packaging/homebrew/formula.rb.tmpl" > "$dist/$bin.rb"
if grep -qE '@[A-Z_]+@' "$dist/$bin.rb"; then echo "::error::formula에 채우지 못한 자리가 남았다: $dist/$bin.rb" >&2; exit 1; fi

# 4) plan.sh가 기대하는 자산이 다 만들어졌는지 — 이름 규칙이 어긋나면 여기서 멈춘다.
missing=0
for a in $(exe_assets "$bin" "$targets_col") $(package_assets "$bin" "$ver" "$targets_col"); do
  [ -f "$dist/$a" ] || { echo "::error::$a가 만들어지지 않았다" >&2; missing=1; }
done
[ "$missing" -eq 0 ] || exit 1
echo "$name: 패키지 통과 ($dist)"
