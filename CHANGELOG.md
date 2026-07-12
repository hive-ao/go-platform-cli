# CHANGELOG

## 2026-07-12

- 프로젝트 초기 세팅: `go.mod`, `cmd/main.go` + `internal/cli/root.go`(글로벌 플래그), `build.sh`, `.gitlab-ci.yml`, `.gitmessage.txt`, `config.yaml.example`
- 설정/출력 기반: `internal/config`(우선순위 병합), `internal/output`(human/json/yaml 포매터) 구현 및 테스트 추가. SDK(`pkg/github`) 태그 발행 전까지 로컬 `go.work` 오버레이로 개발
- `repo list`/`view`/`create` 커맨드 구현. `repo delete`는 항상 거부
- `issue list`/`view`/`create`/`update`/`close`/`reopen` 커맨드 구현
- `issue comment list`/`create`/`update` 서브커맨드 구현
- `internal/cli/cliutil` 신설 — `WriteResult`/`Meta`, override/optional 플래그 헬퍼, `RepoRef()`, `BodyFromEditor()`
- `pr list`/`view`/`create`/`update`/`close` 커맨드 구현(reopen 없음 — SDK 미제공)
- `pr comment list`/`create`/`update`, `pr review list`/`create` 서브커맨드 구현. 인라인 댓글 입력은 `--comment path:line:body` 반복 지정으로 확정
- `label list`/`view`/`create`/`update` 커맨드 구현. `label delete`는 항상 거부
- `webhook apply` 커맨드 구현 — config의 `repo.webhooks` 또는 `--url`로 지정한 단일 webhook을 선언적으로 등록
- AI 에이전트 모드 완성: `cliutil.ResolveAgentMode`/`PrintAgentError`/`ExitCode`, `root.go`의 `Execute()`가 이를 사용하도록 갱신
- `pr diff` 커맨드 구현 — `CommitFile.Patch`로 파일별 unified diff 조회. `file get` 커맨드 구현 — 저장소 파일 전체 내용 조회(`--ref`). 두 커맨드로 AI 코드리뷰 워크플로우(diff → 인라인 댓글) 완성
- `README.md` 작성 — 설치, 커맨드 전체 표, 사용 예시, 삭제 제약 안내, AI 에이전트 모드 코드리뷰 워크플로우. Phase 1~10 전부 완료
- SDK가 `pkg/github/v0.2.0`에서 `UpdateRepo`/`ApplyProtectedBranches` 추가. `repo update` 커맨드 신설, `repo.protected_branches` config 지원. `repo create`/`repo update`가 `applyExtras`(webhook + 브랜치 보호 재적용)를 공유하도록 리팩터링. `webhook apply` 독립 커맨드는 그대로 유지
