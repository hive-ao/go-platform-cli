# 작업 계획: 워크플로우 실행(run)/job 재시도·취소·로그 조회 커맨드 추가

## 배경

`go-gitlab-cli`와 짝을 맞춰 GitHub Actions 쪽에도 동일한 공백이 있었다 — `pkg/github/workflow.go`가 조회 전용(`ListWorkflows`/`ListWorkflowRuns`/`GetWorkflowRun`/`ListWorkflowJobs`/`GetWorkflowJob`)만 감싸고 있어 job 재시도·로그 조회를 이 CLI로 할 수 없었다.

SDK(`go-integrations-sdk`)에 `RerunWorkflowJob`/`GetWorkflowJobLogsURL`/`RerunFailedWorkflowJobs`/`CancelWorkflowRun`을 추가하고 `pkg/github/v0.7.0`으로 태그·push 완료했다(2026-07-22, `go-integrations-sdk` 세션). 이 CLI에서 실제로 쓸 수 있도록 커맨드를 추가한다.

## 범위 (사용자 확인, 2026-07-22)

- SDK 의존성을 `pkg/github v0.5.0` → `v0.7.0`으로 갱신.
- 취소(Cancel)는 재시도로 되돌릴 수 있어 위험하지 않다는 판단(SDK 세션에서 이미 확인)을 그대로 따른다 — 확인 프롬프트(`--yes`) 없이 즉시 실행. `pr merge`(되돌릴 수 없음)와는 위험도가 다르다.
- **`run job`을 독립 서브그룹으로 재구성한다(파괴적 변경, 사용자가 명시적으로 선택).** `go-gitlab-cli`의 `pipeline job`과 동일한 재구성을 대칭으로 적용한다 — 기존 `run job <job-id>`(조회)/`run jobs <id>`(목록)를 `run job view <job-id>`/`run job list <run-id>`로 옮기고, 여기에 `rerun`/`log`를 추가한다.
- **job 로그는 URL이 아니라 로그 내용(텍스트)을 바로 출력한다.** SDK의 `GetWorkflowJobLogsURL`은 presigned URL만 반환하지만(별도 인증 불필요), CLI 레이어에서 그 URL을 직접 GET해 내용을 사람이 읽을 수 있는 텍스트로 보여준다 — `go-gitlab-cli`의 `pipeline job trace`(로그 내용 직접 출력)와 실사용 경험을 맞추기 위해서다. SDK가 URL만 반환하도록 한 결정과 모순되지 않는다 — "SDK는 얇게, CLI가 실사용 가치를 더한다"는 이 저장소들의 기존 원칙(`file get`, `mr diff` 등)과 같은 패턴이다.
- run 전체 재시도/취소는 GitHub 고유 용어를 따른다 — `run rerun`(GitLab의 `pipeline retry`에 대응, 실패한 job만 재시도)·`run cancel`. `run`이 이미 최상위 커맨드이므로 `pipeline retry <id>`처럼 별도 이동 없이 그대로 추가한다.

## 새 커맨드 구조

```
run list                       (기존, 변경 없음)
run view <id>                  (기존, 변경 없음)
run rerun <id>                 (신규) — RerunFailedWorkflowJobs
run cancel <id>                (신규) — CancelWorkflowRun
run job view <job-id>          (기존 "run job <job-id>"에서 이동)
run job list <run-id>          (기존 "run jobs <id>"에서 이동)
run job rerun <job-id>         (신규) — RerunWorkflowJob
run job log <job-id>           (신규) — GetWorkflowJobLogsURL 조회 후 URL을 직접 GET해 로그 내용 출력
```

## 작업 항목

### go.mod

- [ ] `go get gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/github@v0.7.0`

### internal/cli/run

- [ ] `run.go` — `NewCommand()`에 `newRerunCmd()`/`newCancelCmd()`/`newJobCmd()`(그룹) 등록, 기존 `newJobCmd()`(단건 조회)/`newJobsCmd()`(목록) 직접 등록 제거
- [ ] `rerun.go` (신규) — `run rerun <id>`, `api.RerunFailedWorkflowJobs` 호출(반환값 없음 — 실행 성공만 안내하는 결과 타입 필요)
- [ ] `cancel.go` (신규) — `run cancel <id>`, `api.CancelWorkflowRun` 호출(반환값 없음)
- [ ] `job.go` (변경) — job 서브그룹 진입점으로 재작성: `newJobCmd()`가 `job` 커맨드를 만들고 `view`/`list`/`rerun`/`log` 서브커맨드를 등록
- [ ] `job_view.go` (신규, 기존 `job.go`의 RunE 이동) — `job view <job-id>`, `api.GetWorkflowJob`
- [ ] `job_list.go` (신규, 기존 `jobs.go`에서 이동) — `job list <run-id>`, `api.ListWorkflowJobs`. `jobs.go` 삭제
- [ ] `job_rerun.go` (신규) — `job rerun <job-id>`, `api.RerunWorkflowJob`(반환값 없음)
- [ ] `job_log.go` (신규) — `job log <job-id>`, `api.GetWorkflowJobLogsURL`로 URL을 받은 뒤 `net/http`로 직접 GET해 본문을 읽어 텍스트로 출력. 새 결과 타입 `jobLogResult{JobID int64, Content string}`, `String()`은 원문 로그만 출력
- `RerunFailedWorkflowJobs`/`CancelWorkflowRun`/`RerunWorkflowJob`은 값을 반환하지 않는 API다 — 이 저장소에 이미 있는 관례(`webhook apply`가 `cliutil.WriteResult(..., fmt.Sprintf("..."), nil)`로 포맷된 문자열을 그대로 넘기는 방식, 별도 결과 타입 없음)를 그대로 따른다. 각 커맨드가 실행 후 메시지를 조립해 반환한다(예: `"워크플로우 실행 12345를 재시도했습니다."`)

### 문서

- [ ] `README.md` — 커맨드 표·예시를 새 구조로 갱신(`run jobs`/`run job` 표기를 `run job list`/`run job view`로 교체), rerun/cancel/log 예시 추가
- [ ] `docs/design.md` — "구조" 트리, `internal/cli/run` 컴포넌트 표, "### run" 절, "비자명한 설계 결정"(파괴적 재구성 이유·로그를 URL이 아닌 내용으로 출력하는 이유·확인 프롬프트 없음 이유) 갱신

### 검증

- [ ] `go build ./...` / `go vet ./...` / `gofmt -l .`
- [ ] 실제 저장소 대상으로 `run job list`/`run job view`가 기존과 동일하게 동작하는지 회귀 확인(재구성이므로 스모크 테스트 필수)

## 완료 기준

- [ ] 위 작업 항목 전부 완료
- [ ] 문서 갱신 후 사용자 확인 커밋
- [ ] 버전 태그 — 파괴적 변경이므로 사용자 확인 후 `v0.2.0`(0.x대 breaking, semver상 minor로 취급) 발행 여부 결정
