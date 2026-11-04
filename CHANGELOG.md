# CHANGELOG

## 2026-11-04
- github: main 머지 때 자동 태그 + garble 빌드본을 공개 저장소 `github-cli/vX.Y.Z` Release로 올리는 `release.yml` 신설, `ci.yml`의 태그 release 잡 삭제. 문자열 점검·일반↔garble 출력 대조 스크립트 포함. 상세는 `changelog/20261104.md`.
- aws: `release.yml` 추가 — main 머지 때 자동 태그 + garble 빌드본 공개 릴리스(`aws-cli/vX.Y.Z`), ci.yml release 잡 삭제. 상세 내용은 `changelog/20261104.md` 참고.
- aws: ## 2026-10-27 (2)
- aws: `secrets list [--prefix] [--limit]`·`secrets get <secret-id> [--key]` 추가 — Secrets Manager 시크릿 조회(값은 get만). 상세 내용은 `changelog/20261027.md` 참고.
- cloudflare: main 머지 때 자동 태그 + garble 빌드본 공개 릴리스(`release.yml`). 상세 내용은 `changelog/20261104.md` 참고. 문자열 점검(`check-strings.sh`)의 fail-open·값 노출·없는 파일 통과 수정.
- dooray: 릴리스 문자열 점검(`check-strings.sh`) 결함 수정: SIGPIPE로 키를 놓치던 fail-open 제거, 걸린 값 로그 노출 제거, 없는 파일 거부.
- dooray: 릴리스 자동화: `main` 머지 때 자동 태그 + 비공개 Release + garble 빌드본 공개 릴리스(`dooray-cli/vX.Y.Z`) — `.github/workflows/release.yml`. 상세는 `changelog/20261104.md`.
- ga4: 공개 릴리스 자동화 — main 머지 때 자동 태그 + garble 빌드본을 공개 저장소에 올린다. 상세 내용은 `changelog/20261104.md` 참고. 이어서 `check-strings.sh`의 fail-open(키 놓침)·값 노출을 고쳤다.
- git: 릴리스 자동화: main push 때 `release.yml`이 다음 버전 태그를 달고 비공개 Release와 garble 난독화 빌드본의 공개 Release(`PUBLIC_RELEASE_REPO`의 `git-cli/vX.Y.Z`)를 올린다. 올리기 전 문자열 점검·일반↔garble JSON 대조. `ci.yml`의 `release` 잡·태그 트리거 삭제. 문자열 점검이 키를 놓치거나 걸린 값을 로그에 남기던 결함, 없는 파일을 통과시키던 결함 수정. 상세: [changelog/20261104.md](changelog/20261104.md)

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
- ga4: 연결 프로필 — `--profile`·`GA4_CLI_PROFILE`·`default.profile`로 `profiles.<이름>`의 서비스 계정·속성을 고르고, `config profile list`로 이름·기본 여부를 본다. 상세 내용은 `changelog/20261017.md` 참고.

## 2026-10-09
- aws: 저장소 초기 구현 — `go-integrations-sdk/pkg/aws`(조회 전용 클라이언트) 위에 얹은 AWS 조회 CLI. 상세 내용은 `changelog/20261009.md` 참고.
- cloudflare: 저장소 초기 구현 — `go-integrations-sdk/pkg/cloudflare` 위에 얹은 Cloudflare 조회 CLI. 상세 내용은 `changelog/20261009.md` 참고.
- ga4: 저장소 초기 구현 — `go-integrations-sdk/pkg/ga4`(조회 전용 클라이언트) 위에 얹은 GA4 조회 CLI. 상세 내용은 `changelog/20261009.md` 참고.

## 2026-10-08
- dooray: `member search` 신설(일반 토큰, `--name`/`--email`/`--user-code`) — 이름으로 organizationMemberId를 찾아 DM 대상을 특정할 수 있게 함. `messenger channel members`에 이름·이메일 열 추가, `messenger channel list --with-names`로 direct 채널 상대 이름 표시. 상세는 `changelog/20261008.md`.

## 2026-09-09
- dooray: `pkg/dooray` 의존성을 `v0.3.0` → `v0.7.0`으로 갱신(`go.mod`/`go.sum`). 이 버전이 오래 방치돼 있던 탓에 원격 CI가 2026-08-22부터 계속 실패 중이었던 것을 발견해 함께 복구했다(GitLab 파이프라인 재확인, 통과). 상세 내용은 `changelog/20260909.md` 참고.

## 2026-09-08
- dooray: `drive` 커맨드 신설(`drive`/`drive file`/`drive folder`/`drive shared-link`, 16개) — 드라이브·파일 조회, 업로드·다운로드·버전갱신, 폴더 생성, 복사·이동, 공유링크 생성·조회·수정. 영구삭제·공유링크 삭제는 SDK 정책상 제공하지 않아 커맨드 자체를 두지 않았다.
- dooray: 이미 있는 파일을 다루는 명령(`file get/download/update/rename/copy/move`, `shared-link *`)은 `--project` 없이 file-id만으로 동작 — `wiki comment`와 동일하게 파일 메타 조회로 드라이브ID를 자동 해석한다.
- dooray: `dooray.fileHost` 설정 추가(선택) — 드라이브 파일 업로드/다운로드/버전갱신 전용 호스트를 오버라이드할 때만 필요.
- dooray: SDK(`go-integrations-sdk`)가 아직 실 토큰으로 검증되지 않아 이 CLI도 동일하게 미검증 상태. 상세 내용은 `changelog/20260908.md` 참고.

## 2026-08-03
- git: `--baseDir`를 `--path`로 개명하고, `repo add`/`repo remove`/`repo list`로 저장소 등록 목록(`~/.git-cli/repos.yaml`)을 관리하는 기능을 추가 — `--path` 없이 실행하면 등록된 저장소 전체가 기본 대상이 된다. 터미널 출력 헤더를 `>>> <repo>`에서 `📁 <경로> | ⎇ <브랜치>`로 변경, 브랜치 조회는 `.git/HEAD` 파일을 직접 읽는 방식으로 전환(에이전트 모드 JSON은 변경 없음). 상세: [changelog/20260803.md](changelog/20260803.md)

## 2026-08-02
- git: `build.sh`가 로컬 설치 단계에서 아키텍처뿐 아니라 OS까지 감지하도록 수정 — WSL/Linux에서 실행해도 실행 가능한 바이너리가 설치된다. PATH 안내 문구도 실제로 없을 때만 출력하도록 변경. 상세: [changelog/20260802.md](changelog/20260802.md)

## 2026-07-26
- dooray: 업무 생성·수정에 담당자·참조자·만기일·단계·태그·우선순위 플래그 추가
- dooray: 업무 목록 필터 전체 확장, `post children` 하위 업무 조회 추가
- dooray: `member project-list` 담당자 후보 조회와 `milestone` 단계 관리 명령 추가
- dooray: 첨부파일·템플릿·프로젝트 이동·상하위 관계 변경은 제외

## 2026-07-22
- github: 워크플로우 실행(run)/job 재시도·취소·로그 조회 커맨드 신설 — `run rerun`/`run cancel`, `run job`을 독립 서브그룹으로 재구성(`job view`/`job list`/`job rerun`/`job log` 신설, 기존 `run job <id>`/`run jobs <id>`는 각각 `job view`/`job list`로 이동 — 파괴적 변경). SDK 의존성을 `pkg/github v0.5.0` → `v0.7.0`으로 갱신

## 2026-07-16
- dooray: `workflow list` 커맨드 신설 — `post workflow --workflow-id`에 넘길 ID를 조회할 방법이 없던 공백을 메웠다(SDK `pkg/dooray v0.3.0`의 `ListWorkflows` 반영)
- dooray: `README.md`에 "별칭과 실제ID" 절 추가 — GitLab/GitHub 브랜치명이 Dooray 별칭 기준으로 만들어져 별칭→실제ID 변환이 필요하다는 배경 기록

## 2026-07-15
- github: `pr view`/`issue view`가 본문(body)을 반환하지 않던 버그 수정 — `list`와 공유하던 결과 구조체에 애초에 해당 필드가 없었음. `list`는 기존처럼 요약만 유지

## 2026-07-13
- github: `pr reopen`/`pr merge` 커맨드 신설 — "SDK가 대칭 맞추느라 안 만들었다"던 근거가 실제론 근거 없는 공백이었음을 SDK 쪽에서 추적 후 채움(v0.4.0). `pr merge`는 되돌릴 수 없어 이 저장소 최초로 확인 프롬프트(`cliutil.Confirm` 신설) 적용
- github: `workflow`/`run` 패키지 신설 — `workflow list`, `run list`/`view`/`jobs`/`job` 조회 전용 커맨드(`gh` CLI의 workflow/run 분리 관례를 따름)
- github: SDK(`pkg/github`) 의존성을 `v0.2.0` → `v0.4.0`으로 갱신
- github: git tag(`v*`) push 시 GitLab Package Registry에 바이너리를 올리는 `publish` CI 스테이지 추가 — `github-mcp`가 소스 체크아웃 없이 바이너리만 받아 쓸 수 있도록
- github: `repo.secrets` config 신설 — `repo create`/`update`가 GitHub Actions Secret을 `webhooks`/`protected_branches`처럼 선언적으로 적용(SDK `pkg/github v0.5.0`의 `ApplySecrets` 반영, `golang.org/x/crypto/nacl/box` 암호화). 값 비교가 불가능해 매번 덮어쓴다
- dooray: GitLab CI에 `publish` 스테이지 추가 — 태그 push 시 GitLab Package Registry에 바이너리를 발행해 `dooray-mcp`가 소스 체크아웃 없이 받아 쓸 수 있게 함(`go-github-cli`에 먼저 적용한 패턴과 동일)
- git: 프로젝트명을 `mgit` → `git-cli`로 변경하고, `config.yaml` 그룹 순회 방식을 `--baseDir` 자동 탐색으로 전환, Cobra 기반 구조로 재작성. 보호 브랜치(main/master/develop) 대상 강제/삭제 push 차단 가드 추가, 이후 `reset --hard`/`clean -f`/`branch -D` 같은 위험한 로컬 명령까지 차단 범위 확장. `go-mcp-server`의 `git-mcp` 연동을 위해 `gitlab-cli`/`dooray-cli`와 동일한 `--agent`/`--json` 모드 추가. GitLab CI를 신설(build+publish) — 태그 push 시 GitLab Package Registry에 바이너리를 발행해 `git-mcp`가 소스 없이 받아 쓸 수 있게 함. 상세: [changelog/20260713.md](changelog/20260713.md)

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

## 2026-07-09
- dooray: `internal/dooray`를 제거하고 외부 SDK(`go-integrations-sdk/pkg/dooray`)로 전환
- dooray: SDK 삭제 미제공 정책에 따라 `post comment delete`/`wiki delete`/`wiki comment delete` 커맨드 제거
- dooray: `.gitlab-ci.yml` 신규 작성 (private module 인증 포함)

## 2026-07-08
- dooray: `--project`/`project get`이 프로젝트 code뿐 아니라 실제 project id도 받도록 수정 (`dooray.FindProject`)
- dooray: 메신저 `send`/`dm` 응답의 `result.id`가 JSON 숫자로 오는 경우 파싱 실패하던 버그 수정 (`flexID`)

## 2026-07-04
- dooray: Cobra + AI 에이전트 모드(`--agent`)로 전면 전환, 기존 4개 명령을 `post create`/`post update`/`wiki create`/`wiki update`로 재편
- dooray: 프로젝트/태그/업무/댓글/위키/메신저/회원/조직 신규 도메인 추가 (Admin API 지원 포함)
- dooray: 프로젝트·위키 조회용 임시 TTL 캐시 신설 (`internal/cache`, `--refresh`, `cache clear`)

## 2026-06-29
- dooray: `wiki-post` 커맨드: MD 파일로 두레이 위키 페이지 등록
- dooray: `wiki-put` 커맨드: MD 파일로 두레이 위키 페이지 수정
- dooray: 업무·위키 등록/수정 후 URL 링크 출력 (`config.yaml`에 `dooray.web` 설정 시)
- dooray: 레지스트리(`~/.config/dooray-cli/registry.json`): 등록 정보 저장, `put`/`wiki-put` 시 `--id` 자동 조회
- dooray: `-r` 플래그 및 `config.yaml dooray.registry` 로 레지스트리 위치 지정 가능
- dooray: 설정 파일 탐색에서 `./config.yaml` 제거 — `-c 플래그` → `~/.config/dooray-cli/config.yaml` 순으로 단순화
- dooray: 위키 페이지 생성 시 `parentPageId` 누락으로 인한 400 오류 수정 — `--parent` 생략 시 위키 홈 페이지 ID 자동 조회

## 2026-06-25
- dooray: `build.sh`: darwin arm64/amd64 동시 빌드, 현재 arch에 맞는 바이너리를 `/usr/local/bin/`에 설치 (sudo)
- dooray: `task.go`: 프로젝트 목록 API 엔드포인트 수정 (`/project/v1/projects?member=me`)
- dooray: `cmd/main.go`: `--id`에 Dooray post ID(15자 이상) 직접 지정 지원

## 2026-06-24
- dooray: 프로젝트 초기 구성
- dooray: `post` 커맨드: MD 파일로 두레이 업무 등록
- dooray: `put` 커맨드: MD 파일로 두레이 업무 수정
