# 작업 계획: Actions 설정 빈자리 — 저장소 변수·워크플로 켜기/끄기·Actions 권한

## 배경

GitLab 쪽에서 CI 설정·스케줄을 CLI로 못 바꿔 사람에게 넘긴 일이 있었고(terraform-ephemeral-env E9), 사람이 GitHub도 같은 빈자리가 있으면 채우라고 했다. 요구(사람, 2026-10-24 원문): "개발하라고해라. 관련해서 github 도 없으면 해라고해라. 이건 되돌릴수있는 기능이다. 왜 구현하지 않았냐?" 뒤에 go-mcp-server github-mcp(#420ef305)가 이 CLI를 감싼다.

## 이미 있는 것 (빼는 항목)

- `workflow run`(workflow_dispatch, `--input` 포함) — 253ee8d, `docs/work-20261020-workflow-run.md`.
- GitHub 스케줄은 YAML `on.schedule`이라 API 대상이 아니다.

## 범위 (계획자 결정, 2026-10-24)

- **SDK는 고치지 않는다.** `workflow run`과 같이 `github.com/google/go-github/v69`를 직접 부른다. 쓰는 함수(v69.2.0에 있음 확인):
  - 변수: `client.Actions.ListRepoVariables / GetRepoVariable / CreateRepoVariable / UpdateRepoVariable / DeleteRepoVariable`
  - 워크플로: `client.Actions.EnableWorkflowByID|ByFileName`, `DisableWorkflowByID|ByFileName`
  - 권한: `client.Repositories.GetActionsPermissions / EditActionsPermissions`(enabled·allowed_actions), `GetActionsAllowed / EditActionsAllowed`(selected일 때 허용 목록), `GetDefaultWorkflowPermissions / EditDefaultWorkflowPermissions`(GITHUB_TOKEN 기본 권한·PR 승인 허용)
- 클라이언트·설정·출력은 `internal/cli/workflow/run.go`와 같은 길(`config.Load` → `cliutil.RepoRef` → `api.NewClientWithBaseURL` → `cliutil.WriteResult`)을 쓴다.

### 1. `variable` (새 최상위, `gh variable`과 같은 이름)

- `variable list` — 이름·값·수정 시각. 페이지는 끝까지 모은다.
- `variable get <name>`
- `variable set <name> --value <v>` — 있으면 Update, 없으면(404) Create. 결과에 `created: true|false`.
- `variable delete <name>` — **확인 프롬프트**(`--yes`, `--agent`면 생략, `pr merge` 패턴). 지우기 전에 Get으로 값을 읽어 결과에 `{name, value, deleted: true}`로 돌려준다 — 그 값으로 `variable set`하면 되살아나므로 `label delete`(항상 거부)와 달리 막지 않는다.
- 저장소 변수만 다룬다. 조직·환경 변수, 시크릿은 범위 밖.

### 2. `workflow enable|disable <workflow-file|id>`

- 인자 판별은 `parseWorkflowArg` 재사용. 결과 `{workflow, state: "active"|"disabled_manually"}`.
- 확인 프롬프트 없음 — 서로 되돌린다(`run rerun`/`cancel`과 같은 판단).

### 3. `actions permission view|update` (새 최상위 `actions`)

- `view` — 세 API를 모아 한 결과: `enabled`, `allowed_actions`(all|local_only|selected), `selected`(github_owned_allowed·verified_allowed·patterns_allowed — allowed_actions=selected일 때만 조회), `default_workflow_permissions`(read|write), `can_approve_pull_request_reviews`.
- `update` — 플래그 `--enabled`, `--allowed-actions`, `--github-owned-allowed`, `--verified-allowed`, `--patterns-allowed`(반복), `--default-workflow-permissions`, `--can-approve-pull-request-reviews`. **지정한 플래그(`Flags().Changed`)가 속한 API만 부른다.** 끝나면 `view`와 같은 결과를 출력한다. 값 검증(열거형)은 config 로딩 전에.
- 확인 프롬프트 없음 — 되돌릴 수 있는 설정 변경이다(사람 10-24).

## 작업 항목

- [x] `internal/cli/variable/` (신규) — `variable.go`·`list.go`·`get.go`·`set.go`·`delete.go`
- [x] `internal/cli/workflow/enable.go` (신규, enable·disable 둘) + `workflow.go`에 등록, Short 갱신
- [x] `internal/cli/actions/` (신규) — `actions.go`·`permission.go`(view·update)
- [x] `internal/cli/root.go` — `variable`·`actions` 등록
- [x] 단위 테스트 — 오프라인으로 가를 수 있는 것(인자·플래그 검증, Changed 플래그 → 부를 API 고르기, 결과 조립)
- [x] `README.md` 커맨드 표·예시, `skills/github-cli/SKILL.md` 명령 표, `CHANGELOG.md`, `changelog/20261024.md`

## 완료 기준

- `go build ./...` / `go vet ./...` / `gofmt -l .` / `go test ./...` 통과, 새 명령 `--help` 확인.
- 라이브 호출은 하지 않는다(실제 저장소 설정을 바꾼다).
- 커밋 `feat: Actions 저장소 변수·워크플로 켜기/끄기·Actions 권한 커맨드 추가`.

## 진행 상태

- 할일 #720e7242 — 구현·테스트 완료, 커밋 대기.
