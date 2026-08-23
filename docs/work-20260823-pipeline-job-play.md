# pipeline job play 커맨드 추가

## 배경

`PlayJob`(GitLab CI "when: manual" 잡을 수동 실행하는 API)이 SDK(`go-integrations-sdk/pkg/gitlab/pipeline.go:115`)에는
이미 있지만, `pipeline job` 서브커맨드에 노출된 적이 없다(`job.go`가 `view`/`list`/`retry`/`cancel`/`trace`만
등록). SDK에 있는데 CLI가 배선하지 않은 누락이다.

## 등급

`pipeline_job_retry`/`pipeline_job_cancel`과 같은 **보통의 쓰기**다(2026-07-22 판단, `mcp-design.md:354`
참고) — 잘못 실행해도 `job cancel`로 멈추거나 실패 후 `job retry`로 재시도할 수 있어 되돌릴 수 있다.
별도 사용자 논의(`mr_merge`류) 없이 바로 포함한다.

## 작업 항목

- [ ] `internal/cli/pipeline/job_play.go` 신설 — `job_retry.go`를 그대로 본뜬다: `Use: "play <job-id>"`,
      `api.PlayJob(client, project, jobID)` 호출, `newJobResult`로 출력
- [ ] `internal/cli/pipeline/job.go` — `newJobPlayCmd()`를 `AddCommand`에 추가
- [ ] `README.md` — 커맨드 표에 `pipeline job play <job-id>` 행 추가
- [ ] `CHANGELOG.md`, `changelog/20260823.md`

## 완료 기준

- [ ] `go build ./...` / `go vet ./...` 통과
- [ ] `pipeline-cli pipeline job play <job-id> --agent --json`이 `job_retry`와 동일한 형태의 성공 봉투를 낸다
