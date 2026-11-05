#!/usr/bin/env bash
# plan.sh가 정한 CLI를 차례로 릴리스한다. 하나가 실패해도 나머지는 계속하고, 끝에 실패한 CLI를 적고 실패로 끝난다.
# 다시 돌리기는 workflow_dispatch(CLI 하나) 또는 다음 main push의 REPAIR_CHECK가 맡는다 —
# 전체를 다시 도는 `rerun --failed`가 필요 없다.
#
# 사용: scripts/release/publish.sh <plan.json>   (plan.sh의 stdout)
# 환경변수는 publish-one.sh 참고. CLI끼리는 병렬로 하지 않는다 — GitHub API 5xx와 로그 뒤섞임 때문이다
# (4개 타깃 빌드만 build.sh 안에서 병렬).
set -uo pipefail

[ "$#" -eq 1 ] || { echo "사용: $0 <plan.json>" >&2; exit 2; }
root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root" || exit 1
plan="$1"

ok=(); failed=()
while IFS= read -r target; do
  cli="$(jq -r .cli <<< "$target")"
  if scripts/release/publish-one.sh "$target"; then
    ok+=("$cli")
  else
    echo "::error::$cli 릴리스 실패 — 다음 CLI로 넘어간다" >&2
    failed+=("$cli")
  fi
done < <(jq -c '.targets[]' "$plan")

summary="${GITHUB_STEP_SUMMARY:-/dev/null}"
{
  echo "## 릴리스 결과"
  echo "- 성공(${#ok[@]}): ${ok[*]:-없음}"
  echo "- 실패(${#failed[@]}): ${failed[*]:-없음}"
} | tee -a "$summary"

[ "${#failed[@]}" -eq 0 ]
