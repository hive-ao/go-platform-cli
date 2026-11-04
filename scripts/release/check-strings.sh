#!/usr/bin/env bash
# 바이너리에 비밀 값이 박혀 있는지 문자열로 점검한다. 걸리면 종료 코드 1, 사용·패턴 오류는 2.
#
# 사용: scripts/release/check-strings.sh [--cli <이름>] <바이너리…>
#   --cli <이름>              scripts/release/clis.tsv의 그 CLI 금지 패턴(deny 열)을 공통 패턴에 더한다.
#   RELEASE_DENY_PATTERNS     (환경변수, 선택) 더할 ERE. 여러 개는 | 로 잇는다.
#
# 옛 go-*-cli 저장소들의 판(main과 fix/check-strings* 브랜치, 2026-11-04)을 합친 한 벌이다. 지킨 것:
#   - 끝까지 읽는다. `grep -m`·`grep -q`로 일찍 끊으면 strings가 SIGPIPE로 죽고 pipefail 아래에서
#     그 실패가 "0건"과 섞여 키를 놓친다. strings 출력을 파일에 받아 패턴마다 grep -c로 끝까지 센다.
#   - 걸린 값은 로그에 찍지 않는다 — 파일 이름·패턴 이름·건수만.
#   - 검사할 파일이 없거나, 비었거나, strings 출력이 비면 실패한다(빈 글롭으로 통과하지 않는다).
#   - 패턴이 올바른 ERE가 아니면 실패한다(grep 종료 2가 "안 걸림"으로 보이지 않게).
#   - 일치를 둘러싼 영숫자([A-Za-z0-9_]) 덩어리가 RUN_LIMIT(1000)자 이상이면 garble 난독화 이름표의 우연한
#     일치로 보고 건수만 알린다(실패 아님). garble 빌드에는 수십만 자짜리 무작위 영숫자 덩어리가 있어
#     gh[pousr]_+36자 같은 모양이 우연히 생긴다(cloudflare-cli, 2026-11-04). 진짜 키는 일반 빌드에 평범한
#     문자열로 들어가 거기서 걸리므로 놓치지 않는다. 앞에 경계 문자를 요구하는 식으로 좁히지 않는다 —
#     Go는 문자열 리터럴을 구분자 없이 이어 두므로 진짜 키 앞에도 영숫자가 붙을 수 있다.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"

cli=""
if [ "${1:-}" = "--cli" ]; then
  [ "$#" -ge 2 ] || { echo "사용: $0 [--cli <이름>] <바이너리…>" >&2; exit 2; }
  cli="$2"; shift 2
fi
if [ "$#" -eq 0 ]; then
  echo "사용: $0 [--cli <이름>] <바이너리…>" >&2
  exit 2
fi

# 이름=ERE. 이름만 로그에 나온다.
names=(aws-access-key private-key github-token github-pat gitlab-pat slack-token)
regexes=(
  'AKIA[0-9A-Z]{16}'
  '-----BEGIN [A-Z ]*PRIVATE KEY-----'
  'gh[pousr]_[A-Za-z0-9]{36}'
  'github_pat_'
  'glpat-'
  'xox[abprs]-[0-9]+-'
)

if [ -n "$cli" ]; then
  row="$(awk -F'\t' -v n="$cli" '!/^#/ && $1 == n' "$here/clis.tsv")"
  if [ -z "$row" ]; then
    echo "::error::clis.tsv에 CLI '$cli'가 없다" >&2
    exit 2
  fi
  deny="$(printf '%s' "$row" | cut -f8)"
  if [ -n "$deny" ] && [ "$deny" != "-" ]; then
    rest="$deny"
    while [ -n "$rest" ]; do
      item="${rest%%;;*}"
      if [ "$item" = "$rest" ]; then rest=""; else rest="${rest#*;;}"; fi
      [ -n "$item" ] || continue
      case "$item" in
        *=*) names+=("$cli:${item%%=*}"); regexes+=("${item#*=}") ;;
        *) echo "::error::clis.tsv '$cli' deny 항목이 <이름>=<ERE>가 아니다" >&2; exit 2 ;;
      esac
    done
  fi
fi
if [ -n "${RELEASE_DENY_PATTERNS:-}" ]; then
  names+=(RELEASE_DENY_PATTERNS); regexes+=("$RELEASE_DENY_PATTERNS")
fi

for i in "${!regexes[@]}"; do
  rc=0; grep -E -- "${regexes[$i]}" </dev/null >/dev/null 2>&1 || rc=$?
  if [ "$rc" -gt 1 ]; then
    echo "::error::금지 패턴 ${names[$i]}이(가) 올바른 ERE가 아니다" >&2
    exit 2
  fi
done

RUN_LIMIT="${RUN_LIMIT:-1000}"
command -v perl >/dev/null || { echo "::error::perl이 없다" >&2; exit 2; }

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT

fail=0
for f in "$@"; do
  if [ ! -f "$f" ]; then
    echo "::error::$f 파일이 없다" >&2
    fail=1; continue
  fi
  if [ ! -s "$f" ]; then
    echo "::error::$f 파일이 비었다" >&2
    fail=1; continue
  fi
  if ! strings -a "$f" > "$tmp"; then
    echo "::error::$f strings 실패" >&2
    fail=1; continue
  fi
  if [ ! -s "$tmp" ]; then
    echo "::error::$f 에서 문자열이 하나도 나오지 않았다" >&2
    fail=1; continue
  fi
  hit=0
  for i in "${!regexes[@]}"; do
    rc=0
    count="$(grep -E -c -- "${regexes[$i]}" "$tmp")" || rc=$?
    if [ "$rc" -gt 1 ]; then
      echo "::error::$f 점검 중 오류(패턴 ${names[$i]}, grep 종료 $rc)" >&2
      fail=1
    elif [ "$count" -gt 0 ]; then
      # 일치마다 둘러싼 영숫자 덩어리 길이를 본다. 값은 출력하지 않고 건수만 센다.
      rc=0
      counts="$(grep -E -- "${regexes[$i]}" "$tmp" | RE="${regexes[$i]}" LIMIT="$RUN_LIMIT" perl -ne '
        BEGIN { $re = $ENV{RE}; $lim = $ENV{LIMIT}; $real = 0; $noise = 0 }
        chomp;
        while (/$re/g) {
          my ($s, $e) = ($-[0], $+[0]);
          my $l = $s; $l-- while $l > 0 && substr($_, $l - 1, 1) =~ /\w/;
          my $r = $e; $r++ while $r < length($_) && substr($_, $r, 1) =~ /\w/;
          if ($r - $l >= $lim) { $noise++ } else { $real++ }
          pos($_) = $e > $s ? $e : $s + 1;
        }
        END { print "$real $noise\n" }')" || rc=$?
      if [ "$rc" -ne 0 ] || [ -z "$counts" ]; then
        echo "::error::$f 점검 중 오류(패턴 ${names[$i]}, 일치 분석 실패)" >&2
        fail=1; continue
      fi
      read -r real noise <<< "$counts"
      if [ "$noise" -gt 0 ]; then
        echo "::notice::$f 패턴 ${names[$i]}: ${RUN_LIMIT}자 이상 무작위 영숫자 덩어리(난독화 이름표) 안 일치 ${noise}건은 건너뛴다" >&2
      fi
      if [ "$real" -gt 0 ]; then
        echo "::error::$f 에 금지 패턴 ${names[$i]}과(와) 맞는 문자열이 ${real}건 있다" >&2
        hit=1; fail=1
      fi
    fi
  done
  [ "$hit" -eq 1 ] || echo "ok: $f (${#regexes[@]}개 패턴)"
done
exit "$fail"
