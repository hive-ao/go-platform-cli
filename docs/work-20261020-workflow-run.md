# 작업 계획: 워크플로우 수동 실행(`workflow run`, workflow_dispatch) 커맨드 추가

## 배경

하이브 DevOps 그래프 L3(「▷ 파이프라인 실행」)가 이 CLI로 GitHub Actions 워크플로우를 실행해야 하는데, `workflow`는 `list`만, `run`은 이력 조회·재시도·취소만 있어 새 실행을 일으킬 수 없었다(README에 「트리거는 지원하지 않음」). 사용자 요구(2026-10-17): "devops 파이프라인에서 실행할 수 있게해라."

## 범위 (계획자 결정, 2026-10-20)

- **SDK는 고치지 않는다.** `go-integrations-sdk/pkg/github`는 `CreateWorkflowDispatchEvent*`를 일부러 감싸지 않았다. CLI가 이미 `github.com/google/go-github/v69`를 직접 쓰므로 `client.Actions.CreateWorkflowDispatchEventByID/ByFileName`을 바로 부른다 — SDK 태그·의존성 갱신이 필요 없다.
- 형태: `workflow run <workflow-file|id> --ref <branch|tag> [--input KEY=VALUE ...]`. 인자가 숫자면 ByID, 아니면 ByFileName. `--ref` 필수.
- dispatch API는 204만 돌려주고 새 run ID를 주지 않는다. 결과는 `{workflow, ref, dispatched: true, runs_url}`. 하이브는 `run list --branch <ref> --event workflow_dispatch`로 새 run을 찾는다. 폴링은 넣지 않는다.
- 새 실행은 배포를 일으킬 수 있어 `pr merge`의 확인 프롬프트 패턴을 따른다(`--yes` 또는 `--agent`면 생략).

## 작업 항목

- [x] `internal/cli/workflow/run.go` (신규) — 인자 판별(`parseWorkflowArg`) → `--input` 파싱(`parseInputs`, 첫 `=`로만 분리·빈 키/중복 키 오류) → 확인 프롬프트 → dispatch → `workflowRunResult`. 입력 검증은 config 로딩 전에 해 오프라인 오류가 먼저 난다.
- [x] `runs_url` — 파일명이면 `<web>/<owner>/<repo>/actions/workflows/<file>`, ID면 `<web>/<owner>/<repo>/actions`. Enterprise host는 `/api/v3` 접미사를 떼서 웹 주소로 쓴다.
- [x] `internal/cli/workflow/workflow.go` — `newRunCmd()` 등록, Short를 「조회·실행」으로.
- [x] `internal/cli/workflow/run_test.go` — 숫자/파일명 판별, `--input` 형식 오류, `--ref` 누락·공백, `runs_url` 조립.
- [x] `README.md` 커맨드 표·예시, `skills/github-cli/SKILL.md` 명령 표, `CHANGELOG.md`, `changelog/20261020.md`.

## 검증

- [x] `go build ./...` / `go vet ./...` / `gofmt -l .` / `go test ./...`
- [x] `github-cli workflow run --help` 확인. 실제 저장소의 워크플로우를 돌리는 라이브 호출은 하지 않았다(배포 유발 가능).

## 완료 기준

- [x] 위 작업 항목 전부 완료, `feat/workflow-run` 브랜치에 커밋.
