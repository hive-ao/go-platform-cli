# go-gitlab-cli 설계 문서

> **허용 목록(2026-11-04)**: 되돌릴 수 없는 명령은 기본으로 막고, 사람이 `~/.config/hive-cli/allow.yaml`(모든 CLI 공용, `pkg/guard`)의 `gitlab-cli` 목록에 명령 경로를 넣었을 때만 연다. 이 문서의 「항상 거부」 설명은 그 전 기록이다 — 지금은 `project delete`·`group delete`·`label delete`·`mr delete`가 「기본 막힘 — 허용 목록에 있으면 확인 뒤 실행」이고, `mr merge`·`reset-estimate`·`reset-spend`·`pipeline schedule update --unset-var`도 허용 목록에 있어야 실행한다. 규칙은 저장소 루트 [docs/design.md](../../../docs/design.md) 「허용 목록」.

## 개요

`go-gitlab-cli`는 GitLab REST API v4를 기반으로 터미널에서 프로젝트(레포) 생성, MR(Merge Request), 이슈, 라벨, 댓글을 관리하는 CLI 도구다. 사람이 직접 사용하는 대화형 모드와 AI 에이전트(n8n, Claude Code 등)가 자동화 워크플로우에서 호출하는 비대화형 모드를 모두 지원한다.

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈명(레포) | `go-gitlab-cli` |
| 설치 바이너리명 | `gitlab-cli` |
| 언어 | Go |
| GitLab API | REST API v4 |
| 설정 파일 | `~/.gitlab-cli/config.yaml` |
| 지원 GitLab | Self-hosted 전용, v18.10.3 기준 검증 |
| 출력 형식 | human-readable(기본), JSON(`--json`), YAML(`--yaml`) |

## 운영 환경·제약

- 전역 설치형 CLI 도구다. `build.sh`가 arm64/amd64를 모두 빌드해 `dist/`에 저장하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/gitlab-cli`로 자동 복사한다. 서버에 배포되지 않는다.
- `build.sh`는 설치 직후 `~/.gitlab-cli/config.yaml`이 없고 대화형 터미널(`[ -t 0 ]`)이면 GitLab 호스트·토큰만 물어 최소 설정 파일을 생성한다. 비대화형(CI 등)이면 건너뛴다.
- CI는 GitHub Actions(`.github/workflows/ci.yml`)다. `push`/`pull_request`마다 `go vet`·`go test`·`go build`를 돌고, 태그(`v*`) push 시에는 darwin arm64/amd64 바이너리를 GitHub Release로 발행한다(`gitlab-cli-darwin-arm64`·`gitlab-cli-darwin-amd64`). 로컬은 `gh auth login` 자격증명으로 충분하다.
- 설정 파일 경로는 Go 공통 지침의 기본값(`~/.config/<앱명>/config.yaml`)이 아닌 `~/.gitlab-cli/config.yaml`을 명시적으로 사용한다(사용자 요청에 따른 예외).
- GitLab.com(SaaS)은 지원 대상이 아니다. Self-hosted 인스턴스만 대상으로 하므로 `host`는 사용자가 매번 설정해야 하는 필수값이다.
- 대상 GitLab 버전은 v18.10.3 기준으로 검증한다. GitLab API Go 클라이언트 라이브러리 버전 선택 시 이 버전과의 호환성을 우선 확인한다.

## 컴포넌트 역할과 현재 상태

| 컴포넌트 | 역할 | 상태 |
|---|---|---|
| `cmd/main` | 진입점. `internal/cli.Execute()` 호출만 담당 | 완료 |
| `internal/cli/root` | 루트 커맨드, 글로벌 플래그 파싱 | 부분 완료 (플래그·`--help`만, `config.Load()` 연결은 서브커맨드 붙는 Phase 3+에서) |
| `internal/cli/project` | GitLab 프로젝트 조회/생성/수정(그룹 이동 포함)/삭제(거부) 커맨드 | 완료 |
| `internal/cli/group` | GitLab 그룹 조회/생성/수정/삭제(거부) 커맨드 | 완료 |
| `internal/cli/mr` | MR 조회/생성/수정/종료/재오픈/승인/병합/삭제/diff 커맨드 | 완료 |
| `internal/cli/pipeline` | 파이프라인 조회/재시도/취소, job 조회/재시도/취소/로그 커맨드 | 완료 (트리거만 없음 — SDK 자체가 미제공) |
| `internal/cli/issue` | 이슈 조회/생성/수정/종료/재오픈, `issue comment` 조회/생성/수정 커맨드 | 완료 (delete 없음 — SDK 미제공). 순수 로직 함수 단위 테스트 포함 |
| `internal/cli/label` | 라벨(프로젝트/그룹) 조회/생성/수정 커맨드 | 완료 (delete는 항상 거부). 순수 로직 함수 단위 테스트 포함 |
| `internal/cli/comment` | MR 댓글 조회/생성/수정 커맨드 | 완료 (delete 없음 — SDK 삭제 미제공) |
| `internal/cli/discussion` | MR 인라인 코드리뷰 댓글 목록/게시/해결 커맨드 | 완료 (delete 없음 — SDK 삭제 미제공) |
| `internal/cli/file` | 저장소 파일 전체 내용 조회 커맨드 | 완료 |
| `internal/cli/cliutil` | project/mr/comment가 공유하는 플래그 헬퍼, `--project` 해석, 확인 프롬프트, 에이전트 모드 JSON 래핑·exit code | 완료 |
| `internal/config` | config.yaml 로드 + 우선순위 병합(Flag > Env > config.yaml) | 완료 |
| `internal/output` | human/json/yaml 출력 포매터 | 완료 (포맷터만, 도메인별 `Tabler` 구현체는 Phase 3+) |

## 디렉토리 구조

Go 공통 지침의 "전역 설치형" 패턴을 따른다. `cmd/`는 진입점만 두고, Cobra 커맨드 트리(플래그 파싱 + GitLab API 호출·`internal/output` 위임)는 `internal/cli/`에 둔다 — `cmd/`에 비즈니스 로직을 두지 않는다는 Go 공통 지침 원칙에 따른 것이다.

`internal/api`(GitLab HTTP 클라이언트 + Project/Group/MR/User/Comment/Discussion/File API 래퍼)는 2026-07-09부로 외부 SDK `github.com/hive-ao/go-integrations-sdk/pkg/gitlab`(`api` 별칭으로 import)로 전환했다. 함수 시그니처는 이관 전과 동일하다(SDK가 이 저장소의 `internal/api` 코드를 그대로 이관해 만들어졌기 때문). 단 두 가지가 달라졌다: (1) SDK는 삭제 기능을 제공하지 않는 정책이라 `DeleteComment`/`DeleteDiscussion`이 없고, 이를 호출하던 `comment delete`/`discussion delete` 커맨드는 완전히 제거했다(스텁 아님). (2) SDK의 `ResolveUserID`/`resolveGroupID`(그룹 ID 조회)는 `CreateMergeRequest`/`CreateProject` 등 복합 함수 내부에서만 호출되고 별도로 노출되지 않아, 이 저장소가 캐시 결과를 가로챌 지점이 없어졌다 — 그 결과 `internal/cache`(호스트 스코프 ID 캐시)도 함께 제거했다. 자세한 배경은 "비자명한 설계 결정" 참고.

```
go-gitlab-cli/
├── cmd/
│   └── main.go               진입점. internal/cli.Execute() 호출만
├── internal/
│   ├── cli/
│   │   ├── root.go           루트 커맨드, 글로벌 플래그
│   │   ├── cliutil/
│   │   │   ├── flag.go       override/optional 플래그 헬퍼 (project/mr/comment 공유)
│   │   │   ├── project.go    ProjectPath() — --project 플래그/GITLAB_CLI_PROJECT 해석
│   │   │   ├── confirm.go    Confirm() — y/N 확인 프롬프트 (mr/comment의 파괴적 작업에서 공유)
│   │   │   ├── agent.go      WriteResult() — 에이전트 모드 JSON 성공 래핑, Meta(페이지네이션)
│   │   │   ├── error.go      PrintAgentError()/ExitCode()/FormatError() — JSON 오류 래핑 + exit code 분류 + 401/403 안내 문구 삽입(2026-07-26)
│   │   │   └── detect.go     ResolveAgentMode() — RunE 진입 전 에이전트 모드 사전 판별
│   │   ├── project/
│   │   │   ├── project.go    project 서브커맨드 진입점
│   │   │   ├── list.go       project list
│   │   │   ├── view.go       project view
│   │   │   ├── create.go     project create
│   │   │   ├── update.go     project update (--group으로 그룹 이동)
│   │   │   ├── delete.go     project delete (항상 거부)
│   │   │   ├── ci.go         project ci view/update — CI/CD 설정(ci_pipeline_variables_minimum_override_role 등), 자체 구조체로 projects/:id 호출
│   │   │   ├── trigger.go    project trigger list/create — 토큰 마스킹, --out 0600 파일
│   │   │   └── variable.go   project variable list/set/protect — 값 비출력
│   │   │   │   └── protected_tag.go  project protected-tag list/add
│   │   ├── civar/            project/group/instance 변수 공통: 값 없는 결과, 전체 페이지 조회, Protected 바꾸기
│   │   ├── instance/         instance variable list/protect
│   │   ├── group/
│   │   │   ├── group.go      group 서브커맨드 진입점
│   │   │   ├── list.go       group list
│   │   │   ├── create.go     group create
│   │   │   ├── update.go     group update
│   │   │   └── delete.go     group delete (항상 거부)
│   │   ├── mr/
│   │   │   ├── mr.go
│   │   │   ├── list.go
│   │   │   ├── view.go
│   │   │   ├── diff.go       mr diff — MR 변경 코드 조회
│   │   │   ├── create.go
│   │   │   ├── update.go
│   │   │   ├── state.go      mr close / mr reopen / mr delete
│   │   │   ├── approve.go    mr approve
│   │   │   └── merge.go      mr merge (되돌릴 수 없음, 확인 프롬프트)
│   │   │   (mr time/mr events는 아래 timetrack/resourceevents 공유 패키지를 마운트)
│   │   ├── pipeline/
│   │   │   ├── pipeline.go   pipeline 서브커맨드 진입점, 결과 타입(jobTraceResult 포함)
│   │   │   ├── list.go       pipeline list
│   │   │   ├── view.go       pipeline view
│   │   │   ├── create.go     pipeline create — inputs(--input·--input-json)가 있을 때만 call 헬퍼로 `inputs` 객체를 직접 보냄(go-gitlab에 필드 없음)
│   │   │   ├── retry.go      pipeline retry — 파이프라인 내 실패/취소 job 전체 재시도
│   │   │   ├── cancel.go     pipeline cancel — 파이프라인 내 실행 중 job 전체 취소
│   │   │   ├── job.go        pipeline job — job 서브그룹 진입점(view/list/retry/cancel/play/trace)
│   │   │   ├── job_view.go   pipeline job view — job 단건 조회
│   │   │   ├── job_list.go   pipeline job list — 파이프라인 내 job 목록
│   │   │   ├── job_retry.go  pipeline job retry — job 재시도
│   │   │   ├── job_cancel.go pipeline job cancel — job 취소
│   │   │   ├── job_play.go   pipeline job play — manual job(when: manual) 실행
│   │   │   ├── job_trace.go  pipeline job trace — job 로그(trace) 조회, 원문 텍스트 출력
│   │   │   ├── schedule.go      pipeline schedule — 서브그룹 진입점, KEY=VALUE 파서·create 검증
│   │   │   ├── schedule_api.go  스케줄 요청·응답 구조체(inputs 포함)와 client.NewRequest 호출 — go-gitlab에 inputs가 없어 자체 구조체
│   │   │   └── schedule_cmds.go list/view/create/update/run 커맨드와 결과 타입
│   │   ├── issue/              (delete 없음 — SDK 미제공)
│   │   │   ├── issue.go        issue 서브커맨드 진입점, issueResult/issueListResult
│   │   │   ├── list.go
│   │   │   ├── view.go
│   │   │   ├── create.go
│   │   │   ├── update.go
│   │   │   ├── state.go        issue close / issue reopen
│   │   │   ├── comment.go      issue comment 부모 커맨드 + commentResult
│   │   │   ├── comment_list.go
│   │   │   ├── comment_create.go
│   │   │   └── comment_update.go
│   │   │   (issue time/issue events도 timetrack/resourceevents 공유 패키지를 마운트)
│   │   ├── milestone/           (신규, 2026-07-26; delete 없음 — SDK 미제공, update --state close로 닫기)
│   │   │   ├── milestone.go     milestone 서브커맨드 진입점, milestoneResult/milestoneListResult
│   │   │   ├── list.go
│   │   │   ├── view.go
│   │   │   ├── create.go
│   │   │   └── update.go
│   │   ├── search/              (신규, 2026-07-26)
│   │   │   ├── search.go        search 서브커맨드 진입점, scopedInput() 공유 헬퍼(--project/--group)
│   │   │   ├── issues.go        search issues
│   │   │   ├── mrs.go           search mrs
│   │   │   ├── commits.go       search commits (전역 검색 미지원, --project/--group 필수)
│   │   │   └── projects.go      search projects
│   │   ├── timetrack/            (신규, 2026-07-26 — mr/issue 공유 패키지)
│   │   │   └── timetrack.go      NewCommand(entity, idLabel)로 mr.go/issue.go에서 각각 마운트.
│   │   │                         get/estimate/reset-estimate/spend/reset-spend 서브커맨드
│   │   ├── resourceevents/       (신규, 2026-07-26 — mr/issue 공유 패키지)
│   │   │   └── resourceevents.go NewCommand(Fetchers, idLabel)로 mr.go/issue.go에서 각각 마운트.
│   │   │                         --type label|state|milestone 라벨/상태/마일스톤 변경 이력(read-only)
│   │   ├── commit/               (신규, 2026-07-26)
│   │   │   ├── commit.go         commit 서브커맨드 진입점, commitResult/commitListResult, newClient() 공유
│   │   │   ├── list.go
│   │   │   ├── view.go
│   │   │   ├── compare.go        commit compare — 두 ref 비교(커밋·diff)
│   │   │   ├── comment.go        commit comment list/create (--path/--line 지정 시 인라인)
│   │   │   └── status.go         commit status list/set (외부 CI 연동용)
│   │   ├── release/              (신규, 2026-07-26; delete 없음 — SDK 미제공)
│   │   │   ├── release.go        release 서브커맨드 진입점, releaseResult/releaseListResult
│   │   │   ├── list.go
│   │   │   ├── view.go
│   │   │   ├── create.go         create는 tag가 없으면 --ref 기준 자동 생성(부작용, README 참고)
│   │   │   └── update.go
│   │   ├── label/              (delete는 항상 거부)
│   │   │   ├── label.go        label 서브커맨드 진입점, scope/labelResult/labelListResult
│   │   │   ├── list.go
│   │   │   ├── view.go
│   │   │   ├── create.go
│   │   │   ├── update.go
│   │   │   └── delete.go       항상 거부 (project delete와 동일 패턴)
│   │   ├── comment/           (delete 없음 — SDK 삭제 미제공)
│   │   │   ├── comment.go
│   │   │   ├── list.go
│   │   │   ├── create.go
│   │   │   └── update.go
│   │   ├── discussion/
│   │   │   ├── discussion.go  discussion 서브커맨드 진입점
│   │   │   ├── list.go        discussion list — 인라인 댓글 목록 + 해결 여부
│   │   │   ├── create.go      discussion create — 인라인 코드리뷰 댓글 게시
│   │   │   └── resolve.go     discussion resolve — 인라인 댓글 해결 처리 (delete 없음 — SDK 삭제 미제공)
│   │   └── file/
│   │       ├── file.go        file 서브커맨드 진입점
│   │       ├── get.go         file get — 저장소 파일 전체 내용 조회
│   │       └── tree.go        file tree — 디렉토리/파일 목록 조회 (신규, 2026-07-26)
│   ├── config/
│   │   ├── config.go         config 구조체, 로드/저장
│   │   └── resolve.go        우선순위 병합 로직
│   └── output/
│       ├── formatter.go      human / json / yaml 출력
│       └── table.go          테이블 렌더러
├── docs/
│   └── design.md
├── changelog/
├── dist/                     빌드 산출물 (커밋 금지)
├── config.yaml.example
├── go.mod
├── go.sum
├── build.sh
├── build.bat
├── README.md
└── CHANGELOG.md
```

## 설정 (`~/.gitlab-cli/config.yaml`)

3단계 우선순위로 병합한다.

```
CLI 플래그 옵션 > 환경변수 > config.yaml
```

프로젝트별 개별 설정(레포마다 다른 host/token/mr 기본값 등)은 두지 않는다. 실행 시점에 `--project`(또는 현재 git 리모트)로 대상 프로젝트를 지정하는 방식만 지원한다. MR 관련 기본값(대상 브랜치, 담당자, 라벨 등)도 config에 두지 않고 매 실행 시 플래그로만 지정한다.

### config.yaml 전체 스키마

```yaml
# ~/.gitlab-cli/config.yaml

# 기본 연결 설정
default:
  host: "https://gitlab.example.com"   # GitLab 인스턴스 URL
  token: "glpat-xxxxxxxxxxxx"          # Personal Access Token
  timeout: 30                          # HTTP 요청 타임아웃(초)

# 출력 설정
output:
  format: "human"                      # human | json | yaml
  color: true
  pager: true
  date_format: "2006-01-02 15:04"      # Go time format

# 프로젝트 생성·수정 시 사용할 기본값 (host는 default에 이미 있으므로 제외)
project:
  default_group: "my-org"              # 프로젝트 생성 시 기본으로 사용할 그룹(namespace)
  visibility: "private"                # private | internal | public
  default_branch: "main"
  initialize_with_readme: true

  settings:                            # GitLab Project API(EditProject) 수준 설정 — 단일 프로젝트에만 적용
    wiki: false
    issues: false
    merge_requests: true
    remove_source_branch_after_merge: true
    merge_method: "ff"                 # merge | rebase_merge | ff
    approvals_before_merge: 1          # MR 병합 전 최소 승인 수 (GitLab Premium 이상)
    only_allow_merge_if_pipeline_succeeds: false
    only_allow_merge_if_all_discussions_resolved: false

  protected_branches:                  # 브랜치 보호 규칙 (생략 가능, idempotent 재적용)
    - name: main
      push: no_one                     # no_one | developer | maintainer | owner
      merge: maintainer
      allow_force_push: false

  webhooks:                            # webhook 등록 (생략 가능, URL 기준 중복 스킵)
    - url: "https://example.com/webhook"
      ssl_verify: true
      events:
        push: true
        merge_requests: true

  variables:                            # CI/CD 변수 (생략 가능, 기존 값과 다를 때만 갱신)
    - key: "SDK_DEPLOY_TOKEN"
      value: "xxxx"
      masked: true

# AI 에이전트 모드 설정 — enabled 외 다른 옵션 없음(아래 "비자명한 설계 결정" 참고)
agent:
  enabled: false
```

`project` 섹션의 값은 `project create` 실행 시 기본값으로 채워지고, 플래그로 언제든 덮어쓸 수 있다. `project update`는 기본적으로 명시한 플래그만 반영하지만(생략한 플래그는 GitLab의 기존 값 유지), `--apply-config`를 주면 `create`와 동일하게 이 섹션의 값을 기본값으로 사용한다.

### 연결 프로필

`default.profile`(선택된 프로필 이름) + `profiles.<이름>.host`·`token` 형식이며 go-cloudflare-cli와 같다. 선택 순서는 `--profile` → `GITLAB_CLI_PROFILE` → `default.profile` → `"default"`이고, `--host`·`--token`·`GITLAB_CLI_HOST`·`GITLAB_CLI_TOKEN`이 선택된 프로필의 값을 덮는다. `profiles`가 없고 `default.host`·`default.token`만 있는 파일은 프로필 `default`로 읽는다. `config.Load()`는 선택된 프로필의 host·token을 `cfg.Default.Host`·`cfg.Default.Token`에 채우므로 호출부는 바뀌지 않는다. 설정 파일에 없는 프로필(`"default"` 제외)을 고르면 `config.ProfileError` → exit 5. `gitlab-cli config profile list`는 이름·host·기본 여부만 출력한다(토큰 금지).

### 환경변수 매핑

| 환경변수 | 설명 | config.yaml 대응 |
|---|---|---|
| `GITLAB_CLI_PROFILE` | 사용할 연결 프로필 이름 | `default.profile` |
| `GITLAB_CLI_HOST` | GitLab 호스트 URL (선택된 프로필의 host를 덮음) | `profiles.<이름>.host` / `default.host` |
| `GITLAB_CLI_TOKEN` | Personal Access Token (선택된 프로필의 token을 덮음) | `profiles.<이름>.token` / `default.token` |
| `GITLAB_CLI_PROJECT` | 대상 프로젝트 경로(`org/repo`) | 실행 시 프로젝트 선택(저장값 아님) |
| `GITLAB_CLI_OUTPUT` | 출력 형식 | `output.format` |
| `GITLAB_CLI_AGENT_MODE` | AI 에이전트 모드 활성화 | `agent.enabled` |

## 컴포넌트 간 데이터 흐름

```
[CLI Layer]  internal/cli/project, internal/cli/mr, internal/cli/issue, internal/cli/comment
      │  (파싱된 플래그 구조체)
      ▼
[Config Resolver]  internal/config/resolve.go
  우선순위: Flag > Env(GITLAB_CLI_*) > config.yaml
      │
      ▼
[API Client]  github.com/hive-ao/go-integrations-sdk/pkg/gitlab (외부 SDK, `api` 별칭)
  - HTTP 클라이언트(타임아웃, retry 2회)
  - PRIVATE-TOKEN 헤더 자동 주입
  - Rate limit 핸들링
      │
      ├── pkg/gitlab/project.go        GitLab Project API 래퍼
      ├── pkg/gitlab/mr.go             GitLab MR API 래퍼
      ├── pkg/gitlab/issue.go          GitLab Issue API 래퍼
      ├── pkg/gitlab/issue_comment.go  GitLab Issue Note API 래퍼
      ├── pkg/gitlab/label.go          GitLab Label API 래퍼 (프로젝트/그룹)
      └── pkg/gitlab/comment.go        GitLab MR Note API 래퍼
      │
      ▼
[Output Formatter]  internal/output/formatter.go
  human / json / yaml 분기 출력
```

## 커맨드 개요 (외부 인터페이스)

### 글로벌 플래그

```
--config string       설정 파일 경로 (기본값: ~/.gitlab-cli/config.yaml)
--profile string      연결 프로필 이름 (GITLAB_CLI_PROFILE → default.profile → default)
--host string         GitLab 호스트 URL (선택된 프로필 오버라이드)
--token string        Personal Access Token (config 오버라이드)
--project string      프로젝트 경로 (org/repo 형식, mr/comment 커맨드에서 사용)
--json / --yaml        출력 형식 지정
--no-color             컬러 출력 비활성화
--agent                AI 에이전트 모드 (프롬프트 없음, JSON 출력)
--debug                HTTP 요청/응답 디버그 출력
```

`--debug`는 루트 `PersistentPreRunE`에서 `http.DefaultTransport`를 감싸(`cliutil.EnableHTTPDebug`) 모든 GitLab 요청의 메서드·URL·상태 코드와 응답 본문을 stderr에 `[debug]` 줄로 찍는다. SDK `api.NewClient`가 기본 트랜스포트를 쓰므로 커맨드별 호출부는 바꾸지 않는다. 헤더는 찍지 않고, `private_token`·`job_token`·`access_token` 쿼리와 요청에 실린 토큰 값은 URL·본문 어디에 나와도 `[REDACTED]`로 가린다. JSON 응답은 `token`·`*_token` 문자열 칸과, `/variables` 경로의 `value` 및 `key`·`variable_type`을 함께 가진 객체의 `value`도 가린다. `/variables`·`/triggers`·`/pipeline_schedules` 응답을 JSON으로 풀지 못하면 본문 대신 바이트 수만 찍는다. 찍는 글만 바뀌고 명령이 받는 본문은 그대로다. stdout(결과·`--agent` 봉투)에는 섞이지 않는다.

설정 파일 탐색 순서: `--config` 플래그 → 기본값 `~/.gitlab-cli/config.yaml`. (`go-gitlab-clone`도 서브커맨드마다 `--config=<path>` 플래그로 경로를 오버라이드할 수 있다 — 동일 패턴을 따른다.)

### project

- `project list [group]` — 그룹(하위 그룹 포함, 기본값)의 프로젝트 목록 조회. `group` 인수를 생략하면 config의 `project.default_group`을 사용한다.
- `project view <group/project>` — 프로젝트 상세 조회.
- `project create` — GitLab 프로젝트(레포) 생성. `--group`, `--visibility`, `--default-branch`, `--wiki`, `--issues`, `--merge-requests`, `--merge-method`, `--approvals-before-merge`, `--remove-source-branch-after-merge` 등으로 config의 `project` 기본값을 덮어쓸 수 있다. 생성 직후 config의 `project.protected_branches`/`project.webhooks`/`project.variables`가 있으면 함께 적용한다(아래 참고).
- `project update` — 기존 프로젝트 설정 변경. 동일한 플래그 세트를 참조하되 기본적으로는 명시한 플래그만 GitLab에 전송하고 생략한 플래그는 기존 값을 유지한다. `--apply-config`를 주면 `project create`처럼 config의 `visibility`/`default_branch`/`settings.*`를 기본값으로 사용하고(개별 플래그로 그 값을 다시 덮어쓸 수 있음), `--group`(그룹 이동 대상)·`--readme`(생성 시 초기화)처럼 생성 전용이거나 이동처럼 부수효과가 큰 플래그는 `--apply-config`의 영향을 받지 않는다 — 이미 생성된 프로젝트에 config의 초기 설정을 다시 적용하고 싶을 때 쓰는 옵트인 플래그다. `project create`와 마찬가지로 `protected_branches`/`webhooks`/`variables`는 `--apply-config` 여부와 무관하게 매번 재적용해 config와의 drift를 교정한다. `--group`을 주면 GitLab의 `TransferProject` API로 프로젝트를 다른 그룹으로 이동한 뒤, 나머지 플래그로 설정을 이어서 변경한다(별도의 `project move` 커맨드를 만들지 않고 `update`에 통합). `default_branch`로 지정할 브랜치가 저장소에 실제로 없으면(예: 아직 `main`을 push하지 않은 프로젝트) GitLab의 `EditProject`가 요청 전체를 거부하므로, `UpdateProject` 호출 전에 `BranchExists`로 존재를 확인해 없으면 stderr에 경고만 출력하고 `default_branch` 필드만 제외한 채(다른 필드는 그대로) 나머지 설정을 계속 적용한다.
- **`protected_branches`/`webhooks`/`variables`는 config로만 설정한다(플래그 없음)** — `project.protected_branches`(브랜치 보호 규칙 목록)·`project.webhooks`(webhook 목록)는 `go-gitlab-clone`과 동일한 스키마다. `project.variables`(CI/CD 변수 목록, 2026-07-13 신설)는 `Key`로 매칭해 기존 값과 `Value`/`Protected`/`Masked`/`VariableType`이 모두 같으면 건너뛴다. 브랜치 보호는 기존 설정과 다를 때만 해제 후 재설정(idempotent), webhook은 URL 기준으로 이미 있으면 스킵한다(업데이트는 지원 안 함).
- `approval_rule`(MR 승인 규칙)과 CI/CD 변수는 여전히 범위 밖이다 — 여러 프로젝트를 일괄 온보딩하는 `go-gitlab-clone`의 `setup` 영역이며, 필요해지면 별도로 추가한다.
- `project ci view|update <group/project>` — CI/CD 설정 조회·수정. `ci_pipeline_variables_minimum_override_role`(`no_one_allowed|developer|maintainer|owner`, 값 검증)·`restrict_user_defined_variables`·`ci_config_path`·`build_timeout`·`ci_default_git_depth`를 다루며 준 플래그만 보낸다. `project update`의 `--apply-config`가 섞이지 않게 분리했고, go-gitlab v0.108.0에 override role 필드가 없어 `projects/:id`를 자체 구조체로 읽고 쓴다.
- `project trigger list|create <group/project>` — 트리거 토큰 조회·생성. 출력의 토큰은 뒤 4자리만 보인다. `create --out <파일>`은 토큰을 0600으로 쓰고(기존 파일은 API 호출 전에 거부) 출력에서 뺀다. 에이전트 모드에서 `--out`이 없으면 호출 전에 오류 — 토큰이 AI 대화에 남지 않게 한다. 수정·삭제는 없다.
- `project variable list|set <group/project>` — CI 변수 조회·등록. `set`은 같은 KEY·`environment_scope`를 Get해 있으면 Update·없으면(404) Create한다(SDK `ApplyVariables`가 scope·raw를 받지 않아 go-gitlab을 직접 호출). `--value`·`--value-file`(`-`=stdin, 끝 개행 하나 제거) 중 정확히 하나. 출력·`list`에 값을 싣지 않는다. `delete`는 마스킹 값을 되살릴 근거가 없어 만들지 않았다.
- `project|group variable list|protect`, `instance variable list|protect` — 목록은 끝 페이지까지 읽고 값을 싣지 않는다. `protect`는 목록에서 KEY를 찾아 `protected`만 보낸다(`--off`면 false). 같은 KEY가 여러 scope에 있으면 `--environment-scope` 없이는 바꾸지 않는다. 그룹 수정은 `filter[environment_scope]` 쿼리를 붙인다(go-gitlab 그룹 옵션에 Filter가 없고, 없으면 GitLab이 아무 것이나 고친다). 응답의 scope·종류·Masked·Raw·값이 앞과 다르면 칸 이름만 알리고 오류로 끝낸다. 되돌릴 수 있어 guard·확인 프롬프트가 없다.
- `project protected-tag list|add` — `add`는 `--create-level`(no_one|developer|maintainer)이 필수다. 같은 이름·같은 권한이면 요청 없이 그대로, 다르거나 사용자·그룹 지정이 섞여 있으면 오류. 해제 명령은 만들지 않는다.
- `pipeline schedule list|view|create|update|run` — `--project`로 대상 지정. `--input KEY=VALUE`는 스케줄 inputs(`[{name,value}]`), `--var`는 스케줄 변수(create는 스케줄 생성 뒤 변수를 추가, update는 있으면 수정·없으면 생성). inputs가 go-gitlab에 없어 자체 구조체로 호출한다. `run`은 확인 프롬프트(`--yes`·`--agent`로 skip). `update --unset-var KEY`(여러 번)는 스케줄 변수를 떼는 `DELETE …/variables/:key` — 리소스가 아니라 설정 한 항목이라 삭제 정책의 예외이며 `--var`로 다시 붙일 수 있다(없는 키·`--var`와 겹친 키는 호출 전 오류). 스케줄·input 삭제와 소유권 가져오기는 제공하지 않는다.
- `project delete <group/project>` — **항상 거부한다.** `--help`에는 나오지만 `RunE`가 GitLab API를 호출하지 않고 바로 에러를 반환한다. 저장소·이슈·위키·CI 설정이 통째로 사라지는 되돌릴 수 없는 작업이라, `mr`/`comment`의 삭제(확인 프롬프트로 완화 가능한 수준)와 달리 이 CLI에서는 지원하지 않기로 결정했다. 프로젝트 삭제는 GitLab 웹 UI(Settings > General > Advanced)에서 직접 하도록 안내한다.

### group

- `group list` — 접근 가능한 그룹 목록 조회 (`--search`로 그룹명 검색).
- `group create <name>` — 그룹(또는 `--parent` 지정 시 하위 그룹) 생성.
- `group update <group>` — 그룹명·경로·visibility·설명 변경 (지정한 플래그만 반영).
- `group delete <group>` — **항상 거부한다.** `project delete`와 동일한 이유(그룹에 속한 모든 프로젝트·하위 그룹이 함께 사라지는 되돌릴 수 없는 작업)로 커맨드는 존재하되 GitLab API를 호출하지 않고 바로 에러를 반환한다.

### mr

- `mr list` / `mr view` / `mr create` / `mr update` / `mr close`
- `mr delete <iid>` — **항상 거부한다.** `--help`에는 나오지만 `RunE`가 GitLab API를 호출하지 않고 바로 에러를 반환하며, 대신 `mr close`를 쓰라고 안내한다. `project delete`/`group delete`와 동일한 패턴이다 — MR 삭제는 되돌릴 수 없지만 `close`로 사실상 같은 목적(더 이상 병합 대상이 아님을 표시)을 되돌릴 수 있게 달성할 수 있어서, 굳이 비가역적인 삭제를 남겨둘 이유가 없다고 판단했다.
- `mr reopen <iid>` — 닫힌 MR을 다시 연다. `issue reopen`과 동일하게 되돌릴 수 있는 상태 전환이라 확인 프롬프트가 없다.
- `mr approve <iid>` — MR을 승인한다(`--sha`로 승인 대상 커밋 고정 가능). 파괴적이지 않은 긍정적 액션이라 확인 프롬프트가 없다.
- `mr merge <iid>` — MR을 병합한다. `--squash`/`--remove-source-branch`/`--merge-commit-message`/`--squash-commit-message`/`--sha`/`--when-pipeline-succeeds`를 지원한다. **되돌릴 수 없는 작업**이라 `mr close`와 마찬가지로 `--yes` 없으면 확인 프롬프트, `--agent`면 자동 skip.
- `mr list`는 두 가지 범위를 지원한다. `--project`(또는 `GITLAB_CLI_PROJECT`)가 있으면 단일 프로젝트, 없으면 `--group`(또는 config의 `project.default_group`)으로 **그룹 전체**(하위 그룹 포함) MR을 조회한다 — `go-gitlab.ListGroupMergeRequests` 사용. 둘 다 없으면 에러.
- 목록/단일 조회 결과에는 `PROJECT` 필드(예: `frefins/my-service`)가 항상 포함된다. `gitlab.MergeRequest.References.Full`(`group/project!42` 형식)에서 IID를 잘라내 얻는다 — 그룹 전체 조회 시 어느 프로젝트의 MR인지 구분하기 위해 필요하고, 단일 프로젝트 조회에서도 동일한 필드를 재사용해 코드를 하나로 유지한다.
- `mr diff <iid>` — MR 변경 파일·diff 조회. human 모드는 unified diff 텍스트, JSON/에이전트 모드는 `diff_refs`(sha 3개) + `changes` 배열 구조화 출력. `diff_refs`는 `discussion create`의 인라인 댓글 위치 계산에 필요한 값이며, 에이전트가 자동으로 활용한다.
- 대상 브랜치·담당자·라벨 등은 config 기본값 없이 매번 플래그로 전달한다.
- `mr create`/`mr update`의 `--assignee`/`--reviewer`(2026-07-26)는 쉼표 구분 `StringSlice`로 다중 지정을 받아 SDK의 `Assignees`/`Reviewers []string`에 그대로 전달한다. `--milestone-id`는 정수 ID.
- `mr time <sub>`/`mr events <iid>`(2026-07-26) — `internal/cli/timetrack`/`internal/cli/resourceevents` 공유 패키지를 마운트한 것. 아래 "비자명한 설계 결정" 참고.

### pipeline

- `pipeline list` — 프로젝트 파이프라인 목록 조회(`--status`/`--ref`/`--sha`/`--source`/`--order-by`/`--sort` 필터).
- `pipeline view <id>` — 파이프라인 단건 상세(status/duration/web URL 등).
- `pipeline retry <id>` — 파이프라인 내 실패/취소된 job을 모두 재시도(`RetryPipelineBuild`).
- `pipeline cancel <id>` — 파이프라인 내 실행 중인 job을 모두 취소(`CancelPipelineBuild`).
- `pipeline job` — job 관련 서브그룹(2026-07-22 신설, 아래 참고).
  - `job view <job-id>` — job 단건 상세 조회.
  - `job list <pipeline-id>` — 파이프라인 내 job 목록 조회(스테이지별 확인용).
  - `job retry <job-id>` — job 하나 재시도(`RetryJob`).
  - `job cancel <job-id>` — job 하나 취소(`CancelJob`).
  - `job trace <job-id>` — job 로그(trace) 원문 조회(`GetJobTrace`). human 모드에서 로그 내용만 그대로 출력한다 — `file get`의 `fileResult.String()` 패턴과 동일.
- 트리거(`CreatePipeline`)만 여전히 없다 — SDK(`pkg/gitlab/pipeline.go`)가 감싸지 않는다.
- `mr`과 달리 그룹 전체 조회를 지원하지 않는다 — GitLab 파이프라인 API 자체가 프로젝트 스코프로만 존재한다.
- 재시도·취소는 확인 프롬프트(`--yes`)가 없다 — 재시도로 취소를, 취소로 실행 중이던 재시도를 서로 되돌릴 수 있어 `mr merge`류의 비가역적 위험이 없다고 판단했다(SDK `pkg/gitlab` 세션에서 이미 확인된 판단을 그대로 따름, 2026-07-22).

### issue

- `issue list` / `issue view` / `issue create` / `issue update` / `issue close` / `issue reopen` — `mr`과 동일한 구조(단일 프로젝트/그룹 전체 조회 분기, `pflag.Changed()` 기반 optional 업데이트).
- `issue close`/`issue reopen`은 둘 다 되돌릴 수 있는 상태 전환이라 확인 프롬프트가 없다(`mr close`와 동일 기준). **`issue delete`는 없다** — SDK가 `DeleteIssue` 자체를 제공하지 않아 `mr delete`처럼 "존재하되 거부"하는 스텁도 만들지 않았다.
- `issue create`/`issue update`의 담당자(`--assignee`)는 MR과 달리 **복수 지정이 가능**하다(`[]string`, GitLab 이슈는 다중 담당자를 기본 지원). `issue update`는 `--assignee` 플래그가 지정된 경우에만 전체를 교체한다(라벨의 추가/제거 방식과 달리, 담당자 목록은 통째로 교체).
- `issue comment list/create/update <issue-iid>` — 이슈 댓글 조회/생성/수정. `comment` 패키지(MR 전용)를 확장하지 않고 `issue` 패키지 안의 중첩 서브커맨드로 별도 구현했다(아래 "비자명한 설계 결정" 참고). `--body` 생략 시 `$EDITOR` 실행, 에이전트 모드에서는 `--body` 필수 — `comment create`/`update`와 동일한 규칙.
- `issue time <sub>`/`issue events <iid>`(2026-07-26) — `mr`과 동일하게 `internal/cli/timetrack`/`internal/cli/resourceevents` 공유 패키지를 마운트한 것.

### milestone (2026-07-26)

- `milestone list` / `view <id>` / `create` / `update <id>` — 프로젝트 스코프 전용(그룹 마일스톤은 미지원). `update --state close`로 닫고 `--state activate`로 재오픈한다. **delete는 없다** — SDK가 제공하지 않아, `issue`처럼 스텁도 만들지 않았다.

### search (2026-07-26)

- `search issues <query>` / `search mrs <query>` / `search commits <query>` / `search projects <query>` — `--project`(단일 프로젝트) 우선, 없으면 `--group`(그룹 전체), 둘 다 없으면 전역 검색. **`search commits`만 예외**로 GitLab API 자체가 전역 커밋 검색을 지원하지 않아 `--project`/`--group` 중 하나가 필수다(없으면 에러).

### commit (2026-07-26)

- `commit list` / `view <sha>` / `compare <from> <to>` — 목록·상세·두 ref 비교(커밋·diff).
- `commit comment list/create <sha>` — `--path`/`--line`/`--line-type`을 지정하면 diff의 특정 줄에 인라인 댓글, 생략하면 일반 댓글.
- `commit status list/set <sha>` — `set`은 외부 CI/봇이 커밋에 빌드 결과를 보고하는 용도(`--state`가 필수). 같은 `name`/`context`로 다시 호출하면 기존 상태를 덮어쓴다.

### release (2026-07-26)

- `release list` / `view <tag>` / `create <tag>` / `update <tag>` — **delete는 없다.** `create`는 `tag`가 저장소에 없으면 `--ref`(생략 시 기본 브랜치) 기준으로 **태그를 자동 생성**하는 부작용이 있다(GitLab API 자체 동작, SDK `CreateReleaseInput` doc comment에 명시). 이미 있는 태그를 지정하면 이 부작용이 없다.

### label

GitLab 라벨(이름·색상·설명·priority) 자체를 프로젝트/그룹 스코프로 조회·생성·수정한다 — 이슈/MR에 기존 라벨을 붙이는 것(`--label`/`--unlabel`)과는 다른 리소스다.

- `label list` / `label view <name>` / `label create` / `label update <name>` — 5개 서브커맨드 모두 `--project` 또는 `--group` 중 **정확히 하나**를 요구한다(`internal/cli/label/label.go`의 `resolveScope()`). `mr`/`issue`의 `list`만 project/group을 분기하는 것과 달리, 라벨은 GitLab이 두 스코프 모두에서 생성 가능한 리소스라 모든 서브커맨드가 이 분기를 갖는다. `--project`(또는 `GITLAB_CLI_PROJECT`)가 없으면 `--group`(또는 config의 `project.default_group`)으로 대체하고, 둘 다 없으면 에러.
- `label create` — `--name`/`--color`(둘 다 필수)/`--description`/`--priority`.
- `label update <name>` — `--new-name`/`--color`/`--description`/`--priority` (지정한 것만 변경, `pflag.Changed()` 기반).
- `label delete <name>` — **항상 거부한다.** `project delete`와 동일한 패턴 — 라벨을 삭제하면 그 라벨이 붙어 있던 모든 이슈/MR에서 연결이 되돌릴 수 없이 사라지는 작업이라 의도적으로 막았다(사용자 확인). SDK도 `DeleteLabel`/`DeleteGroupLabel`을 감싸지 않아, `RunE`가 GitLab API를 호출하기 전에 무조건 에러를 반환한다.
- `xanzy/go-gitlab`의 `Label`(프로젝트)과 `GroupLabel`(그룹, `type GroupLabel Label`로 정의됨)은 필드가 동일해 `labelResult` 하나로 통일하고, `newLabelResultFromProject`/`newLabelResultFromGroup` 두 컨버터만 둔다.

### comment

- `comment list` / `comment create` / `comment update` — delete는 제공하지 않는다(SDK 삭제 미제공 정책, 아래 "삭제 관련 커맨드의 위험도" 참고).

### discussion

- `discussion list <iid>` — MR의 인라인 코드리뷰 댓글 목록을 조회한다. 시스템 노트(자동 생성)는 제외하고 사람이 작성한 댓글만 반환한다. 각 항목에 discussion ID, 파일, 줄, 해결 여부(`✓`/`✗`/`-`), 작성자, 본문 요약이 포함된다.
- `discussion create <iid>` — MR diff의 특정 파일·줄에 인라인 코드리뷰 댓글을 게시한다. `--file`(필수), `--line`(필수), `--body`(필수), `--old-file`(파일명 변경 시), `--old-line`(삭제 줄 지정 시) 플래그를 받는다. `diff_refs`(base_sha/head_sha/start_sha)는 MR을 내부에서 한 번 더 조회해 자동으로 채운다.
- `discussion resolve <iid> <discussion-id>` — 인라인 댓글을 해결(resolve) 처리한다. `--unresolve` 플래그로 해결을 취소할 수 있다. delete는 제공하지 않는다(SDK 삭제 미제공 정책).

### file

- `file get <path>` — 저장소의 특정 파일 전체 내용을 조회한다. `--ref`(브랜치명·태그·커밋 SHA)로 기준 커밋을 지정하며, 생략 시 프로젝트 기본 브랜치를 사용한다. `mr diff`의 `diff_refs.head_sha`를 `--ref`에 넘기면 MR의 변경 후 전체 파일을 볼 수 있다.
- `file tree`(2026-07-26) — 저장소 디렉토리/파일 목록 조회. `--path`(하위 디렉토리, 생략 시 루트)/`--ref`/`--recursive`(전체 재귀).

### 삭제 관련 커맨드의 위험도

| 커맨드 | 되돌릴 수 있는가 | 확인 프롬프트 | 위험 범위 |
|---|---|---|---|
| `mr close`/`mr reopen` | 가능 (서로 되돌릴 수 있음) | 없음 | 상태 변경일 뿐, 삭제 아님 |
| `mr approve` | 해당 없음(승인 취소 API 자체를 SDK가 미제공) | 없음 | 파괴적이지 않은 긍정적 액션 |
| `mr merge` | **불가능** — GitLab에 병합 취소 API가 없음 | **있음** (`--yes`로 skip) | `mr close`류보다 위험도가 높은 유일한 MR 커맨드. 파이프라인/job은 조회만 가능해 이 표에 해당 없음 |
| `issue close`/`issue reopen` | 가능 (서로 되돌릴 수 있음) | 없음 | 상태 변경일 뿐, 삭제 아님 |
| `discussion resolve`/`--unresolve` | 가능 | 없음 | 상태 토글일 뿐, 삭제 아님 |
| `mr delete` | — | 해당 없음 | **커맨드 자체가 항상 거부** — 대신 `mr close`를 안내 |
| `project delete` | — | 해당 없음 | **커맨드 자체가 항상 거부** (저장소 전체) |
| `group delete` | — | 해당 없음 | **커맨드 자체가 항상 거부** (그룹 내 전체 프로젝트·하위 그룹) |
| `label delete` | — | 해당 없음 | **커맨드 자체가 항상 거부** (그 라벨이 붙은 모든 이슈/MR 연결이 사라짐). SDK도 삭제 함수를 제공하지 않음 |

`--agent` 모드는 확인 프롬프트를 자동으로 생략한다(`cfg.Agent.Enabled` 체크, `--yes` 불필요). `mr delete`/`project delete`/`group delete`는 에이전트 모드 여부와 무관하게 항상 거부되며 플래그로 바꿀 수 없다.

`comment delete`/`discussion delete`는 2026-07-09부로 커맨드 자체를 완전히 제거했다(과거에는 확인 프롬프트가 있는 되돌릴 수 없는 삭제 커맨드로 존재했음). GitLab API 자체는 이 삭제를 지원하지만, `internal/api`를 대체한 외부 SDK(`go-integrations-sdk/pkg/gitlab`)가 삭제 기능을 정책적으로 제공하지 않아 컴파일이 깨지는 상황에서, "API가 없어 항상 거부"하는 위 표의 스텁 패턴과는 성격이 달라(이쪽은 API 자체는 있음) 스텁으로 남기지 않고 커맨드를 지우기로 결정했다. 자세한 배경은 아래 "비자명한 설계 결정" 참고.

## AI 에이전트 모드

### 활성화 우선순위

1. `--agent` 플래그
2. `GITLAB_CLI_AGENT_MODE=true` 환경변수
3. `config.yaml`의 `agent.enabled: true`

### 일반 모드 대비 동작 차이

| 항목 | 일반 모드 | 에이전트 모드 |
|---|---|---|
| 출력 형식 | `output.format`(human/json/yaml) 또는 `--json`/`--yaml` | JSON 고정 (`output.format` 무시) |
| 확인 프롬프트 | 표시됨 | 자동 skip |
| 오류 메시지 | 컬러 텍스트 | `{"error": "...", "code": 422}` |
| `$EDITOR` 실행 | 가능 | 비활성화(`--body` 필수) |

### Exit Code

```
0   성공
1   일반 오류
2   인증 오류 (401)
3   권한 없음 (403)
4   리소스 없음 (404)
5   입력 오류 (422, 존재하지 않는 프로필 지정)
6   네트워크/타임아웃 오류
```

### JSON 출력 구조

성공 시:
```json
{
  "status": "success",
  "data": { },
  "meta": { "total": 42, "page": 1, "per_page": 20 }
}
```

오류 시:
```json
{
  "status": "error",
  "error": { "code": 404, "message": "MR !99 not found in project my-org/backend" }
}
```

`error.code`는 GitLab API가 응답한 HTTP 상태 코드를 그대로 담는다(`*gitlab.ErrorResponse`에서 추출). GitLab API까지 가지 못한 자체 검증 오류(예: `--project` 미지정)는 코드를 알 수 없으므로 `1`로 채운다.

## 현재 구현 한계

- 프로젝트별 개별 설정(레포마다 다른 토큰 등)이 필요해지는 경우 현재 스키마로는 지원하지 않는다.
- MR 승인 규칙(`approval_rule`)은 범위 밖이다(`protected_branches`/`webhooks`/`variables`는 `project create`/`update`에서 지원함).
- **토큰 발급 커맨드는 없다** — GitLab 토큰 스코프 체계(쓰기를 넣으면 삭제까지 딸려 오는 `api`/`read_api` 이분법)가 SDK의 "위험 기능 제외" 원칙과 근본적으로 안 맞아 SDK 단계에서 제외됐다(`go-integrations-sdk/docs/design.md` "비자명한 설계 결정", 2026-07-26 참고). 토큰은 사람이 GitLab 웹 UI에서 직접 발급한다 — 절차는 위 "Personal Access Token 발급" 참고.
- **토큰 스코프 안내는 README뿐 아니라 에러 메시지 자체에도 넣는다(2026-07-26)**: 처음엔 README에만 절차를 문서화했으나, 사용자가 "문서에 남기는 것도 좋지만 프로그램상에서 알 수 있어야 한다"고 지적했다 — 사람이든 AI든 401/403을 만났을 때 매번 README를 찾아 읽게 하지 말고 에러 자체가 해결책을 담아야 한다는 취지다. 처음엔 안내 문구를 `cliutil`에 직접 뒀는데, 사용자가 "SDK에서 나오게 하면 CLI·MCP 모두에 자동으로 나오는 것 아니냐"고 재차 지적해 "필요한 스코프가 뭔지"는 GitLab API 지식이지 CLI 고유 지식이 아니라는 데 동의하고 `pkg/gitlab.ExplainAPIError()`로 옮겼다(`go-integrations-sdk`의 design.md 참고). `cliutil.FormatError()`는 이제 그 결과에 "토큰을 `~/.gitlab-cli/config.yaml`의 어디에 넣는지"라는 이 CLI만 아는 마지막 한 줄(`tokenLocationHint`)만 얹는다. human 모드(`root.go`의 `fmt.Fprintln`)와 `--agent` 모드(`PrintAgentError`) 양쪽 다 이 함수를 거치도록 통일했다. `gitlab-mcp`는 이 메시지를 그대로 MCP 툴 에러로 전달하므로(`pkg/climcp.AgentError.Error()`), MCP 쪽 코드 변경 없이 AI 에이전트도 같은 안내를 받는다.
- `--assignee`/`--group`으로 지정하는 username·그룹 경로 → ID 조회는 더 이상 로컬 캐시되지 않는다(과거 `internal/cache`가 담당했으나 제거함). `mr create`/`update`/`list --group`, `project create` 등을 매번 실행할 때마다 API 호출이 1회씩 추가된다 — 자세한 배경은 아래 "비자명한 설계 결정" 참고.

## 비자명한 설계 결정

- **`go-gitlab-clone`은 구조를 그대로 가져오지 않음**: 같은 워크스페이스의 `go-gitlab-clone`(`/Volumes/Develop/workspace/devtools/go-gitlab-clone`)은 여러 프로젝트를 일괄 clone/setup/조회하는 멀티 프로젝트 관리 도구로 목적이 다르다. 이 프로젝트는 참고용으로만 확인하고 커맨드 구조·config 스키마는 별도로 설계한다. 다만 동일한 GitLab 인스턴스(v18.10.3)를 대상으로 검증된 GitLab API Go 클라이언트 라이브러리 버전은 참고한다.
- **프로젝트별 설정을 두지 않음**: 초기 설계(참고안)에는 `projects:` 리스트로 레포별 host/token/MR 기본값을 오버라이드하는 구조가 있었으나, 사용성 단순화를 위해 제거했다. 모든 실행은 `default` 연결 설정 + 매 실행 시 플래그로 처리한다.
- **`project` 섹션에 host를 넣지 않음**: `default.host`와 중복되므로 프로젝트 생성/수정 기본값 섹션에서는 제외했다.
- **설정 파일 경로가 Go 공통 지침과 다름**: 일반 규칙은 `~/.config/<앱명>/config.yaml`이지만, 이 프로젝트는 `~/.gitlab-cli/config.yaml`을 사용하기로 명시적으로 결정했다.
- **환경변수 접두사를 `GITLAB_CLI_`로 통일**: 설치 바이너리명(`gitlab-cli`)과 일치시켜 혼동을 줄인다.
- **`project.settings`는 EditProject 수준 필드만 포함**: `go-gitlab-clone`의 `setup.gitlab.settings`와 동일한 필드(wiki, issues, merge_requests, merge_method, approvals_before_merge 등)를 그대로 참고했다.
- **`protected_branches`/`webhooks`는 뒤늦게 범위에 포함시킴**: 처음에는 여러 프로젝트 일괄 적용을 전제로 한 `go-gitlab-clone`의 `setup` 영역이라 보고 제외했으나, 사용자가 실제로 그 설정을 그대로 쓰고 싶다고 요청해 포함시켰다. `pkg/gitlab`(SDK)의 `protected_branch.go`/`webhook.go`는 `go-gitlab-clone`의 `step5.go`/`step3.go` 로직(idempotent 재적용, URL 기준 webhook 중복 스킵)을 그대로 이식했다. `approval_rule`(승인 규칙)은 요청받지 않아 계속 범위 밖으로 남겨뒀다.
- **CI/CD 변수(`variables`)를 뒤늦게 추가한 이유(2026-07-13)**: `sk.choi/go-github-cli` 프로젝트를 GitLab에 처음 push했을 때 CI/CD 변수(`SDK_DEPLOY_TOKEN_*`)가 없어 파이프라인이 실패한 것을 계기로, `protected_branches`/`webhooks`와 동일한 선언적 적용 패턴을 CI/CD 변수에도 확장했다(사용자 확인). SDK의 `ApplyVariables`(`pkg/gitlab/variable.go`, `pkg/gitlab/v0.8.0`)를 그대로 호출한다.
- **config 타입(`internal/config.ProtectedBranch`/`Webhook`/`Variable`)과 API 타입(SDK의 `ProtectedBranchInput`/`WebhookInput`/`VariableInput`)을 분리**: `internal/config`가 SDK에 의존하지 않는 기존 레이어링(다른 `XxxInput` 타입들과 동일)을 유지하기 위해, 필드가 1:1로 겹쳐도 두 패키지에 각각 정의하고 `internal/cli/project/project.go`의 `applyExtras()`에서 변환한다.

- **환경변수는 viper의 자동 변환 대신 명시적 매핑을 사용**: viper의 `AutomaticEnv`는 키의 `.`을 `_`로 바꿔 `GITLAB_CLI_DEFAULT_HOST`처럼 매핑하지만, design.md가 정의한 실제 환경변수명은 `GITLAB_CLI_HOST`(플랫)이다. 이 불일치 때문에 `internal/config/resolve.go`의 `bindEnv()`에서 `viper.BindEnv(key, envName)`으로 키마다 직접 매핑한다.
- **`--json`/`--yaml`은 `viper.BindPFlag`로 연결하지 않음**: `output.format` 하나의 설정 키에 대응하는 플래그가 없고 불리언 플래그 2개이므로, `Load()`가 config를 구성한 뒤 `applyOutputFlags()`에서 수동으로 덮어쓴다.
- **`project create`와 `project update`의 플래그 병합 방식이 다름**: `create`는 config의 `project` 기본값을 베이스로 플래그가 있으면 덮어쓰는 `overrideXxx()` 헬퍼를 쓴다(항상 구체적인 값 전송). `update`는 기본적으로 명시적으로 지정한 플래그만 GitLab에 전송해야 기존 값을 보존할 수 있으므로 `pflag.Changed()`로 판별해 `*string`/`*bool`/`*int` 포인터를 만드는 `optionalXxx()` 헬퍼를 쓴다. 두 커맨드는 `registerCommonFlags()`로 플래그 정의만 공유한다.
- **`project update --apply-config`는 opt-in 플래그로만 반영**: `applyExtras`(protected_branches/webhooks/variables)처럼 매 `update` 호출마다 자동으로 config를 강제하는 방식도 고려했으나, 그러면 `--group`으로 그룹만 이동하려는 호출에서도 wiki/issues/merge_method 등이 의도치 않게 config 값으로 리셋되는 부작용이 있다. 그래서 `--apply-config` 플래그를 명시할 때만 `configSettingsInput()`(`internal/cli/project/update.go`)이 `create`와 동일한 `overrideXxx()` 베이스 값을 사용해 `UpdateProjectInput`을 구성한다. `Visibility`/`DefaultBranch`/`MergeMethod`는 플래그·config가 모두 비어 있으면 빈 문자열을 GitLab에 보내지 않도록 `nilIfEmpty()`로 nil 처리한다(빈 문자열은 GitLab API가 거부하거나 필드를 의도치 않게 지울 수 있음).
- **`project update`의 `default_branch`는 존재하지 않으면 경고 후 건너뜀(전체 실패 대신)**: `--apply-config`로 아직 `main`을 push하지 않은 프로젝트에 config의 `default_branch: main`을 반영하려다 GitLab이 `EditProject` 요청 전체를 400으로 거부하는 사례(`Could not change HEAD: branch 'main' does not exist`)가 나왔다. 하나의 PUT 요청에 모든 필드를 함께 보내는 GitLab API 특성상 `default_branch`가 잘못되면 `visibility`/`settings.*`는 물론 뒤이은 `applyExtras`(protected_branches/webhooks/variables)까지 아예 실행되지 않는 문제였다. `internal/cli/project/update.go`의 `skipMissingDefaultBranch()`가 `UpdateProject` 호출 전에 SDK의 `BranchExists()`로 존재를 먼저 확인해, 없으면 stderr 경고만 남기고 `UpdateProjectInput.DefaultBranch`를 nil로 되돌려 나머지 필드는 정상적으로 적용되게 했다.
- **그룹은 GitLab 그룹 경로 → namespace ID로 변환 후 사용**: `CreateProjectOptions.NamespaceID`는 정수 ID만 받으므로, `internal/api/project.go`의 `resolveGroupID()`가 `Groups.GetGroup(groupPath, nil)`로 그룹을 조회해 ID를 얻는다.
- **wiki/issues/merge_requests는 GitLab의 `*AccessControlValue` 필드를 사용**: go-gitlab v0.108.0에서 `WikiEnabled`/`IssuesEnabled`/`MergeRequestsEnabled`(bool)는 deprecated이고 `WikiAccessLevel`/`IssuesAccessLevel`/`MergeRequestsAccessLevel`(`AccessControlValue`)이 대체한다. config의 bool 값은 `EnabledAccessControl`/`DisabledAccessControl`로 변환해 전달한다.
- **go-gitlab 포인터 헬퍼는 `gitlab.Ptr[T]`만 사용**: `gitlab.String`/`Bool`/`Int`/`Visibility`/`MergeMethod` 등 타입별 헬퍼는 v0.108.0에서 deprecated이므로 제네릭 `gitlab.Ptr()`로 통일한다.
- **루트 커맨드에 `SilenceUsage`/`SilenceErrors` 설정**: 기본값(false)이면 `RunE`가 에러를 반환할 때마다 Cobra가 전체 Usage를 함께 출력하고, `cmd/main.go`가 에러를 다시 출력해 두 번 찍힌다. 런타임 에러(예: GitLab API 실패)에는 Usage가 필요 없고 에러도 한 번만 보여야 하므로 루트 커맨드에서 둘 다 켠다.
- **`mr update`의 라벨은 전체 교체가 아니라 추가/제거**: `--label`(추가)/`--unlabel`(제거) 플래그가 go-gitlab의 `AddLabels`/`RemoveLabels`에 대응한다. `project`의 `settings`처럼 전체 값을 통째로 바꾸는 방식(`Labels` 필드로 교체)은 라벨처럼 "지금 있는 값을 모르고 지정"하는 경우가 많은 필드에는 위험해서 채택하지 않았다.
- **assignee는 username → user ID로 변환 후 사용**: go-gitlab의 MR 생성/수정/목록 옵션은 담당자를 정수 ID로만 받는다(`AssigneeID`). CLI 사용자는 username으로 입력하므로 `internal/api/user.go`의 `ResolveUserID()`가 `Users.ListUsers(Username: ...)`로 조회해 ID를 얻는다.
- **username/그룹 경로 → ID 조회 캐시는 2026-07-09 제거함 (과거 기록)**: 원래는 `internal/cache`(`GetUser`/`SetUser`/`GetGroup`/`SetGroup`)가 `~/.gitlab-cli/cache.json`에 host-scoped로 TTL 24시간 캐시해, `--assignee`를 쓰는 `mr` 커맨드나 `--group`을 쓰는 `project create`가 매번 내던 API 호출 1회를 줄였다. `internal/api`를 외부 SDK(`go-integrations-sdk/pkg/gitlab`)로 전환하면서 이 캐시가 더 이상 성립하지 않게 됐다: SDK의 `ResolveUserID`는 `CreateMergeRequestInput.Assignee` 같은 문자열 필드를 받는 `CreateMergeRequest`/`CreateProject` 등 복합 함수 **내부에서만** 호출되고, `resolveGroupID`는 아예 비공개(unexported)라 이 저장소가 캐시로 가로챌 지점이 없다. SDK를 우회해 직접 xanzy/go-gitlab을 호출하며 캐시를 유지하는 방안도 검토했으나, SDK 이관 취지(중복 로직 제거)와 반대 방향이라 캐시 제거를 택했다(사용자 확인). CLI는 보통 1회성 실행이라 매 실행마다 API 호출 1회가 추가되는 비용은 감수할 만하다고 판단했다.
- **파괴적 작업(`mr close`)은 기본적으로 확인 프롬프트를 띄움**: `--yes`가 없으면 `cliutil.Confirm()`이 stdin에서 y/N을 읽는다. `--agent`(또는 `agent.enabled`)일 때는 `cfg.Agent.Enabled` 체크로 프롬프트를 자동 skip한다 — design.md의 에이전트 모드 표(확인 프롬프트: 자동 skip)와 일치. `comment delete`/`discussion delete`도 과거엔 동일한 방식으로 확인 프롬프트를 띄웠으나 커맨드 자체를 제거해(아래 SDK 전환 기록 참고) 더 이상 해당하지 않는다.
- **`agent.output_format`/`suppress_prompts`/`exit_on_error`를 제거함**: 초기 설계(참고안)에는 이 세 필드가 있었으나, 실제로는 코드 어디에서도 값을 읽지 않는 죽은 필드였다. `output_format`은 `cfg.Output.Format`에 대입되긴 했지만 `cliutil.WriteResult`/`PrintAgentError`가 에이전트 모드에서 그 값을 아예 참조하지 않고 무조건 JSON을 인코딩해 실질적으로 무의미했고, `suppress_prompts`는 실제 프롬프트 스킵 로직이 `cfg.Agent.Enabled`만 검사해 독립 제어가 불가능했으며, `exit_on_error`는 참조하는 코드가 전혀 없었다. 사용자가 `config.yaml`을 보고 "이 옵션 바꾸면 동작이 달라지나?"라고 물었을 때 아니라고 답할 수밖에 없는 필드는 혼란만 준다고 판단해 전부 제거했다. `Agent`는 이제 `Enabled` 하나뿐이다.
- **`comment create`/`update`의 `$EDITOR` 실행도 에이전트 모드에서 비활성화**: `--body` 없이 에이전트 모드로 실행하면 에디터를 열지 않고 즉시 에러를 반환한다(`--body` 필수). 비대화형 자동화 환경에서 에디터가 열리면 멈춰버리기 때문이다.
- **`internal/cli/cliutil` 신설**: `project` 패키지에 있던 override/optional 플래그 헬퍼가 `mr`/`comment`에서도 그대로 필요해져 공용 패키지로 옮겼다. 확인 프롬프트(`Confirm`)도 `mr`과 `comment`가 중복 구현했다가 동일하게 이동했다. `cmd/`와 이름이 겹치지 않도록 `internal/cli/` 아래에 두어 project/mr/comment가 순환 참조 없이 가져다 쓸 수 있게 했다(루트 `cli` 패키지를 참조하면 순환 참조가 생긴다).
- **댓글 목록의 시스템 노트 필터링은 클라이언트 사이드**: go-gitlab v0.108.0의 `ListMergeRequestNotesOptions`에는 시스템 노트를 서버에서 걸러주는 파라미터가 없어, `internal/api/comment.go`의 `ListComments()`가 응답을 받은 뒤 `Note.System`으로 직접 필터링한다.
- **`internal/cli/root.go`의 `Execute()`는 `error`가 아니라 exit code(`int`)를 반환**: 에이전트 모드 여부에 따라 에러를 JSON/plain text 중 어느 형식으로 찍을지 결정해야 하는데, 그 판단과 출력을 `cmd/main.go`가 아니라 `cli` 패키지 안에서 끝내는 편이 `cliutil` 의존을 한 곳에 모을 수 있어 낫다고 판단했다. `cmd/main.go`는 결국 `os.Exit(cli.Execute())` 한 줄만 남는다.
- **에이전트 모드는 RunE 진입 전에 한 번 더 가볍게 판별**(`cliutil.ResolveAgentMode`): 에러 발생 시 어떤 포맷으로 출력할지 결정하려면 에이전트 모드 여부를 알아야 하는데, 실패한 커맨드의 `RunE`가 이미 로드한 `cfg`는 에러 경로에서 항상 살아있다고 보장할 수 없다(예: `config.Load()` 자체가 실패한 경우). 그래서 `--agent`/`--config`/`--profile`/`--host`/`--token` 5개 전역 플래그만 다루는 별도 `pflag.FlagSet`으로 `config.Load()`를 한 번 더 호출해 미리 판별해둔다. 비용은 작은 YAML 파일 재읽기 정도라 무시할 만하다.
- **`WriteResult()`로 성공 출력 경로를 통일**: 모든 커맨드의 마지막 줄이 `output.Write(...)` 대신 `cliutil.WriteResult(w, cfg, data, meta)`를 호출하도록 통일했다. 에이전트 모드면 `{"status":"success","data":...,"meta":...}`로 감싸 JSON으로, 아니면 기존처럼 `cfg.Output.Format`을 따른다. `meta`는 목록 커맨드(`mr list`, `comment list`)에서만 `*gitlab.Response`의 페이지네이션 정보로 채우고, 단일 결과 커맨드는 `nil`을 넘긴다.
- **`build.sh`가 `~/.local/bin`까지 자동 복사**: Go 공통 지침의 "전역 설치형" 기본 템플릿은 `dist/`에 두 아키텍처를 빌드만 하고 설치 명령을 안내(echo)만 하는데, 사용자 요청으로 `uname -m`으로 현재 아키텍처를 감지해 해당 바이너리를 자동 `cp`하도록 변경했다. 처음에는 `/usr/local/bin`을 대상으로 했으나 이 디렉터리가 `root:wheel` 소유라 매번 `sudo`가 필요해, 사용자 소유 디렉터리인 `~/.local/bin`(이미 `PATH`에 등록되어 있었음)으로 바꿨다. 참고 프로젝트(`go-gitlab-clone`, `go-devopsman`)의 "프로젝트 로컬형" 패턴처럼 현재 아치만 골라 자동 복사하되, 복사 대상만 레포 루트 대신 `~/.local/bin`으로 바꾼 형태다.
- **(과거 기록) `mr delete`/`comment delete`도 `deleteResult` 구조체로 감쌌었다**: 에이전트 모드에서는 성공 메시지도 JSON `data`에 들어가야 하므로 `String()`만 구현한 작은 구조체로 `WriteResult()`에 태웠다. `mr delete`는 이후 향상 거부로 전환되며 이 구조체 사용이 사라졌고(아래 참고), `comment delete`는 2026-07-09 커맨드 자체가 제거됐다. `discussion` 패키지의 `deleteResult`는 `discussion resolve`가 계속 사용해 남아 있다.
- **`project delete`는 구현이 아니라 "존재하되 항상 거부"로 만듦**: `mr`/`comment` 삭제는 확인 프롬프트로 실수를 어느 정도 막을 수 있지만, 프로젝트 삭제는 저장소 전체(커밋 이력·이슈·위키·CI 설정)가 사라지는 훨씬 무거운 작업이다. 커맨드를 아예 안 만들면 사용자가 "왜 없지?"라고 헷갈리므로, `--help`에는 노출하되 `RunE`가 GitLab API를 호출하기 전에 무조건 에러를 반환하도록 만들어 "있지만 의도적으로 막혀있다"를 명확히 했다.
- **모든 JSON 인코더에 `SetEscapeHTML(false)`**: Go의 `encoding/json.Encoder`는 기본적으로 `<`, `>`, `&`를 `<` 등으로 이스케이프한다(HTML 삽입 대비 안전장치). CLI 출력은 HTML에 들어갈 일이 없고 사람이 raw JSON을 눈으로 볼 일이 많아(`--json`, 에이전트 모드 에러 메시지 등), `internal/output/formatter.go`·`internal/cli/cliutil/agent.go`·`error.go`의 인코더 3곳 모두 이스케이프를 껐다.
- **`discussion create`는 `$EDITOR`를 지원하지 않고 `--body` 필수**: `comment create`와 달리 에이전트 모드 여부와 무관하게 항상 `--body`를 요구한다. 인라인 댓글은 파일·줄 번호와 함께 구조화된 입력이 필요해 에디터 흐름이 자연스럽지 않고, 코드리뷰 자동화(에이전트)가 주 사용 시나리오이기 때문이다.
- **`discussion create` 내부에서 `diff_refs` 자동 조회**: 인라인 댓글의 GitLab Discussions API는 `base_sha`/`head_sha`/`start_sha` 세 값을 position에 포함해야 한다. 사용자/에이전트가 이 sha를 직접 입력하면 실수 가능성이 높으므로, `CreateDiscussion()`이 내부적으로 `GetMergeRequest()`를 한 번 더 호출해 `diff_refs`를 자동으로 채운다. 비용은 API 호출 1회 추가다.
- **`DiffRefs`는 struct 값(pointer 아님)**: go-gitlab v0.108.0의 `MergeRequest.DiffRefs`는 `struct{ BaseSha, HeadSha, StartSha string }` 값 타입이라 nil 검사가 불가능하다. `BaseSha == ""`로 "커밋 없는 MR" 여부를 판별한다.
- **`PositionOptions` 필드는 모두 포인터**: go-gitlab의 `PositionOptions`는 `*string`/`*int` 포인터 필드로 구성되어 있어 `gitlab.Ptr()`로 감싸 전달한다(`gitlab.NotePosition`과 혼동 주의 — 후자는 `Note` 읽기용 타입이고 `CreateMergeRequestDiscussionOptions.Position`은 `*PositionOptions`를 받는다).
- **`mr list`의 프로젝트/그룹 범위는 `cliutil.ProjectPath()` 성공 여부로 분기**: `--project`를 필수로 요구하는 `cliutil.ProjectPath()`의 에러 반환 여부를 그대로 "그룹 범위로 대체 가능한가"의 신호로 재사용했다. 별도의 "범위 결정" 함수를 새로 만들지 않고, `mr list`의 `RunE`에서만 `if project, perr := cliutil.ProjectPath(flags); perr == nil { ... } else { ... }` 형태로 처리한다 — `view`/`create`/`update`/`close`/`delete`는 항상 단일 MR을 가리켜야 하므로 그룹 범위가 의미 없고, 이 분기는 `list`에만 존재한다.
- **프로젝트 그룹 이동은 별도 `project move` 커맨드가 아니라 `project update --group`에 통합**: GitLab의 `TransferProject` API(`internal/api/project.go`의 `MoveProject()`)를 썼다. 새 커맨드를 만들지 않은 이유는 "그룹을 바꾼다"는 것도 결국 프로젝트 설정 변경의 일종이라 `update`의 의미 범위 안에 자연스럽게 들어가고, 플래그 하나(`--group`) 추가로 끝나기 때문이다. **이동 후에는 기존 `"group/project"` 경로 문자열이 무효화된다**는 점이 까다로운 부분인데, `TransferProject`가 반환한 `*gitlab.Project`의 숫자 ID(`strconv.Itoa(moved.ID)`)를 이후의 `EditProject`/`applyExtras` 호출에 그대로 재사용해 해결했다 — GitLab API는 프로젝트 식별자로 경로 문자열과 숫자 ID를 동일하게 받아들인다.
- **SDK 기능 확장에 맞춘 커맨드 일괄 추가(2026-07-26)**: MR 리뷰어 지정 기능이 반복적으로 이슈화되는 걸 계기로 SDK(`pkg/gitlab v0.11.0`)가 담당자·리뷰어 다중 지정/마일스톤/전역 검색/시간 추적/커밋/변경 이력/저장소 트리/Releases를 일괄 추가했고, 이 CLI도 함께 갱신했다. `mr create`/`update`의 `--assignee`는 기존 `StringP`(단일 값)에서 `StringSliceP`(다중, breaking change)로 바뀌었다 — 값을 하나만 넘겨도 동작은 같지만 내부적으로 `[]string`이 된다. `--reviewer`/`--milestone-id`는 신규 플래그다. 시간 추적·변경 이력은 이슈와 MR에서 API 형태가 완전히 동일해(SDK가 `TimeTrackingEntity`로 통일) `internal/cli/timetrack`/`internal/cli/resourceevents` 공유 패키지를 신설하고 `mr.go`/`issue.go`가 각각 `NewCommand(entity, idLabel)`로 마운트하는 방식을 택했다 — 두 곳에 동일한 서브커맨드 5~6개를 복붙하는 대신, SDK의 통일된 시그니처를 CLI 레이어까지 그대로 반영한 것이다.
- **`group`은 `project`와 동일한 구조·관례를 그대로 반복**: `list`/`create`/`update`/`delete`(항상 거부) 4개 서브커맨드, `UpdateGroupInput`의 optional-pointer 필드, `cliutil.OptionalString` 사용, `groupListResult`의 `output.Tabler` 구현까지 `project` 패키지의 패턴을 그대로 미러링했다. 두 리소스가 개념적으로 거의 동일한 CRUD 형태를 가지므로 새로운 패턴을 고민할 이유가 없었다.
- **`group delete`도 `project delete`와 동일하게 항상 거부**: 그룹 삭제는 그 안의 모든 프로젝트·하위 그룹이 통째로 사라지는, 프로젝트 삭제보다도 파급 범위가 큰 작업이다. `project delete`에서 이미 검증한 "커맨드는 노출하되 `RunE`가 API 호출 전에 거부"하는 패턴을 그대로 재사용했다.
- **`mr delete`도 항상 거부로 전환**: 원래는 확인 프롬프트(`cliutil.Confirm`)로 실수를 완화하는 방식이었으나, `mr close`가 사실상 같은 목적(더 이상 병합 대상이 아니게 함)을 되돌릴 수 있는 방식으로 이미 제공하고 있어 비가역적인 삭제를 남겨둘 이유가 없다고 판단해 `project delete`/`group delete`와 동일한 "항상 거부 + 대안 안내" 패턴으로 바꿨다. `internal/api/mr.go`의 `DeleteMergeRequest()`(더 이상 어디서도 호출되지 않음)와 `internal/cli/mr/mr.go`의 `deleteResult` 타입(전용 사용처가 사라짐)도 함께 제거했다 — `project delete`/`group delete`도 API 레이어에 삭제 함수를 아예 만들지 않은 것과 일관성을 맞춘 것이다.
- **`build.sh`의 최초 설정 생성은 `config.yaml.example` 전체를 복사하지 않고 `default`(host/token/timeout)만 만듦**: `config.yaml.example`에는 `project.protected_branches`/`project.webhooks` 같은 예시값(가짜 webhook URL, `main`/`develop` 브랜치 보호 규칙)이 실제로 동작하는 형태로 들어 있다. 이걸 그대로 복사하면 사용자가 의도하지 않았는데도 첫 `project create`/`update` 실행 시 예시 webhook 등록·브랜치 보호가 적용되는 사고로 이어질 수 있어, "필수 정보(호스트·토큰)만 입력받는다"는 요청을 최소 설정 생성으로 해석했다. `[ -t 0 ]`로 비대화형 실행(CI 등)을 감지해 그 경우엔 생성을 건너뛰고 안내만 출력한다. 토큰 입력은 `read -s`로 화면에 노출하지 않고, 생성된 파일은 `chmod 600`으로 보호한다.
- **`issue comment`는 `comment` 패키지를 확장하지 않고 `issue` 패키지 안의 중첩 서브커맨드로 신설**: `comment`(MR 전용)에 `--target mr|issue` 플래그를 추가해 통합하는 방안도 검토했으나, `discussion`이 이미 `mr`과 분리된 최상위 패키지로 존재하는 것처럼 리소스별로 커맨드 트리를 분리하는 편이 기존 관례와 더 맞아 `issue comment list/create/update`를 택했다(사용자 확인). 이 저장소에서 커맨드가 2단계로 중첩되는 첫 사례다 — `mr`/`project`/`group`/`comment`/`discussion`/`file`은 모두 루트 아래 1단계 서브커맨드만 가진다.
- **`bodyFromEditor`를 `comment` 패키지에서 `cliutil.BodyFromEditor()`로 이동**: 원래 `comment` 패키지 전용 비공개 함수였으나, `issue comment create`/`update`도 동일한 "`--body` 생략 시 `$EDITOR` 실행" 로직이 필요해져 두 번째 소비자가 생긴 시점에 `internal/cli/cliutil/editor.go`로 옮겨 공용화했다.
- **`issue`의 담당자(`--assignee`)는 MR과 달리 복수 문자열 슬라이스**: SDK의 `CreateIssueInput.Assignees`/`UpdateIssueInput.Assignees`가 `[]string`/`*[]string`인 것은 GitLab 이슈가 다중 담당자를 기본 기능으로 지원하기 때문이다(`mr`의 `Assignee`는 단일 `*string`). `issue update`는 `--assignee`가 지정된 경우 전체를 새 슬라이스로 교체하는 방식을 택했다 — 라벨처럼 "현재 값을 모른 채 추가/제거"하는 시나리오보다 "담당자 전원을 다시 지정"하는 시나리오가 자연스럽다고 판단했다.
- **`internal/cli/issue`·`internal/cli/label`에만 순수 로직 단위 테스트를 추가함**: `mr`/`comment`/`project`/`group` 등 다른 `internal/cli/*` 패키지는 GitLab API를 호출하는 `RunE`가 대부분이라 테스트가 없다. `issue`/`label`도 마찬가지로 `RunE`는 테스트하지 않되, `parseIID`/`resolveScope`/`newIssueResult`/`newLabelResultFromProject`·`FromGroup`/`issueListResult`·`labelListResult`의 `Header()`/`Rows()`처럼 입출력이 고정된 순수 함수만 테이블 드리븐으로 테스트했다(사용자 요청). 다른 패키지에 동일한 테스트를 소급 추가하지는 않았다 — 이번 요청 범위가 아니었다.
- **이슈 API 추가에 맞춰 SDK 의존성을 `v0.1.0` → `v0.3.0`으로 갱신**: SDK 저장소(`go-integrations-sdk`)에 이슈 기능 커밋이 먼저 생겼으나 해당 시점에 push/태그가 안 된 상태였다. `go get`은 태그된 버전만 받아올 수 있어, SDK 저장소에서 push 후 `pkg/gitlab/v0.3.0` 태그를 새로 만들고 나서야 `go-gitlab-cli`에서 `go get .../pkg/gitlab@v0.3.0`으로 갱신할 수 있었다(사용자 확인 후 진행 — 다른 저장소로의 push는 공유 상태를 바꾸는 작업이라 매번 확인이 필요하다).
- **`label delete`는 지원하지 않기로 결정(사용자 확인)**: `xanzy/go-gitlab`은 `DeleteLabel`/`DeleteGroupLabel`을 실제로 제공하지만(`comment`/`discussion`/`issue`처럼 SDK가 의도적으로 뺀 게 아님), `project delete`/`group delete`/`mr delete`와 동일한 "존재하되 항상 거부" 패턴을 택했다 — 라벨 삭제는 그 라벨이 붙어 있던 모든 이슈·MR에서 연결이 되돌릴 수 없이 사라지는 파급 효과가 있어서다. SDK(`pkg/gitlab/label.go`)에도 삭제 함수를 아예 추가하지 않아, `project`/`group`/`mr` delete와 마찬가지로 API 레이어에 삭제 함수가 없는 상태로 일관성을 맞췄다.
- **`label`의 모든 서브커맨드가 `--project`/`--group` 분기를 가짐**: `mr`/`issue`는 `list`만 프로젝트/그룹을 분기하고 `view`/`create`/`update`/`close`는 항상 단일 프로젝트를 가리킨다(MR·이슈가 프로젝트에만 존재하는 리소스라서). 라벨은 GitLab이 프로젝트 라벨과 그룹 라벨(하위 프로젝트에 상속) 둘 다 지원하는 리소스라서(사용자 질문으로 확인), `create`/`update`/`view`도 그룹 스코프가 의미가 있어 `resolveScope()`라는 공용 헬퍼로 5개 서브커맨드 전부에 적용했다.
- **SDK 의존성을 `v0.3.0` → `v0.4.0`으로 갱신 (라벨 API 추가분)**: `pkg/gitlab/label.go` 추가 후 SDK 저장소에서 push + `pkg/gitlab/v0.4.0` 태그를 새로 만들고 `go get`으로 갱신했다 — 이슈 API 때와 동일한 절차(사용자 확인).
- **`mr merge` 커맨드가 원래 없었던 이유(2026-07-13 추적)**: 이 저장소는 처음부터 `mr merge`를 만든 적이 없었다(`mr delete`를 막은 이유는 상세히 남겼지만 `merge` 미구현 이유는 어디에도 없었음). SDK 쪽에서 사용자가 "왜 병합 실행이 의도적으로 제외됐는지, 삭제도 아닌데"라고 재확인을 요청해 추적한 결과, 이 저장소의 공백이 SDK 이관 때 그대로 유지된 뒤 `pkg/github`에도 "대칭 유지" 명분으로 재생산된 것임이 드러났다 — 즉 삭제 미제공 정책처럼 의도적인 정책이 아니라 근거 없이 답습된 공백이었다(자세한 경위는 SDK `docs/design.md`의 "비자명한 설계 결정" 참고). SDK가 `ReopenMergeRequest`/`ApproveMergeRequest`/`MergeMergeRequest`를 채운 뒤, 이 저장소도 대응 커맨드(`mr reopen`/`mr approve`/`mr merge`)를 추가해 채웠다.
- **SDK 의존성을 `v0.4.0` → `v0.7.0`으로 갱신 (파이프라인 조회 + MR 승인/병합/재오픈)**: SDK 저장소에서 `pkg/gitlab/v0.6.0`(파이프라인)·`v0.7.0`(MR 승인/병합/재오픈) 태그가 순서대로 발행된 뒤 `go get`으로 최신 태그까지 한 번에 갱신했다 — 중간 태그(`v0.6.0`)를 거치지 않고 바로 `v0.7.0`을 받은 것은 이전 갱신들과 달리 두 기능이 이 저장소 작업 시점엔 이미 SDK에 함께 존재했기 때문이다.
- **`mr merge`는 `mr close`보다 위험도가 높은 유일한 MR 커맨드로 취급**: `mr close`는 되돌릴 수 있지만(`mr reopen`), GitLab에는 병합을 취소하는 API 자체가 없다. 그래서 `mr close`와 동일한 확인 프롬프트(`--yes`로 skip, `--agent`면 자동 skip) 패턴을 그대로 재사용하되, 위험도 표에서는 별도 행으로 구분해 "되돌릴 수 없음"을 명시했다.
- **`mr approve`/`pipeline` 계열 커맨드는 확인 프롬프트를 두지 않음**: 승인은 파괴적이지 않은 긍정적 액션이고(승인 취소 API도 SDK에 없어 애초에 프롬프트로 막을 대상이 아님), 파이프라인/job 조회는 읽기 전용이라 `mr close`/`mr merge`류의 확인 프롬프트 패턴을 적용할 이유가 없다. 2026-07-22에 추가된 `pipeline retry`/`cancel`/`job retry`/`job cancel`도 같은 이유로 프롬프트가 없다 — 아래 참고.
- **`pipeline`은 `mr`/`issue`와 달리 그룹 전체 조회 분기가 없음**: GitLab 파이프라인 API(`GET /projects/:id/pipelines`)는 프로젝트 스코프로만 존재하고 `ListGroupMergeRequests` 같은 그룹 전체 조회 엔드포인트가 없다 — SDK(`pkg/gitlab/pipeline.go`)도 프로젝트 단위 함수만 제공해 그대로 반영했다.
- **`pipeline list`/`pipeline view`가 서로 다른 결과 타입을 가짐**: xanzy의 `ListProjectPipelines`는 가벼운 `PipelineInfo`(duration 없음)를, `GetPipeline`은 상세 `Pipeline`(duration 포함)을 반환해 SDK 반환 타입 자체가 다르다. `mr`(목록/단건 모두 `*gitlab.MergeRequest`라 `mrResult` 하나로 통일 가능)과 달리 `pipeline`은 `pipelineListItem`/`pipelineResult` 두 타입을 따로 둬야 했다.
- **`mrResult`/`issueResult`의 `Description`은 `view`에서만 채운다(2026-07-15)**: `mr`/`issue`가 목록/단건 모두 같은 API 타입(`*gitlab.MergeRequest`/`*gitlab.Issue`)을 쓰다 보니 `mrResult`/`issueResult` 구조체를 list/view가 그대로 공유했는데, 애초에 이 구조체에 `Description` 필드 자체가 없어 `mr view`/`issue view`가 본문 내용을 전혀 반환하지 못하는 버그가 있었다(AI 에이전트가 MR/이슈 내용을 조회할 수 없는 문제로 발견). 필드를 추가하되 `newMRResult`/`newIssueResult`(list에서도 호출됨)에는 채우지 않고, `view.go`에서 결과를 만든 뒤 `result.Description = m.Description`으로 별도 대입한다 — list의 JSON 출력이 항목마다 긴 본문을 포함해 불필요하게 커지는 것을 막기 위함이다.
- **`pipeline job`을 파괴적으로 독립 서브그룹으로 재구성한 이유(2026-07-22)**: 파이프라인 장애 대응 중 job 재시도·실패 로그 조회를 이 CLI로 할 수 없어 GitLab REST API를 curl로 우회하고 있었다는 게 드러났다. SDK(`pkg/gitlab`)가 `RetryJob`/`CancelJob`/`GetJobTrace`/`RetryPipelineBuild`/`CancelPipelineBuild`를 추가해(`pkg/gitlab/v0.10.0`) job 단위 액션이 5개(view/list/retry/cancel/trace)로 늘어나면서, 기존처럼 `pipeline job <job-id>`(조회)와 `pipeline jobs <id>`(목록)를 평평하게 두면 새 동사를 어떻게 이름 붙여도(`pipeline retry-job` 등) `mr`/`issue`/`label`이 지키는 "명사 하나에 동사를 모아둔다" 관례와 어긋났다. 기존 두 커맨드를 `pipeline job view`/`pipeline job list`로 옮기는 파괴적 변경까지 감수하고 `job`을 독립 서브그룹으로 재구성하기로 사용자가 직접 선택했다(비파괴적 대안 `pipeline retry-job` 등도 함께 제시했으나 기각).
- **취소(Cancel)에 확인 프롬프트가 없는 이유**: SDK(`go-integrations-sdk`) 세션에서 이미 "취소는 재시도로 되돌릴 수 있어 삭제처럼 비가역적이지 않다"는 판단이 사용자 확인을 거쳤다(SDK `docs/design.md` 참고). 이 저장소도 동일한 판단을 그대로 따라 `mr merge`(되돌릴 수 없음)와 달리 `--yes` 프롬프트를 두지 않았다.
- **`pipeline job trace`가 URL이 아니라 로그 내용을 바로 출력**: SDK의 `GetJobTrace`가 GitLab API 응답(`*bytes.Reader`)을 이미 문자열로 변환해 반환하므로, 이 CLI는 그 문자열을 그대로 `jobTraceResult.Content`에 담아 `file get`(`fileResult.String()`)과 동일한 "원문 그대로 출력" 패턴을 재사용했다. GitHub Actions 로그(`go-github-cli`의 `run job log`)와 달리 별도로 URL을 GET할 필요가 없다 — GitLab의 trace API 자체가 로그 내용을 직접 응답 바디로 준다.
- **SDK 의존성을 `v0.8.0` → `v0.10.0`으로 갱신 (파이프라인/job 재시도·취소·로그)**: SDK 저장소에서 `pkg/gitlab/v0.9.0`(이슈·MR·워크플로우 목록 조회 since 필터, 이 저장소가 아직 받지 않은 상태였음)·`v0.10.0`(재시도·취소·로그) 태그가 순서대로 발행된 뒤 `go get`으로 최신 태그까지 한 번에 갱신했다.
- **`pipeline job play`를 뒤늦게 추가한 이유(2026-09-10)**: SDK(`pkg/gitlab/pipeline.go`)에 `PlayJob`(2026-08-09, `job retry`/`cancel`과 같은 시점에 추가)이 이미 있었는데, 이 CLI는 `retry`/`cancel`/`trace` 3개만 커맨드로 옮기고 `play`는 옮기지 않은 채 방치돼 있었다. `go-mcp-server`의 `gitlab-mcp`에서 "manual job을 play할 방법이 없다"는 질문이 나와 발견했다. **이 공백은 이미 한 번 발견돼 계획까지 남아 있었다** — `docs/work-20260823-pipeline-job-play.md`(2026-08-23)가 정확히 이 작업을 계획했으나 실행되지 않은 채 방치돼 있었다는 걸 뒤늦게 확인했다(문서 현행화 감사 중 발견, 2026-09-10). 즉 "누락 이유를 아무도 기록하지 않았다"가 아니라 "기록은 있었는데 착수까지 이어지지 않았다"가 정확한 서술이다 — 계획 문서를 만드는 것과 실행을 커밋으로 남기는 것 사이에 추적 장치가 없었다는 점이 근본 원인이다. `job_retry.go`/`job_cancel.go`와 완전히 동일한 패턴으로 `job_play.go`를 추가했다 — 이미 태그된 SDK 버전(`v0.12.0`)에 `PlayJob`이 있어 SDK 쪽 버전 갱신은 필요 없었다.

## 공유 표준

- 저자 블록, 에러 처리, 테스트 방식 등은 `~/.claude/guidelines/go.md`의 Go 공통 지침을 따른다.
- 빌드 스크립트는 Go 공통 지침의 "전역 설치형" 패턴(arm64/amd64 각각 빌드 후 `dist/`에 저장)을 기본으로 하되, `/usr/local/bin` 자동 복사 단계를 추가했다(아래 비자명한 설계 결정 참고).
- GitLab API 클라이언트는 `github.com/xanzy/go-gitlab v0.108.0`을 사용한다 — `go-gitlab-clone`에서 동일 버전으로 GitLab v18.10.3 호환을 이미 검증했다. 이 저장소는 이 라이브러리를 직접 의존하지 않고, `internal/api`를 이관해 만든 외부 SDK(`github.com/hive-ao/go-integrations-sdk/pkg/gitlab`)를 통해 간접 사용한다(위 "디렉토리 구조" 참고). 단 `internal/cli` 레이어 곳곳에서 `*gitlab.Project`/`*gitlab.MergeRequest` 등 xanzy의 타입을 결과 뷰(`projectResult`, `mrResult` 등) 생성에 직접 참조하므로 `github.com/xanzy/go-gitlab`도 go.mod의 직접 의존성으로 유지한다.
