# PR/MR 병합 — 가드에서 빼고 기본을 fast-forward로

원문: 하이브 할일 #ecda2ded (hive 계획자가 넘김, 사람 승인됨)

## 요구 (사람 원문, 2026-11-06)

- 「그게 왜 되돌릴수 없는 거지? 리베이스도 아니고 강제 푸시도 아닌데 짜증나는구만!!!!!!!!!!!!」 — `github-cli pr merge`가 `pkg/guard`에 막혀 go-mcp-server PR #37을 병합하지 못한 데 대해.
- 「병합은 ff 가 필수일텐데 왜 머지 커밋으로 병합하는 거지?」

## 사실 (코드 확인)

- `cli/github/internal/cli/pr/merge.go`, `cli/gitlab/internal/cli/mr/merge.go`가 `RunE` 맨 앞에서 `cliutil.Guard(cmd, "병합은 되돌릴 수 없다")`로 막는다. `Short`와 확인 프롬프트에도 「되돌릴 수 없음」이 있다.
- github: `--merge-method` 기본 빈 값 → GitHub 기본 merge(머지 커밋). GitHub 병합 API에는 fast-forward가 없다(rebase도 커밋을 새로 만든다).
- SDK `go-integrations-sdk/pkg/github` v0.9.0에는 ref 갱신 함수가 없다. 이 CLI는 go-github를 직접 부르지 않고 SDK를 거친다(저장소 규칙).
- gitlab: `mr merge`는 프로젝트 `merge_method`(merge·rebase_merge·ff)를 따른다 — 요청마다 고를 수 없다. SDK `pkg/gitlab` v0.13.0의 `GetProject`로 `merge_method`를 읽을 수 있다. `merge`·`rebase_merge` 둘 다 머지 커밋을 만든다.
- gitlab `mr merge --remove-source-branch`는 병합 뒤 소스 브랜치를 지운다 — 지우는 일이다.

## 결정 (계획자 판단)

1. 병합은 가드에서 뺀다 — `git revert`로 되돌릴 수 있고 이력을 지우지 않는다. 가드는 지우는 일에만 남긴다. 다른 `Guard` 사용처는 그대로.
   - 예외: gitlab `mr merge --remove-source-branch`는 브랜치를 지우므로 그 플래그를 줄 때만 가드한다.
2. 기본 병합은 fast-forward. 근거: 개발 지침(전역 `CLAUDE.md` 「Git › 초기화」)이 모든 저장소에 `git config merge.ff only`를 건다 — 로컬 병합에서만 걸리고 API 병합에는 안 걸려서, CLI도 같은 규칙을 따르게 한다.
   - gitlab: 프로젝트 `merge_method`가 `ff`가 아니면 기본 병합은 아무것도 바꾸지 않고 실패한다(무엇을 바꾸면 되는지 포함 — 프로젝트 설정을 ff로, 또는 머지 커밋 허용 플래그). 머지 커밋을 명시적으로 허용하는 플래그를 둔다(이름은 작업자가 정한다).
   - github: 기본(ff)은 base 브랜치 ref를 PR head SHA로 옮긴다(git refs 갱신, `force=false`) — GitHub이 PR을 merged로 표시한다. base가 head의 조상이 아니면 실패하고 「리베이스가 필요하다」를 알린다. 기존 `merge|squash|rebase`는 `--merge-method`로 그대로.
   - github ff에 필요한 함수는 SDK `pkg/github`에 더한다(go-integrations-sdk 계획자 몫) — 그 태그가 나온 뒤 이 저장소가 쓴다.
3. 조각
   - A (이 저장소, 바로): 두 명령의 가드 제거·문구 고침 + gitlab ff 기본.
   - S (go-integrations-sdk): `pkg/github`에 PR fast-forward 함수.
   - B (이 저장소, S와 SDK 태그 뒤): github ff 기본.
4. 버전 올리기·릴리스는 할일에 넣지 않는다(사람 몫). 미리 묻지 않는다 — 조각이 끝나면 무엇이 올라가는지(SDK `pkg/github` 다음 태그, `develop → main` 뒤 release.yml이 다는 github-cli·gitlab-cli 태그)를 알리고 사람이 시킬 때 한다(전역 지침 「명시적 요청이 있을 때만 › 버전 올리기」, 사람 답 2026-11-06 「개발 가이드에 그렇게 되어잇지 않냐?」). 저장소 문서(README·design.md 허용 목록 범위)는 계획자가 A 뒤에 고친다.

## 완료 기준

- allow.yaml 없이 `github-cli pr merge`·`gitlab-cli mr merge`가 가드에 막히지 않는다(gitlab `--remove-source-branch`만 막힌다).
- 옵션 없이 병합하면 ff로 들어가 머지 커밋이 생기지 않는다. ff가 안 되는 상태(base가 앞서 있음·gitlab 프로젝트가 ff 아님)는 아무것도 바꾸지 않고 이유와 함께 실패한다.
- 기존 merge|squash|rebase(gitlab은 squash·명시 플래그)는 그대로 된다. `make build vet test` 통과.

## 진행

- [x] A — gitlab ff 기본(`--allow-merge-commit`)·두 명령 가드 제거, `--remove-source-branch`만 가드 (f2b4bbd16)
- [x] S — SDK pkg/github `FastForwardPullRequest` (go-integrations-sdk 5e68ef518, 태그 pkg/github/v0.10.0)
- [x] B — github ff 기본(`--merge-method ff` 기본, SDK v0.10.0) (3a93ae454)
- [x] 문서 현행화(README 허용 목록 예시·design.md 「결정」 병합 제외·cli/github·cli/gitlab README) (7e4e9e0, cli/github README는 3a93ae454)
