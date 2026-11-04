# CHANGELOG

## 2026-11-04
- github: main 머지 때 자동 태그 + garble 빌드본을 공개 저장소 `github-cli/vX.Y.Z` Release로 올리는 `release.yml` 신설, `ci.yml`의 태그 release 잡 삭제. 문자열 점검·일반↔garble 출력 대조 스크립트 포함. 상세는 `changelog/20261104.md`.
- aws: `release.yml` 추가 — main 머지 때 자동 태그 + garble 빌드본 공개 릴리스(`aws-cli/vX.Y.Z`), ci.yml release 잡 삭제. 상세 내용은 `changelog/20261104.md` 참고.
- aws: ## 2026-10-27 (2)
- aws: `secrets list [--prefix] [--limit]`·`secrets get <secret-id> [--key]` 추가 — Secrets Manager 시크릿 조회(값은 get만). 상세 내용은 `changelog/20261027.md` 참고.
- cloudflare: main 머지 때 자동 태그 + garble 빌드본 공개 릴리스(`release.yml`). 상세 내용은 `changelog/20261104.md` 참고. 문자열 점검(`check-strings.sh`)의 fail-open·값 노출·없는 파일 통과 수정.

## 2026-10-27
- aws: `ecr policy <repo>... [--registry-id]` 추가 — ECR 리포 정책 조회. 상세 내용은 `changelog/20261027.md` 참고.

## 2026-10-26
- aws: `ecr repos <name>...`·`ecr images <repo> [--limit]` 추가 — ECR 리포 존재·이미지 push 조회. 상세 내용은 `changelog/20261026.md` 참고.

## 2026-10-24
- github: Actions 설정 커맨드 신설 — `variable list|get|set|delete`(저장소 변수, `delete`만 확인 프롬프트·지운 값 반환), `workflow enable|disable`, `actions permission view|update`(Actions 사용 여부·허용 액션·GITHUB_TOKEN 기본 권한, 지정한 플래그가 속한 API만 호출). SDK는 그대로 두고 go-github client를 직접 호출. 상세는 `changelog/20261024.md`.

## 2026-10-22
- mariadb 가드를 선두 키워드 허용 목록으로 바꿔 EXECUTE·CREATE·CALL 등 우회를 막음
- mariadb-cli·pkg/mariadb를 모노레포(cli/mariadb·pkg/mariadb)로 옮김

## 2026-10-20
- github: `repo view` 출력에 `archived` 필드 추가(json/yaml `archived`, human `Archived:` 줄). 상세는 `changelog/20261020.md`.
- github: `repo archive <owner/repo>` 신설 — 저장소를 아카이브(읽기 전용)한다. 해제(unarchive)는 GitHub API가 지원하지 않아 웹(Settings › Danger Zone)에서만 가능. SDK `pkg/github v0.8.0` → `v0.9.0`(`ArchiveRepo`). 상세는 `changelog/20261020.md`.
- github: `workflow run <file|id> --ref <branch|tag> [--input KEY=VALUE]` 신설 — workflow_dispatch로 워크플로우를 수동 실행. 숫자 인자는 ID, 그 외는 파일명. 확인 프롬프트(`--yes`·`--agent`면 생략). 결과 `{workflow, ref, dispatched, runs_url}`(API가 새 run ID를 주지 않음). SDK는 그대로 두고 go-github client를 직접 호출. 상세는 `changelog/20261020.md`.

## 2026-10-18
- aws: `codedeploy deployments <app> <group> [--limit]` 추가 — 배포 그룹의 최근 배포를 최신 순으로 조회. 상세 내용은 `changelog/20261018.md` 참고.

## 2026-10-17
- github: 연결 프로필 추가 — `--profile`·`GITHUB_CLI_PROFILE`·`default.profile`, `profiles.<이름>.{token,host}`, `config profile list`. `host`(또는 `default.host`)로 GitHub Enterprise Server를 지정한다(비우면 github.com). `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. SDK `pkg/github v0.7.0` → `v0.8.0`. 상세는 `changelog/20261017.md`.
- aws: 자격증명을 aws-ro-cli 설정 파일(`~/.aws-ro-cli/config.yaml`)의 프로필에서만 읽는다 — `AWS_*`·`~/.aws`·SSO 표준 체인 제거, `config init`·`config profile list` 추가. 상세 내용은 `changelog/20261017.md` 참고.

## 2026-10-09
- aws: 저장소 초기 구현 — `go-integrations-sdk/pkg/aws`(조회 전용 클라이언트) 위에 얹은 AWS 조회 CLI. 상세 내용은 `changelog/20261009.md` 참고.
- cloudflare: 저장소 초기 구현 — `go-integrations-sdk/pkg/cloudflare` 위에 얹은 Cloudflare 조회 CLI. 상세 내용은 `changelog/20261009.md` 참고.

## 2026-07-22
- github: 워크플로우 실행(run)/job 재시도·취소·로그 조회 커맨드 신설 — `run rerun`/`run cancel`, `run job`을 독립 서브그룹으로 재구성(`job view`/`job list`/`job rerun`/`job log` 신설, 기존 `run job <id>`/`run jobs <id>`는 각각 `job view`/`job list`로 이동 — 파괴적 변경). SDK 의존성을 `pkg/github v0.5.0` → `v0.7.0`으로 갱신

## 2026-07-15
- github: `pr view`/`issue view`가 본문(body)을 반환하지 않던 버그 수정 — `list`와 공유하던 결과 구조체에 애초에 해당 필드가 없었음. `list`는 기존처럼 요약만 유지

## 2026-07-13
- github: `pr reopen`/`pr merge` 커맨드 신설 — "SDK가 대칭 맞추느라 안 만들었다"던 근거가 실제론 근거 없는 공백이었음을 SDK 쪽에서 추적 후 채움(v0.4.0). `pr merge`는 되돌릴 수 없어 이 저장소 최초로 확인 프롬프트(`cliutil.Confirm` 신설) 적용
- github: `workflow`/`run` 패키지 신설 — `workflow list`, `run list`/`view`/`jobs`/`job` 조회 전용 커맨드(`gh` CLI의 workflow/run 분리 관례를 따름)
- github: SDK(`pkg/github`) 의존성을 `v0.2.0` → `v0.4.0`으로 갱신
- github: git tag(`v*`) push 시 GitLab Package Registry에 바이너리를 올리는 `publish` CI 스테이지 추가 — `github-mcp`가 소스 체크아웃 없이 바이너리만 받아 쓸 수 있도록
- github: `repo.secrets` config 신설 — `repo create`/`update`가 GitHub Actions Secret을 `webhooks`/`protected_branches`처럼 선언적으로 적용(SDK `pkg/github v0.5.0`의 `ApplySecrets` 반영, `golang.org/x/crypto/nacl/box` 암호화). 값 비교가 불가능해 매번 덮어쓴다

## 2026-07-12
- github: 프로젝트 초기 세팅: `go.mod`, `cmd/main.go` + `internal/cli/root.go`(글로벌 플래그), `build.sh`, `.gitlab-ci.yml`, `.gitmessage.txt`, `config.yaml.example`
- github: 설정/출력 기반: `internal/config`(우선순위 병합), `internal/output`(human/json/yaml 포매터) 구현 및 테스트 추가. SDK(`pkg/github`) 태그 발행 전까지 로컬 `go.work` 오버레이로 개발
- github: `repo list`/`view`/`create` 커맨드 구현. `repo delete`는 항상 거부
- github: `issue list`/`view`/`create`/`update`/`close`/`reopen` 커맨드 구현
- github: `issue comment list`/`create`/`update` 서브커맨드 구현
- github: `internal/cli/cliutil` 신설 — `WriteResult`/`Meta`, override/optional 플래그 헬퍼, `RepoRef()`, `BodyFromEditor()`
- github: `pr list`/`view`/`create`/`update`/`close` 커맨드 구현(reopen 없음 — SDK 미제공)
- github: `pr comment list`/`create`/`update`, `pr review list`/`create` 서브커맨드 구현. 인라인 댓글 입력은 `--comment path:line:body` 반복 지정으로 확정
- github: `label list`/`view`/`create`/`update` 커맨드 구현. `label delete`는 항상 거부
- github: `webhook apply` 커맨드 구현 — config의 `repo.webhooks` 또는 `--url`로 지정한 단일 webhook을 선언적으로 등록
- github: AI 에이전트 모드 완성: `cliutil.ResolveAgentMode`/`PrintAgentError`/`ExitCode`, `root.go`의 `Execute()`가 이를 사용하도록 갱신
- github: `pr diff` 커맨드 구현 — `CommitFile.Patch`로 파일별 unified diff 조회. `file get` 커맨드 구현 — 저장소 파일 전체 내용 조회(`--ref`). 두 커맨드로 AI 코드리뷰 워크플로우(diff → 인라인 댓글) 완성
- github: `README.md` 작성 — 설치, 커맨드 전체 표, 사용 예시, 삭제 제약 안내, AI 에이전트 모드 코드리뷰 워크플로우. Phase 1~10 전부 완료
- github: SDK가 `pkg/github/v0.2.0`에서 `UpdateRepo`/`ApplyProtectedBranches` 추가. `repo update` 커맨드 신설, `repo.protected_branches` config 지원. `repo create`/`repo update`가 `applyExtras`(webhook + 브랜치 보호 재적용)를 공유하도록 리팩터링. `webhook apply` 독립 커맨드는 그대로 유지
