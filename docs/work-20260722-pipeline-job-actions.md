# 작업 계획: 파이프라인/job 재시도·취소·로그 조회 커맨드 추가

## 배경

파이프라인 장애 대응 중 job 재시도·실패 로그 조회를 이 CLI로는 할 수 없어 GitLab REST API를 curl로 직접 호출해 우회하고 있었다. SDK(`go-integrations-sdk`)에 `pkg/gitlab/pipeline.go`가 조회 전용(`ListProjectPipelines`/`GetPipeline`/`ListPipelineJobs`/`GetJob`)으로만 감싸고 있었기 때문이다.

SDK 쪽에 `RetryJob`/`CancelJob`/`GetJobTrace`/`RetryPipelineBuild`/`CancelPipelineBuild`를 추가하고 `pkg/gitlab/v0.10.0`으로 태그·push 완료했다(2026-07-22, `go-integrations-sdk` 세션). 이 CLI에서 실제로 쓸 수 있도록 커맨드를 추가한다.

## 범위 (사용자 확인, 2026-07-22)

- SDK 의존성을 `pkg/gitlab v0.8.0` → `v0.10.0`으로 갱신.
- 취소(Cancel)는 재시도로 되돌릴 수 있어 위험하지 않다는 판단(SDK 세션에서 이미 확인)을 그대로 따른다 — 확인 프롬프트(`--yes`) 없이 즉시 실행. `mr merge`(되돌릴 수 없음)와는 위험도가 다르다.
- **`pipeline job`을 독립 서브그룹으로 재구성한다(파괴적 변경, 사용자가 명시적으로 선택).** 기존 `pipeline job <job-id>`(조회)/`pipeline jobs <id>`(목록)를 `pipeline job view <job-id>`/`pipeline job list <pipeline-id>`로 옮기고, 여기에 `retry`/`cancel`/`trace`를 추가한다. `mr`/`issue`/`label`처럼 명사 하나에 동사를 모아두는 기존 관례와 일관되게 맞추고, 향후 job 관련 기능이 늘어도 깔끔하게 확장할 수 있게 하려는 목적이다.
- 파이프라인 전체 재시도/취소(`pipeline retry`/`pipeline cancel`)는 `pipeline` 최상위 아래 유지한다 — 대상이 파이프라인 ID라 `pipeline view <id>`와 같은 레벨이 맞다.

## 새 커맨드 구조

```
pipeline list                      (기존, 변경 없음)
pipeline view <id>                 (기존, 변경 없음)
pipeline retry <id>                (신규) — RetryPipelineBuild
pipeline cancel <id>               (신규) — CancelPipelineBuild
pipeline job view <job-id>         (기존 "pipeline job <job-id>"에서 이동)
pipeline job list <pipeline-id>    (기존 "pipeline jobs <id>"에서 이동)
pipeline job retry <job-id>        (신규) — RetryJob
pipeline job cancel <job-id>       (신규) — CancelJob
pipeline job trace <job-id>        (신규) — GetJobTrace, 원문 로그 텍스트 출력
```

## 작업 항목

### go.mod

- [x] `go get gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/gitlab@v0.10.0`

### internal/cli/pipeline

- [x] `pipeline.go` — `NewCommand()`에 `newRetryCmd()`/`newCancelCmd()`/`newJobCmd()`(그룹) 등록, 기존 `newJobCmd()`(단건 조회)/`newJobsCmd()`(목록) 직접 등록 제거
- [x] `retry.go` (신규) — `pipeline retry <id>`, `api.RetryPipelineBuild` 호출, `pipelineResult` 재사용
- [x] `cancel.go` (신규) — `pipeline cancel <id>`, `api.CancelPipelineBuild` 호출, `pipelineResult` 재사용
- [x] `job.go` (변경) — job 서브그룹 진입점으로 재작성: `newJobCmd()`가 `job` 커맨드를 만들고 `view`/`list`/`retry`/`cancel`/`trace` 서브커맨드를 등록
- [x] `job_view.go` (신규, 기존 `job.go`의 RunE 이동) — `job view <job-id>`, `api.GetJob`
- [x] `job_list.go` (신규, 기존 `jobs.go`에서 이동) — `job list <pipeline-id>`, `api.ListPipelineJobs`. `jobs.go` 삭제
- [x] `job_retry.go` (신규) — `job retry <job-id>`, `api.RetryJob`, `jobResult` 재사용
- [x] `job_cancel.go` (신규) — `job cancel <job-id>`, `api.CancelJob`, `jobResult` 재사용
- [x] `job_trace.go` (신규) — `job trace <job-id>`, `api.GetJobTrace`. 새 결과 타입 `jobTraceResult{JobID int, Content string}`, `String()`은 원문 로그만 출력(파일 조회의 `fileResult` 패턴과 동일)

### 문서

- [x] `README.md` — 커맨드 표·예시를 새 구조로 갱신(`pipeline jobs`/`pipeline job` 표기를 `pipeline job list`/`pipeline job view`로 교체), 재시도/취소/로그 예시 추가
- [x] `docs/design.md` — "구조" 트리, `internal/cli/pipeline` 컴포넌트 표, "### pipeline" 절, "비자명한 설계 결정"(파괴적 재구성 이유·확인 프롬프트 없음 이유) 갱신

### 검증

- [x] `go build ./...` / `go vet ./...` / `gofmt -l .`
- [x] 실제 프로젝트 대상으로 `pipeline job list`/`pipeline job view`가 기존과 동일하게 동작하는지 회귀 확인(재구성이므로 스모크 테스트 필수) — `frefins/frefins-backend` job #31010에 `pipeline job view`/`pipeline job trace` 실행해 정상 동작 확인(read-only)

## 완료 기준

- [x] 위 작업 항목 전부 완료
- [x] 문서 갱신 후 사용자 확인 커밋 — `0bccc32`(계획), `3c5d493`(구현), push 완료
- [x] 버전 태그 — `v0.2.0` 발행 및 push 완료(사용자 확인, 2026-07-22)
