# project trigger·variable 커맨드

**진행 중 (2026-10-26).** 하이브 할일 #7d57513b. go-devopsman 서버 단계에서 devops-terraform에 트리거 토큰을 만들고
CI 변수 `EPH_NOTIFY_URL`·`EPH_NOTIFY_TOKEN`을 등록해야 하는데, gitlab-cli v0.7.0·gitlab MCP에 길이 없다(curl 금지).

## 요구

- 사람(10-26, go-devopsman 계획자 전달): 트리거 토큰 생성·CI 변수 등록을 「너가해라.」
- 요청 계획자 제안: `project trigger list|create --description`(토큰을 `--out` 파일 0600으로), `project variable list|set|delete`
  (`--masked`·`--protected`·`--value-file`), 같은 기능의 MCP 도구.

## 지금 (실측)

- go-gitlab v0.108.0: `PipelineTriggersService`(List/Get/Add/…), `ProjectVariablesService`(List/Get/Create/Update) 모두 있다.
- SDK v0.13.0 `ApplyVariables(client, projectID, []VariableInput)` — 키로 맞춰 없으면 만들고 다르면 고치고 같으면 건너뛴다.
  `project create/update`가 config.yaml 변수를 이것으로 반영한다.
- 저장소는 삭제를 제공하지 않는다. 예외는 스케줄 변수 떼기(`--unset-var`) 하나 — 값을 view로 보고 다시 붙일 수 있어서.

## 결정 (계획자 판단)

1. **브랜치 `feat/project-trigger-variable`** — `feat/pipeline-create`(main 77c3f2e + 문서 커밋) 위에서 땄다.
2. **`project trigger list <project>` · `project trigger create <project> --description <d> [--out <파일>]`**
   - `create`: `--out`을 주면 토큰을 그 파일에 0600으로 쓰고(이미 있으면 오류, 덮지 않는다) 출력에는 토큰을 빼고 id·설명·파일 경로만 낸다.
   - 🔴 에이전트 모드에서 `--out`이 없으면 API 호출 전에 오류 — 토큰이 AI 대화에 남지 않게 한다. 사람 모드는 `--out` 없으면 표준 출력에 토큰.
   - `list`: 토큰은 뒤 4자리만 보인다(`****abcd`). id·설명·소유자·마지막 사용 시각.
   - 트리거 수정·삭제·소유권 가져오기·트리거로 실행은 이번에 없다.
3. **`project variable list <project>` · `project variable set <project> <KEY> (--value <v> | --value-file <파일|->)`**
   - `set`: `--protected`·`--masked`·`--raw`·`--type env_var|file`·`--environment-scope`(기본 `*`). 있으면 고치고 없으면 만든다.
     `--value`·`--value-file` 중 정확히 하나. `--value-file -`은 표준 입력, 끝 개행 하나는 뗀다.
   - 출력에 값을 싣지 않는다(키·플래그·scope만). `list`도 값 없이 키·type·protected·masked·raw·scope.
   - SDK `ApplyVariables`는 scope·raw를 받지 않으므로 go-gitlab `ProjectVariables`를 직접 부른다(같은 scope 키를 Get → Update/Create).
   - 🔴 **`delete`는 만들지 않는다** — 마스킹 변수 값은 그 변수에만 있는 시크릿이라 지우면 되살릴 근거가 없다. 지금 쓰임(등록)에도 필요 없다.
4. **MCP 도구는 go-mcp-server 경로 몫**으로 넘긴다(이 할일 완료·릴리스 뒤).
5. 릴리스는 v0.8.0(새 명령 → minor) — push·PR·머지·태그는 사람 승인으로 계획자가 낸다.

## 작업 항목

- [x] `internal/cli/project/trigger*.go`, `internal/cli/project/variable*.go` 신설 + `project.go` 등록
- [x] 단위 테스트 — `--out` 파일 권한·기존 파일 거부·에이전트 모드 `--out` 강제, `--value`/`--value-file` 배타, httptest로 Create/Update 분기·scope
- [x] `README.md` 커맨드 표·사용 예·위험도 표, `docs/design.md` 「커맨드 개요」 project 절, `skills/gitlab-cli/SKILL.md`
- [x] `CHANGELOG.md`, `changelog/20261026.md`

## 완료 기준

- `GOWORK=off go build/vet/test ./...` 통과
- 출력(사람·`--agent` JSON 모두)에 토큰 전체·변수 값이 나오지 않는다(사람 모드 `--out` 없는 `trigger create` 제외)
- 실제 GitLab에는 쓰기 호출을 하지 않는다

## 남은 것

- MCP 도구(go-mcp-server), devops-terraform 실제 등록(go-devopsman 계획자)

## 릴리스 (사람 승인 10-26 17:00, 결정 답 「추천대로」)

#7d57513b 완료 뒤 계획자가 실행한다.

- [x] `feat/project-trigger-variable` push → main으로 PR, CI 통과 시 머지 — hive-ao PR #9 머지 3beb02e
- [x] 머지 뒤 main에 `v0.8.0` 태그 push — GitHub 릴리스 게시(run 40290255834). 설치본(`~/.local/bin/gitlab-cli`) 교체는 사람 몫
- [x] #056c7a18(go-mcp-server MCP 도구) 선행 풀림 확인
