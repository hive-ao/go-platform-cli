# pipeline job play 커맨드 추가

**완료 (2026-09-10).** 이 계획 자체는 2026-08-23에 작성됐지만 실행으로 이어지지 않은 채 약 2주 넘게 방치됐다 — `go-mcp-server`의 `gitlab-mcp` 세션에서 "GitLab에 play는 없냐"는 질문이 나와 다시 발견됐고, 그제야 이 계획 그대로 구현됐다. 실제 변경은 `9993c4c`(`feat: pipeline job play 커맨드 추가`) 참고. 계획과 실행 사이의 간극에 대한 교훈은 `docs/design.md`의 "비자명한 설계 결정"(`pipeline job play`를 뒤늦게 추가한 이유, 2026-09-10) 참고.

## 배경

`PlayJob`(GitLab CI "when: manual" 잡을 수동 실행하는 API)이 SDK(`go-integrations-sdk/pkg/gitlab/pipeline.go:115`)에는
이미 있지만, `pipeline job` 서브커맨드에 노출된 적이 없다(`job.go`가 `view`/`list`/`retry`/`cancel`/`trace`만
등록). SDK에 있는데 CLI가 배선하지 않은 누락이다.

## 등급

`pipeline_job_retry`/`pipeline_job_cancel`과 같은 **보통의 쓰기**다(2026-07-22 판단, `mcp-design.md:354`
참고) — 잘못 실행해도 `job cancel`로 멈추거나 실패 후 `job retry`로 재시도할 수 있어 되돌릴 수 있다.
별도 사용자 논의(`mr_merge`류) 없이 바로 포함한다.

## 작업 항목

- [x] `internal/cli/pipeline/job_play.go` 신설 — `job_retry.go`를 그대로 본뜬다: `Use: "play <job-id>"`,
      `api.PlayJob(client, project, jobID)` 호출, `newJobResult`로 출력
- [x] `internal/cli/pipeline/job.go` — `newJobPlayCmd()`를 `AddCommand`에 추가
- [x] `README.md` — 커맨드 표에 `pipeline job play <job-id>` 행 추가
- [x] `CHANGELOG.md`, `changelog/20260910.md` (계획은 20260823에 썼지만 실행은 20260910이라 실행일 기준 changelog에 기록 — `docs/work-*.md` 파일명 자체는 계획 시점 그대로 유지)

## 완료 기준

- [x] `go build ./...` / `go vet ./...` 통과
- [x] `gitlab-cli pipeline job play <job-id> --agent --json`이 `job_retry`와 동일한 형태의 성공 봉투를 낸다(코드 경로가 완전히 동일해 구조적으로 보장됨 — `go build`/`go vet`으로 확인, GitLab manual job 대상 실호출 검증은 하지 않음)
