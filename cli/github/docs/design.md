# go-github-cli 설계 문서

> **허용 목록(2026-11-04)**: 되돌릴 수 없는 명령은 기본으로 막고, 사람이 `~/.config/hive-cli/allow.yaml`(모든 CLI 공용, `pkg/guard`)의 `github-cli` 목록에 명령 경로를 넣었을 때만 연다. 이 문서의 「항상 거부」 설명은 그 전 기록이다 — 지금은 `repo delete`·`label delete`가 「기본 막힘 — 허용 목록에 있으면 확인 뒤 실행」이고, `variable delete`·`pr merge`·`repo archive`도 허용 목록에 있어야 실행한다. 규칙은 저장소 루트 [docs/design.md](../../../docs/design.md) 「허용 목록」.

## 개요

`go-github-cli`는 GitHub(github.com, 연결 프로필로 GitHub Enterprise Server)를 대상으로 터미널에서 저장소·이슈·PR(Pull Request)·라벨·댓글·코드리뷰를 관리하는 CLI 도구다. `go-gitlab-cli`(`/Volumes/Develop/workspace/devtools/go-gitlab-cli`)의 구조·관례를 표준 참고 프로젝트로 삼아 그대로 따르되, GitHub API와 기반 SDK(`pkg/github`)의 실제 차이를 반영해 커맨드 구성을 다시 설계했다. 사람이 직접 쓰는 대화형 모드와 AI 에이전트(n8n, Claude Code 등)가 호출하는 비대화형 모드(`--agent`)를 모두 지원한다.

이 문서 작성 시점(2026-07-12)에는 코드가 전혀 없다 — `docs/design.md`만 먼저 작성해 아키텍처를 확정하고, 구현은 별도 작업으로 진행한다.

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈명(레포) | `go-github-cli` |
| 설치 바이너리명 | `github-cli` |
| 언어 | Go |
| GitHub API | REST API v3(공식 SDK `google/go-github/v69`), 기본 github.com |
| 설정 파일 | `~/.github-cli/config.yaml` |
| 지원 GitHub | github.com(SaaS) 기본, GitHub Enterprise Server는 프로필 `host`로 |
| 출력 형식 | human-readable(기본), JSON(`--json`), YAML(`--yaml`) |

## 운영 환경·제약

- 전역 설치형 CLI 도구다. `go-gitlab-cli`의 `build.sh`(arm64/amd64 빌드 → `dist/` → 현재 아키텍처 바이너리를 `~/.local/bin/github-cli`로 자동 복사, 최초 실행 시 대화형이면 토큰만 물어 최소 설정 생성)를 그대로 이식한다. 서버에 배포되지 않는다.
- CI는 GitHub Actions(`.github/workflows/ci.yml`)다. `push`/`pull_request`마다 `go vet`·`go test`·`go build`를 돌고, 태그(`v*`) push 시에는 darwin arm64/amd64 바이너리를 GitHub Release로 발행한다(`github-cli-darwin-arm64`·`github-cli-darwin-amd64`). 기존 `.gitlab-ci.yml`은 GitLab 시절 설정이라 남아 있을 뿐 현재 CI는 아니다.
- 설정 파일 경로는 Go CLI 공통 지침의 기본값(`~/.config/<앱명>/config.yaml`)이 아니라 `~/.github-cli/config.yaml`을 쓴다 — `go-gitlab-cli`가 전역 설치형이라는 이유로 예외를 둔 것과 동일한 근거(`~/.claude/guidelines/go-cli.md`의 "설정 파일" 절 참고)이며, 두 CLI의 관례를 맞추는 의미도 있다.
- **host는 선택값이다** — 비우면 github.com, GitHub Enterprise Server면 `default.host` 또는 프로필 `host`에 적는다. 모든 명령이 `internal/cli/cliutil.NewClient(cfg)`로 클라이언트를 만든다 — 토큰(개인 토큰 또는 로그인 토큰)을 고르고 `pkg/github.NewClientWithBaseURL(token, timeout, host)`(SDK `pkg/github/v0.8.0`)를 부르는 곳은 여기 하나다. `go-gitlab-cli`와 달리 `--host` 플래그·`GITHUB_CLI_HOST`는 없다 — 호스트는 계정(토큰)에 묶이므로 프로필로만 바꾼다.
- 기반 라이브러리는 `google/go-github/v69 v69.2.0`(SDK가 이미 고정한 버전)을 그대로 따른다.

## 컴포넌트 역할과 현재 상태

| 컴포넌트 | 역할 | 상태 |
|---|---|---|
| `cmd/main` | 진입점. `internal/cli.Execute()` 호출만 담당 | 완료 |
| `internal/cli/root` | 루트 커맨드, 글로벌 플래그 파싱 | 완료(에이전트 모드 사전 판별 포함) |
| `internal/cli/repo` | GitHub 저장소 조회/생성/수정/삭제(거부) 커맨드. `applyExtras`로 webhook/브랜치 보호/Actions Secret을 create·update 공통 재적용 | 완료 |
| `internal/cli/issue` | 이슈 조회/생성/수정/종료/재오픈, `issue comment` 조회/생성/수정 커맨드 | 완료 |
| `internal/cli/pr` | PR 조회/생성/수정/종료/재오픈/병합/`diff`, `pr comment` 조회/생성/수정, `pr review` 조회/생성 커맨드 | 완료 |
| `internal/cli/label` | 라벨(저장소 단위) 조회/생성/수정/삭제(거부) 커맨드 | 완료 |
| `internal/cli/webhook` | 저장소 웹훅 선언적 등록(`webhook apply`) 커맨드 | 완료 |
| `internal/cli/file` | 저장소 파일 내용 조회(`file get`) 커맨드 | 완료 |
| `internal/cli/workflow` | GitHub Actions 워크플로우 정의 목록 조회(`workflow list`) 커맨드 | 완료 (조회 전용) |
| `internal/cli/run` | 워크플로우 실행/job 조회·재시도·취소·로그 조회 커맨드 | 완료 (트리거만 없음 — SDK 자체가 미제공) |
| `internal/cli/cliutil` | 공유 플래그 헬퍼, `--repo` 해석, 확인 프롬프트, 에이전트 모드 JSON 래핑·exit code | 완료(`WriteResult`/`Meta`/override·optional 헬퍼/`RepoRef`/`BodyFromEditor`/`ResolveAgentMode`/`PrintAgentError`/`ExitCode`/`Confirm`. `Confirm`은 2026-07-13 `pr merge` 추가로 이 저장소 첫 확인 프롬프트 사용처가 되며 신설) |
| `internal/config` | config.yaml 로드 + 우선순위 병합(Flag > Env > config.yaml) | 완료 |
| `internal/output` | human/json/yaml 출력 포매터 | 완료 |

## 디렉토리 구조

`go-gitlab-cli`와 동일한 레이아웃 원칙을 따른다: `cmd/`는 진입점만, Cobra 커맨드 트리(플래그 파싱 + SDK 호출 + `internal/output` 위임)는 `internal/cli/`에 둔다.

API 클라이언트는 처음부터 외부 SDK `github.com/hive-ao/go-integrations-sdk/pkg/github`(`api` 별칭으로 import)를 사용한다 — `go-gitlab-cli`처럼 `internal/api`를 자체 구현했다가 나중에 SDK로 이관하는 과정 없이, SDK가 이미 완성되어 있는 상태에서 시작한다.

```
go-github-cli/
├── cmd/
│   └── main.go               진입점. internal/cli.Execute() 호출만
├── internal/
│   ├── cli/
│   │   ├── root.go           루트 커맨드, 글로벌 플래그
│   │   ├── cliutil/
│   │   │   ├── flag.go       override/optional 플래그 헬퍼
│   │   │   ├── repo.go       RepoRef() — --repo 플래그/GITHUB_CLI_REPO 해석("owner/repo" 파싱)
│   │   │   ├── confirm.go    Confirm() — y/N 확인 프롬프트 (pr merge에서 사용, 2026-07-13)
│   │   │   ├── agent.go      WriteResult() — 에이전트 모드 JSON 성공 래핑, Meta(페이지네이션)
│   │   │   ├── error.go      PrintAgentError()/ExitCode() — JSON 오류 래핑 + exit code 분류
│   │   │   ├── editor.go     BodyFromEditor() — --body 생략 시 $EDITOR
│   │   │   └── detect.go     ResolveAgentMode() — RunE 진입 전 에이전트 모드 사전 판별
│   │   ├── repo/
│   │   │   ├── repo.go       repo 서브커맨드 진입점, repoResult/repoListResult, applyExtras(webhook/브랜치 보호 공통 재적용)
│   │   │   ├── list.go       repo list (--org/--user)
│   │   │   ├── view.go       repo view <owner/repo>
│   │   │   ├── create.go     repo create (applyExtras 호출)
│   │   │   ├── update.go     repo update <owner/repo> (--name/--description/--visibility/--default-branch, applyExtras 호출)
│   │   │   └── delete.go     repo delete (항상 거부)
│   │   ├── issue/              (delete 없음 — SDK 미제공, GitHub REST에도 이슈 삭제 API 없음)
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
│   │   ├── pr/                 (delete 없음 — GitHub는 애초에 PR 삭제 API 자체가 없음, close만 가능)
│   │   │   ├── pr.go            pr 서브커맨드 진입점, prResult/prListResult
│   │   │   ├── list.go
│   │   │   ├── view.go
│   │   │   ├── create.go
│   │   │   ├── update.go
│   │   │   ├── state.go         pr close / pr reopen
│   │   │   ├── merge.go         pr merge (되돌릴 수 없음, 확인 프롬프트)
│   │   │   ├── diff.go          pr diff — 변경 파일·unified diff 조회 (CommitFile.Patch 그대로 사용)
│   │   │   ├── comment.go       pr comment 부모 커맨드 (issue comment와 별개 트리, 아래 참고)
│   │   │   ├── comment_list.go
│   │   │   ├── comment_create.go
│   │   │   ├── comment_update.go
│   │   │   ├── review.go        pr review 부모 커맨드 + reviewResult
│   │   │   ├── review_list.go   pr review list — 인라인 diff 댓글 목록
│   │   │   └── review_create.go pr review create — 리뷰 제출(+ 인라인 댓글)
│   │   ├── label/               (delete는 항상 거부, 저장소 단위만 — group 스코프 없음)
│   │   │   ├── label.go         label 서브커맨드 진입점, labelResult/labelListResult
│   │   │   ├── list.go
│   │   │   ├── view.go
│   │   │   ├── create.go
│   │   │   ├── update.go
│   │   │   └── delete.go        항상 거부 (repo delete와 동일 패턴)
│   │   ├── webhook/
│   │   │   ├── webhook.go       webhook 서브커맨드 진입점
│   │   │   └── apply.go         webhook apply — 저장소 웹훅 선언적 등록
│   │   ├── file/
│   │   │   ├── file.go          file 서브커맨드 진입점, fileResult
│   │   │   └── get.go           file get — 저장소 파일 전체 내용 조회 (--ref)
│   │   ├── workflow/            (조회 전용 — SDK 자체가 조회만 제공)
│   │   │   ├── workflow.go      workflow 서브커맨드 진입점, workflowResult/workflowListResult
│   │   │   └── list.go          workflow list — 워크플로우 정의 목록
│   │   └── run/
│   │       ├── run.go           run 서브커맨드 진입점, runResult/runListResult/jobResult/jobListResult/jobLogResult
│   │       ├── list.go          run list — 레포 전체 실행 이력
│   │       ├── view.go          run view — 실행 단건 상세
│   │       ├── rerun.go         run rerun — run 내 실패한 job 전체 재시도
│   │       ├── cancel.go        run cancel — 실행 중인 run 취소
│   │       ├── job.go           run job — job 서브그룹 진입점(view/list/rerun/log)
│   │       ├── job_view.go      run job view — job 단건 상세
│   │       ├── job_list.go      run job list — 특정 run의 job 목록
│   │       ├── job_rerun.go     run job rerun — job 하나 재시도
│   │       └── job_log.go       run job log — job 로그 조회(URL을 직접 GET해 내용 출력)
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
├── README.md
└── CHANGELOG.md
```

## 설정 (`~/.github-cli/config.yaml`)

3단계 우선순위로 병합한다.

```
CLI 플래그 옵션 > 환경변수 > config.yaml
```

`go-gitlab-cli`와 동일하게 저장소별 개별 설정은 두지 않는다. 실행 시점에 `--repo`(`owner/repo` 형식)로 대상 저장소를 지정한다.

### config.yaml 전체 스키마

```yaml
# ~/.github-cli/config.yaml

# 기본 연결 설정
default:
  token: "ghp_xxxxxxxxxxxx"            # Personal Access Token
  timeout: 30                          # HTTP 요청 타임아웃(초) — 모든 프로필 공통
  # host: "https://github.example.com/" # 선택, GitHub Enterprise Server. 비우면 github.com
  # profile: work                      # 선택, 기본 프로필 이름

# profiles:                            # 선택, 계정·호스트 여럿. 각 프로필은 default.*를 물려받지 않는다
#   work:
#     token: "ghp_work"
#     host: ""                         # 비우면 github.com

# 출력 설정
output:
  format: "human"                      # human | json | yaml
  color: true
  pager: true
  date_format: "2006-01-02 15:04"

# 저장소 생성/수정 시 사용할 기본값
repo:
  default_org: "my-org"                # repo create 시 기본 조직. 비우면 인증된 사용자 소유로 생성
  visibility: "private"                # public | private (SDK의 Private bool로 변환)

  webhooks:                            # repo create/update 및 webhook apply가 공유하는 스키마 (URL 기준 중복 스킵)
    - url: "https://example.com/webhook"
      secret: "..."                    # 비우면 서명 없이 등록
      content_type: "json"             # json | form
      events: ["push", "pull_request"]

  protected_branches:                  # repo create/update가 공유하는 브랜치 보호 스키마 (idempotent 재적용)
    - name: "main"
      require_pull_request: true
      required_approving_count: 1
      enforce_admins: false
      allow_force_pushes: false
      allow_deletions: false

  secrets:                              # repo create/update가 적용하는 Actions Secret (항상 덮어씀)
    - name: "SDK_DEPLOY_TOKEN"
      value: "xxxx"

# AI 에이전트 모드 설정
agent:
  enabled: false
```

`repo` 섹션의 값은 `repo create`/`repo update` 실행 시 기본값으로 채워지고, 플래그로 덮어쓸 수 있다. `webhooks`/`protected_branches`는 두 커맨드 모두에서 공유하며, 실행할 때마다 config와 실제 GitHub 설정 간의 차이(drift)를 재적용해 교정한다(`applyExtras`, go-gitlab-cli의 `project.applyExtras`와 동일한 패턴). SDK(`pkg/github/v0.2.0`)에 `UpdateRepo`/`ApplyProtectedBranches`가 추가되며 지원됐다 — v0.1.0 시점엔 둘 다 없었다.

### 연결 프로필

`profiles.<이름>.{token,host}` + `default.profile`(기본 프로필 이름). 선택 순서 `--profile` → `GITHUB_CLI_PROFILE` → `default.profile` → `default`. `Load`가 선택된 프로필 값을 `cfg.Default.Token/Host`에 채우므로 명령 코드는 그대로 `cfg.Default.*`를 읽는다(`cfg.Active`가 선택된 이름).

- `profiles`가 없거나 `profiles.default`가 없으면 `default.token/host` 자체가 프로필 `default`다 — 기존 파일 동작 불변.
- 프로필에 없는 필드는 `default.*`로 채우지 않는다(host가 없으면 github.com). `--token`·`GITHUB_CLI_TOKEN`이 선택된 프로필 토큰을 덮는다.
- 없는 프로필은 `config.ProfileError` → exit 5, `--agent` code 400.
- 계정에 묶인 로컬 상태(캐시·등록부)는 없어 프로필별 파일 분리도 없다.
- `config profile list`는 이름·host(있을 때만)·기본 여부만 출력한다.

### 환경변수 매핑

| 환경변수 | 설명 | config.yaml 대응 |
|---|---|---|
| `GITHUB_CLI_PROFILE` | 연결 프로필 선택 | `default.profile` |
| `GITHUB_CLI_TOKEN` | Personal Access Token | 선택된 프로필의 `token`을 덮음 |
| `GITHUB_CLI_REPO` | 대상 저장소(`owner/repo`) | 실행 시 저장소 선택(저장값 아님) |
| `GITHUB_CLI_OUTPUT` | 출력 형식 | `output.format` |
| `GITHUB_CLI_AGENT_MODE` | AI 에이전트 모드 활성화 | `agent.enabled` |

`go-gitlab-cli`의 `GITLAB_CLI_HOST`에 대응하는 것은 없다 — host는 프로필(계정)에 묶여 있어 프로필로만 바꾼다.

## 컴포넌트 간 데이터 흐름

```
[CLI Layer]  internal/cli/repo, internal/cli/issue, internal/cli/pr, internal/cli/label, internal/cli/webhook
      │  (파싱된 플래그 구조체)
      ▼
[Config Resolver]  internal/config/resolve.go
  우선순위: Flag > Env(GITHUB_CLI_*) > config.yaml
      │
      ▼
[API Client]  github.com/hive-ao/go-integrations-sdk/pkg/github (외부 SDK, `api` 별칭)
  - go-github *github.Client (토큰 인증, 타임아웃)
      │
      ├── pkg/github/repo.go          저장소 API 래퍼
      ├── pkg/github/issue.go         이슈 API 래퍼
      ├── pkg/github/issue_comment.go 이슈/PR 댓글 API 래퍼
      ├── pkg/github/pr.go            PR API 래퍼
      ├── pkg/github/pr_comment.go    PR 대화형 댓글 API 래퍼 (issue_comment.go 위임)
      ├── pkg/github/pr_review.go     PR 인라인 리뷰 댓글 API 래퍼
      ├── pkg/github/label.go         라벨 API 래퍼
      └── pkg/github/webhook.go       웹훅 선언적 등록 API 래퍼
      │
      ▼
[Output Formatter]  internal/output/formatter.go
  human / json / yaml 분기 출력
```

`pkg/github`는 모든 함수가 `ctx context.Context`를 첫 인자로 받는다(`pkg/gitlab`과 반대 순서 — SDK README 참고). 따라서 이 CLI의 모든 `RunE`는 `client.XxxRepo/Issue/...` 호출 전에 `ctx := cmd.Context()`를 넘긴다.

## 커맨드 개요 (외부 인터페이스)

### 글로벌 플래그

```
--config string       설정 파일 경로 (기본값: ~/.github-cli/config.yaml)
--profile string      연결 프로필 이름 (GITHUB_CLI_PROFILE → default.profile → default)
--token string        Personal Access Token (config 오버라이드)
--repo string          저장소(owner/repo 형식, issue/pr/label/webhook 커맨드에서 사용)
--json / --yaml         출력 형식 지정
--no-color              컬러 출력 비활성화
--agent                 AI 에이전트 모드 (프롬프트 없음, JSON 출력)
--debug                 HTTP 요청/응답 디버그 출력
```

`go-gitlab-cli`의 `--host` 플래그는 없다 — GitHub Enterprise Server 호스트는 프로필 `host`로 지정한다.

### repo

- `repo list` — `--org`(조직) 또는 `--user`(사용자) 저장소 목록 조회. 둘 다 생략하면 인증된 사용자 자신의 저장소를 조회한다(`pkg/github.ListRepos`가 세 갈래 모두 지원).
- `repo view <owner/repo>` — 저장소 상세 조회.
- `repo create` — GitHub 저장소 생성. `--org`, `--visibility`, `--description` 등으로 config의 `repo` 기본값을 덮어쓴다. 생성 직후 config의 `repo.webhooks`/`repo.protected_branches`/`repo.secrets`가 있으면 `applyExtras`로 함께 적용한다(`webhook apply`와 동일 로직 재사용).
- `repo delete <owner/repo>` — **항상 거부한다.** `project delete`와 동일한 패턴 — 저장소 전체(이슈·PR·Actions·Release 포함)가 되돌릴 수 없이 사라지는 작업이라 SDK도 `DeleteRepo`를 감싸지 않는다. GitHub 웹 UI(Settings > Danger Zone)로 안내한다.
- `repo update <owner/repo>` — `--name`/`--description`/`--visibility`/`--default-branch`(전부 생략 가능, `cliutil.Optional*`로 지정한 것만 변경, 나머지는 GitHub에 저장된 기존 값 유지) 수정 후 config의 `repo.webhooks`/`repo.protected_branches`/`repo.secrets`를 `applyExtras`로 재적용한다(`repo create`와 로직 공유). SDK가 `pkg/github/v0.2.0`에서 `UpdateRepo`를 추가하며 지원됐다(v0.1.0 시점엔 없어 커맨드 자체가 없었다).
- **`repo.secrets`(2026-07-13 신설)**: GitHub Actions Secret을 선언적으로 적용한다(`api.ApplySecrets`, `pkg/github/v0.5.0`). `webhooks`/`protected_branches`는 기존 상태와 비교해 다를 때만 갱신하지만, GitHub Secrets API는 값을 절대 평문으로 돌려주지 않아 비교가 불가능하다 — `repo create`/`update`를 실행할 때마다 매번 재암호화해 덮어쓴다(결과 상태는 여전히 idempotent). `sk.choi/go-github-cli` 프로젝트를 GitLab에 처음 push했을 때 CI/CD 변수 누락으로 파이프라인이 실패한 것을 계기로, `go-gitlab-cli`의 `project.variables`(같은 날 신설)와 짝을 맞춰 추가했다.

### issue

- `issue list` / `issue view` / `issue create` / `issue update` / `issue close` / `issue reopen` — 항상 단일 저장소(`--repo`) 대상이다. `pkg/github`에 그룹/조직 전체 이슈 조회 API가 없어 `go-gitlab-cli`의 `mr list --group` 같은 분기가 없다.
- `issue close`/`issue reopen`은 되돌릴 수 있는 상태 전환이라 확인 프롬프트가 없다. **`issue delete`는 없다** — GitHub REST API 자체에 일반 사용자가 쓸 수 있는 이슈 삭제 엔드포인트가 없어(GraphQL 전용, 저장소 관리자 권한 필요), SDK도 처음부터 감싸지 않았다.
- `issue create`/`issue update`의 담당자(`--assignee`)는 복수 지정 가능(`[]string`) — GitHub 이슈가 다중 담당자를 기본 지원한다. `go-gitlab-cli`와 동일하게 지정 시 전체 교체 방식.
- `issue comment list/create/update <issue-number>` — 이슈 댓글. `--body` 생략 시 `$EDITOR`, 에이전트 모드는 `--body` 필수.

### pr

- `pr list` / `pr view` / `pr create` / `pr update` / `pr close` / `pr reopen` / `pr merge` — 항상 단일 저장소 대상.
- `pr reopen` — 닫힌 PR을 다시 연다. `issue reopen`과 동일하게 되돌릴 수 있는 상태 전환이라 확인 프롬프트가 없다. 원래는 `pkg/github/pr.go`가 `mr.go`와 "대칭"을 맞추느라 없었으나(2026-07-11), 그 대칭의 근거 자체가 SDK 쪽 근거 없는 공백이었음이 드러나 2026-07-13 채워졌다(아래 "비자명한 설계 결정" 참고).
- `pr merge` — PR을 병합한다(`--merge-method`: merge/squash/rebase). **되돌릴 수 없는 작업**이라 이 저장소에서 처음으로 확인 프롬프트(`cliutil.Confirm`, `--yes`로 skip)를 도입했다.
- **`pr delete`는 커맨드 자체가 없다** — `go-gitlab-cli`의 `mr delete`(거부 스텁)와 다르다. GitLab은 MR 삭제 API가 실제로 존재해서 "있지만 의도적으로 막음" 스텁이 성립했지만, **GitHub는 애초에 PR을 삭제하는 API 자체가 없다**(PR은 항상 close만 가능) — 존재하지 않는 개념을 스텁으로 만들 이유가 없다.
- `pr diff <pr-number>` — 변경 파일과 unified diff를 조회한다. `pkg/github/pr_diff.go`의 `ListPullRequestFiles`가 반환하는 `CommitFile.Patch`를 그대로 노출 — `go-gitlab-cli`의 `mr diff`처럼 `diff_refs`를 별도로 계산할 필요가 없다(아래 "현재 구현 한계" 참고).
- `pr comment list/create/update <pr-number>` — PR 대화형 댓글. `issue comment`와 별개 명령 트리이지만 내부적으로는 `pkg/github/pr_comment.go`(issue_comment.go 위임)를 호출한다 — 같은 GitHub 엔드포인트를 `gh` CLI 관례(`gh issue comment` / `gh pr comment`)에 맞춰 두 리소스로 노출한다(아래 "비자명한 설계 결정" 참고).
- `pr review list <pr-number>` — 인라인 diff 코드리뷰 댓글 목록.
- `pr review create <pr-number>` — 리뷰 제출. `--event`(APPROVE/REQUEST_CHANGES/COMMENT, 필수), `--body`, 인라인 댓글은 `--comment path:line:body` 형식을 반복 지정(`StringArray`)한다. `body`에 콜론이 포함될 수 있어 `strings.SplitN(s, ":", 3)`으로 앞 두 개만 구분자로 쓴다.
- **`discussion resolve`에 대응하는 것이 없다** — GitHub의 리뷰 스레드 해결(resolve conversation)은 REST가 아니라 GraphQL API 전용이라 `go-github`(REST 클라이언트) 기반의 `pkg/github`가 감싸지 않았다. `pr review`는 목록·생성만 가능하다(아래 "현재 구현 한계" 참고).

### workflow / run

`gh` CLI가 `gh workflow`(정의)와 `gh run`(실행)을 별개 최상위 커맨드로 노출하는 것과 동일하게 두 패키지로 나눴다(2026-07-13 신설, "비자명한 설계 결정" 참고).

- `workflow list` — 레포의 워크플로우 정의(`.github/workflows/*.yml`) 목록 조회. SDK에 단건 조회(`GetWorkflow`)가 없어 `list` 하나만 있다.
- `run list` — 레포 전체 워크플로우 실행 이력 조회(`--status`/`--branch`/`--event`/`--actor` 필터, 워크플로우 무관).
- `run view <id>` — 실행(run) 단건 상세 조회.
- `run rerun <id>` — run 내 실패한 job을 모두 재시도(`RerunFailedWorkflowJobs`, 2026-07-22 신설).
- `run cancel <id>` — 실행 중인 run을 취소(`CancelWorkflowRun`, 2026-07-22 신설). GitHub Actions에는 job 단위 취소 API가 없어 항상 run 단위다.
- `run job` — job 관련 서브그룹(2026-07-22 신설, 아래 참고).
  - `job view <job-id>` — job 단건 상세 조회(어느 step에서 실패했는지 확인용).
  - `job list <run-id>` — 특정 run 내 job 목록 조회.
  - `job rerun <job-id>` — job 하나 재시도(`RerunWorkflowJob`).
  - `job log <job-id>` — job 로그 조회(`GetWorkflowJobLogsURL`로 presigned URL을 받은 뒤 이 CLI가 직접 GET해 내용을 출력).
- `workflow run <file|id> --ref <ref> [--input K=V]` — workflow_dispatch 실행. 배포를 일으킬 수 있어 확인 프롬프트(`--yes`)가 있다. API가 새 run ID를 주지 않아 `run list --event workflow_dispatch`로 찾는다.
- `workflow enable|disable <file|id>` — 서로 되돌릴 수 있어 프롬프트 없음.
- 위 셋과 아래 `variable`·`actions`는 SDK가 감싸지 않아 `go-github` 클라이언트(`client.Actions`·`client.Repositories`)를 직접 부른다 — SDK를 먼저 고치는 원칙의 예외다. 감싸 봐야 얇은 위임뿐이고 SDK 태그·의존성 갱신만 늘어난다.
- 아티팩트·전체 로그(zip) 다운로드는 없다.

### variable / actions

- `variable list|get|set|delete <name>` — Actions **저장소** 변수. `set`은 있으면 수정, 없으면 생성. `delete`는 확인 프롬프트(`--yes`)가 있고 지운 값을 결과로 돌려준다 — 그 값으로 `set`하면 되살아나므로 `label delete`처럼 막지 않는다. 조직·환경 변수, 시크릿은 다루지 않는다.
- `actions permission view|update` — 저장소 Actions 켜기·허용 범위(`allowed_actions`, selected면 허용 목록)·GITHUB_TOKEN 기본 권한·PR 승인 허용. `update`는 지정한 플래그가 속한 API만 부르고, PUT이 객체 전체를 바꾸므로 지정 안 한 필드는 현재 값으로 채운다. 되돌릴 수 있는 설정이라 프롬프트 없음.
- 스케줄은 워크플로 YAML `on.schedule`이라 대응 API가 없다.
- 재시도·취소는 확인 프롬프트(`--yes`)가 없다 — 재시도로 취소를, 취소로 실행 중이던 재시도를 서로 되돌릴 수 있어 `pr merge`류의 비가역적 위험이 없다고 판단했다(SDK `go-integrations-sdk/pkg/github` 세션에서 이미 확인된 판단을 그대로 따름, 2026-07-22).

### label

GitHub 라벨(이름·색상·설명)은 **저장소 단위로만** 존재한다 — `go-gitlab-cli`의 `label`처럼 `--project`/`--group` 분기를 두지 않는다. 모든 서브커맨드가 `--repo` 하나만 받는다.

- `label list` / `label view <name>` / `label create` / `label update <name>`.
- `label create` — `--name`/`--color`(둘 다 필수)/`--description`.
- `label update <name>` — `--new-name`/`--color`/`--description`(지정한 것만 변경).
- `label delete <name>` — **항상 거부한다.** `repo delete`와 동일한 이유(라벨이 붙어 있던 모든 이슈/PR 연결이 되돌릴 수 없이 사라짐). SDK도 `DeleteLabel`을 감싸지 않는다.
- `priority`에 대응하는 필드가 없다 — GitLab 라벨의 이슈보드 정렬용 필드로, GitHub 라벨 API에는 대응 개념이 없다.

### webhook

- `webhook apply` — `--repo` 대상 저장소에 config의 `repo.webhooks`(또는 플래그로 지정한 단일 webhook)를 선언적으로 등록한다. URL 기준으로 이미 있으면 스킵한다(`pkg/github.ApplyWebhooks` 그대로 사용).
- `go-gitlab-cli`는 `webhook`을 독립 커맨드로 노출하지 않고 `project create`/`update` 내부에서만 적용한다. 이 CLI도 이제 `repo create`/`repo update` 양쪽에서 `applyExtras`로 webhook을 재적용하지만, **`webhook apply` 독립 커맨드는 그대로 유지한다** — `repo update`(이름/설명/visibility/기본 브랜치 변경 목적)를 거치지 않고 webhook만 즉시 재적용하고 싶은 경우(예: config의 webhook 목록만 바꾸고 다른 필드는 그대로 둘 때) 더 가벼운 경로가 되기 때문이다(사용자 확인, 2026-07-12: "둘 다 하면 될 것 같다").
- 수신 웹훅 페이로드 검증·파싱(`pkg/github.ValidateAndParseWebhook`)에 대응하는 CLI 커맨드는 없다 — 이 CLI는 HTTP 서버를 두지 않는다(`go-gitlab-cli`도 동일 원칙). 그 함수는 웹훅을 수신하는 별도 서버 프로젝트(예: go-dooray-hub 성격의 소비자)가 직접 호출하는 용도다.

### file

- `file get <path>` — `--repo` 대상 저장소의 파일 전체 내용을 조회한다. `--ref`(브랜치/태그/커밋 SHA)를 생략하면 저장소 기본 브랜치를 사용한다(`pkg/github.GetFileContent`).
- `pr diff` + `file get` 조합으로 AI 코드리뷰 워크플로우(diff 조회 → 필요 시 파일 전체 문맥 확인 → `pr review create --comment`로 인라인 댓글 게시)를 완성한다 — `go-gitlab-cli`의 `mr diff` + `file get` 조합과 동일한 역할.

### 삭제 관련 커맨드의 위험도

| 커맨드 | 되돌릴 수 있는가 | 확인 프롬프트 | 위험 범위 |
|---|---|---|---|
| `issue close`/`issue reopen` | 가능 (서로 되돌릴 수 있음) | 없음 | 상태 변경일 뿐, 삭제 아님 |
| `pr close`/`pr reopen` | 가능 (서로 되돌릴 수 있음) | 없음 | 상태 변경일 뿐, 삭제 아님 |
| `pr merge` | ❌ **불가능** — GitHub에 병합 취소 API가 없음 | **있음**(`--yes`로 skip) | 이 표의 다른 항목과 달리 되돌릴 수 없는 유일한 PR 커맨드 |
| `variable delete` | 가능 — 결과로 돌려준 값으로 `variable set` | **있음**(`--yes`로 skip) | 그 저장소 변수 하나 |
| `repo delete` | — | 해당 없음 | **커맨드 자체가 항상 거부** (저장소 전체) |
| `label delete` | — | 해당 없음 | **커맨드 자체가 항상 거부** (그 라벨이 붙은 모든 이슈/PR 연결이 사라짐) |
| `issue delete` | — | — | **커맨드가 존재하지 않음** — GitHub REST API 자체에 없음(GraphQL 전용) |
| `pr delete` | — | — | **커맨드가 존재하지 않음** — GitHub API 자체에 PR 삭제 개념이 없음 |
| `issue comment delete` / `pr comment delete` | — | — | **커맨드가 존재하지 않음** — SDK 미제공(`go-gitlab-cli`의 `comment delete` 제거와 동일한 정책) |

`--agent` 모드는 확인 프롬프트를 자동으로 생략한다. `repo delete`/`label delete`는 에이전트 모드 여부와 무관하게 항상 거부되며 플래그로 바꿀 수 없다.

## AI 에이전트 모드

`go-gitlab-cli`와 동일한 설계를 그대로 채택한다 — 활성화 우선순위(`--agent` > `GITHUB_CLI_AGENT_MODE` > `agent.enabled`), 일반 모드 대비 동작 차이(출력 형식/확인 프롬프트/오류 형식/`$EDITOR`), JSON 성공·오류 envelope 구조까지 동일하다. 차이는 환경변수 접두사(`GITHUB_CLI_`)와 exit code의 오류 코드 출처뿐이다.

### Exit Code

```
0   성공
1   일반 오류
2   인증 오류 (401)
3   권한 없음 (403)
4   리소스 없음 (404)
5   입력 오류 (422)
6   네트워크/타임아웃 오류
```

`error.code`는 go-github의 `*github.ErrorResponse.Response.StatusCode`에서 추출한다(`gitlab.ErrorResponse`의 자리를 대신한다). SDK까지 가지 못한 자체 검증 오류(예: `--repo` 미지정)는 `1`로 채운다.

## 현재 구현 한계

이 문서 작성 시점 기준, SDK(`pkg/github`)가 아직 감싸지 않아 이 CLI도 지원할 수 없는 것들이다. 필요해지면 SDK에 먼저 함수를 추가한 뒤(별도 작업, `go-integrations-sdk` 저장소) 이 CLI에서 커맨드를 만든다.

- ~~`repo update`가 없다~~ — `pkg/github/repo.go`에 `UpdateRepo`가 추가돼(`pkg/github/v0.2.0`) `repo update <owner/repo>` 커맨드로 구현 완료.
- ~~`protected_branches`가 스키마에 없다~~ — `pkg/github/protected_branch.go`(`ApplyProtectedBranches`)가 추가돼(`pkg/github/v0.2.0`) `repo.protected_branches` config와 `repo create`/`repo update`의 재적용 로직으로 구현 완료.
- ~~`pr diff`(변경 파일/diff 조회)가 없다~~ — `pkg/github/pr_diff.go`(`ListPullRequestFiles`)가 추가돼 `pr diff <number>` 커맨드로 구현 완료. `go-gitlab-cli`의 `mr diff`와 달리 `CommitFile.Patch`가 파일별 unified diff를 이미 포함해 별도 `diff_refs` 조회가 필요 없다.
- ~~`file get`(저장소 파일 내용 조회)가 없다~~ — `pkg/github/file.go`(`GetFileContent`)가 추가돼 `file get <path>` 커맨드로 구현 완료.
- **`pr review resolve`(리뷰 스레드 해결)가 없다** — GitHub는 REST가 아닌 GraphQL로만 지원해 `pkg/github`(REST 기반)가 감싸지 않았다. `pr diff` + `file get` + `pr review create`로 AI 코드리뷰 워크플로우(diff 조회 → 인라인 댓글)는 완성됐지만, 리뷰 스레드 해결만은 아직 대응하지 못한다.
- ~~`pkg/github`에 버전 태그가 없다~~ — 구현 착수 당시(2026-07-12)에는 미태그 상태라 로컬 `go.work` 오버레이로 개발을 시작했으나, 작업 도중 `pkg/github/v0.1.0` 태그가 발행됐고 이후 `UpdateRepo`/`ApplyProtectedBranches` 추가와 함께 `pkg/github/v0.2.0`으로 다시 태그됐다(`go.mod`가 그때마다 태그 버전을 `require`. 오버레이 자체는 계속 유지 — SDK 쪽 변경을 로컬에서 바로 반영하기 위함).
- ~~`pr reopen`이 없다~~ — SDK가 `ReopenPullRequest`를 추가하며(`pkg/github/v0.4.0`) `pr reopen <number>` 커맨드로 구현 완료.
- ~~PR 병합 실행이 없다~~ — SDK가 `MergePullRequest`를 추가하며(`pkg/github/v0.4.0`) `pr merge <number>` 커맨드로 구현 완료.
- ~~GitHub Actions 조회가 없다~~ — SDK가 `workflow.go`를 추가하며(`pkg/github/v0.3.0`) `workflow list`/`run list`/`run view`/`run jobs`/`run job` 커맨드로 구현했고, 이후(`pkg/github/v0.7.0`, 2026-07-22) `run rerun`/`run cancel`/`run job rerun`/`run job log`도 추가했다. 트리거·워크플로 켜기/끄기·저장소 변수·Actions 권한은 go-github 직접 호출로 구현했다(위 「workflow / run」). Release, Organization/Team 관리는 여전히 SDK README에 명시된 범위 밖이라 다루지 않는다.

## 비자명한 설계 결정

- **커맨드 명명은 GitLab 용어(`project`/`mr`)가 아니라 GitHub 고유 용어(`repo`/`pr`)를 따른다**: `go-gitlab-cli`와 명령어를 억지로 맞추기보다, GitHub 사용자에게 익숙한 공식 CLI(`gh`)의 명명 체계(`gh repo`, `gh pr`, `gh issue`)를 따르는 것이 사용성 면에서 낫다고 판단했다. 내부 구조(디렉토리 레이아웃, config 우선순위, 에이전트 모드, 출력 포매터)는 `go-gitlab-cli`를 그대로 따르지만, 사용자가 직접 타이핑하는 커맨드 이름은 GitHub 생태계 관례를 우선했다.
- **`--project`/`--group` 이중 스코프 분기가 전혀 없다**: `pkg/github`에 조직(org) 전체 이슈/PR을 한 번에 조회하는 API도, 그룹 라벨 개념도 없다. 모든 리소스가 `--repo`(단일 저장소) 하나로만 스코프된다 — `go-gitlab-cli`의 `resolveScope()`/`mr list`의 project-or-group 분기에 대응하는 로직 자체를 만들지 않는다.
- **`issue comment`와 `pr comment`를 별개 커맨드 트리로 둔다(단일 `comment` 패키지로 통합하지 않음)**: GitHub 내부적으로는 PR 대화형 댓글이 이슈 댓글과 완전히 같은 API(`pkg/github/pr_comment.go`가 `issue_comment.go`에 위임)이지만, `gh issue comment`/`gh pr comment`처럼 사용자에게는 서로 다른 리소스로 보여주는 편이 직관적이라고 판단했다. `go-gitlab-cli`가 `comment`(MR 전용, 최상위)와 `issue comment`(중첩)를 역사적 이유로 비대칭하게 뒀던 것과 달리, 이 프로젝트는 처음부터 만드는 것이므로 `issue comment`/`pr comment` 둘 다 중첩 서브커맨드로 대칭을 맞췄다.
- **`discussion`이 아니라 `pr review`**: `go-gitlab-cli`의 `discussion`(최상위 패키지)에 대응하지만, GitHub API 자체가 이 기능을 Pull Request 리소스 하위(`PullRequestsService.ListComments/CreateReview`)에 두고 있어 `pr` 아래 중첩 서브커맨드로 배치했다. `resolve`가 없는 이유는 위 "현재 구현 한계" 참고.
- **`webhook apply`를 독립 커맨드로 노출한다**: `go-gitlab-cli`는 `webhook`을 노출하지 않고 `project create`/`update` 내부에서만 적용했다 — `project update`가 있어 언제든 재적용할 방법이 있었기 때문이다. 이 CLI는 `repo update`가 SDK 미제공으로 없으므로, 저장소 생성 이후에 webhook을 추가/재적용할 유일한 방법으로 `webhook apply`를 독립 커맨드로 뒀다(사용자 확인 필요 — 구현 단계에서 재확인).
- **`pr delete`/`issue delete`는 "거부 스텁"이 아니라 "커맨드 자체가 없음"으로 처리한다**: `go-gitlab-cli`는 GitLab API에 실제로 존재하는 삭제 엔드포인트를 SDK가 의도적으로 빼서 "있지만 항상 거부"하는 스텁(`project delete`/`group delete`/`mr delete`/`label delete`)과, API 자체가 없어서 커맨드를 만들지 않은 경우(`comment delete`/`issue delete`)를 구분했다. 이 프로젝트도 동일한 구분을 따른다: `repo delete`/`label delete`는 GitHub API에 실제로 존재하므로(SDK가 정책상 뺌) 거부 스텁으로 노출하고, `pr delete`(GitHub API 자체에 없음)/`issue delete`(REST에 없음)/`comment delete`(SDK 미제공)는 커맨드 자체를 만들지 않는다.
- **`pr review create`의 인라인 댓글 입력 형식은 `--comment path:line:body` 반복 지정으로 확정했다**: `pkg/github.CreateReviewInput.Comments`는 `[]ReviewCommentInput{Path, Line, Body}` 구조라 CLI 플래그로 여러 개를 반복 입력받아야 한다. `--comment-file`(JSON/YAML 파일로 일괄 지정) 방식도 후보였으나, 구현을 단순하게 유지하기 위해 반복 플래그(`pflag.StringArray`)만 우선 지원한다 — 파일 기반 입력이 실제로 필요해지면 별도로 추가한다.
- **`pr reopen`이 원래 없었던 이유(2026-07-13 추적)**: "`pr.go`가 `mr.go`와 대칭을 맞추느라 Reopen을 만들지 않았다"고 적혀 있었지만, 그 "대칭"의 원출처를 추적하니 `go-gitlab-cli`가 처음부터 `mr merge`/`mr reopen`을 구현한 적이 없었던 근거 없는 공백이 SDK 이관 때 유지된 뒤 `pkg/github`에 "대칭 유지" 명분으로 재생산된 것이었다(SDK `docs/design.md`의 "비자명한 설계 결정" 참고, `go-gitlab-cli`도 2026-07-13 동일한 이유로 `mr reopen`/`mr merge`를 추가함). 즉 삭제 미제공처럼 의도적인 정책이 아니라 답습된 공백이었다 — SDK가 `ReopenPullRequest`/`MergePullRequest`를 채운 뒤 이 저장소도 `pr reopen`/`pr merge`로 채웠다.
- **`pr merge`가 이 저장소 최초의 확인 프롬프트 사용처가 된 이유**: `cliutil.Confirm`이 지금까지 없었던 것은 "필요한 곳이 없어서"였지 설계 원칙이 아니었다(`docs/design.md`의 컴포넌트 표에 명시). PR 병합은 GitHub에 취소 API가 없어 되돌릴 수 없는 유일한 커맨드라, `go-gitlab-cli`의 `mr close`/`mr merge` 확인 프롬프트 패턴(`--yes`로 skip, `--agent`면 자동 skip)을 그대로 이식했다.
- **`workflow`/`run` 두 최상위 커맨드로 분리한 이유**: 이 저장소는 "커맨드 명명은 GitHub 고유 용어를 따른다"는 원칙을 처음부터 갖고 있었다(위 참고). 공식 `gh` CLI가 워크플로우 정의(`gh workflow`)와 실행(`gh run`)을 서로 다른 최상위 커맨드로 노출하는 것이 정확히 이 구분과 일치해, 하나의 `workflow` 패키지 아래 몰아넣지 않고 그대로 따랐다. `go-gitlab-cli`의 `pipeline`(파이프라인+job을 한 패키지에 몰아 넣음)과 다른 이유는 GitLab에는 "워크플로우 정의"에 해당하는 개념 자체가 없어(파이프라인=실행 하나뿐) 나눌 대상이 없었기 때문이다.
- **`prResult`/`issueResult`의 `Body`는 `view`에서만 채운다(2026-07-15)**: `go-gitlab-cli`의 `mrResult`/`issueResult`와 동일한 공백이 이 저장소에도 그대로 있었다 — `list`/`view`가 공유하는 `prResult`/`issueResult` 구조체에 애초에 `Body` 필드가 없어 `pr view`/`issue view`가 본문을 전혀 반환하지 못했다(AI 에이전트가 PR/이슈 내용을 조회할 수 없는 문제로 발견, `go-gitlab-cli`와 동시에 수정). 필드를 추가하되 `newPRResult`/`newIssueResult`(list에서도 호출됨)에는 채우지 않고, `view.go`에서 `result.Body = p.GetBody()`로 별도 대입한다 — list의 JSON 출력이 항목마다 긴 본문을 포함해 불필요하게 커지는 것을 막기 위함이다.
- **`run job`을 파괴적으로 독립 서브그룹으로 재구성한 이유(2026-07-22)**: `go-gitlab-cli`의 `pipeline job` 재구성과 짝을 맞췄다. 파이프라인/워크플로우 장애 대응 중 job 재시도·로그 조회가 이 CLI로 안 돼 GitLab REST API를 curl로 우회하던 문제가 SDK 세션에서 먼저 확인됐고, GitHub 쪽도 동일한 공백이 있었다. SDK(`pkg/github`)가 `RerunWorkflowJob`/`GetWorkflowJobLogsURL`/`RerunFailedWorkflowJobs`/`CancelWorkflowRun`을 추가하며(`pkg/github/v0.7.0`) job 단위 액션이 4개(view/list/rerun/log)로 늘어, 기존 `run job <job-id>`/`run jobs <id>`를 `run job view`/`run job list`로 옮기는 파괴적 변경까지 감수하고 독립 서브그룹으로 재구성했다(사용자가 직접 선택).
- **`run job log`이 URL이 아니라 로그 내용을 바로 출력**: SDK의 `GetWorkflowJobLogsURL`은 presigned URL만 반환한다(GitHub Actions 로그 API 자체가 내용을 직접 안 주고 302 리다이렉트만 주기 때문). 이 CLI는 그 URL을 `net/http`로 직접 GET해 내용을 읽어 `jobLogResult.Content`에 담아 출력한다 — `go-gitlab-cli`의 `pipeline job trace`(로그 내용을 바로 출력)와 실사용 경험을 맞추기 위해서다. `webhook apply`가 API 호출 결과를 CLI 레이어에서 사람이 읽기 좋은 메시지로 가공하는 것과 같은 맥락 — "SDK는 얇게, CLI가 실사용 가치를 더한다."
- **`run rerun`/`run cancel`/`run job rerun`이 무반환 API를 감쌀 때 전용 결과 타입을 만들지 않음**: `RerunFailedWorkflowJobs`/`CancelWorkflowRun`/`RerunWorkflowJob`은 값을 반환하지 않는다. `go-gitlab-cli`의 `discussion resolve`가 쓰는 `deleteResult{Message}` 패턴 대신, 이 저장소에 이미 있던 `webhook apply`의 관례(`cliutil.WriteResult(..., fmt.Sprintf("..."), nil)`로 포맷된 문자열을 그대로 넘김, 별도 타입 없음)를 따랐다 — 같은 저장소 안의 기존 관례를 cross-repo 패턴보다 우선했다.
- **취소(Cancel)에 확인 프롬프트가 없는 이유**: SDK(`go-integrations-sdk`) 세션에서 이미 "취소는 재시도로 되돌릴 수 있어 삭제처럼 비가역적이지 않다"는 판단이 사용자 확인을 거쳤다(SDK `docs/design.md` 참고). 이 저장소도 동일한 판단을 그대로 따라 `pr merge`(되돌릴 수 없음)와 달리 `--yes` 프롬프트를 두지 않았다.
- **SDK 의존성을 `v0.5.0` → `v0.7.0`으로 갱신 (워크플로우 재시도·취소·로그)**: SDK 저장소에서 `pkg/github/v0.6.0`(이슈·MR·워크플로우 목록 조회 since 필터, 이 저장소가 아직 받지 않은 상태였음)·`v0.7.0`(재시도·취소·로그) 태그가 순서대로 발행된 뒤 `go get`으로 최신 태그까지 한 번에 갱신했다.

## 공유 표준

- 저자 블록, 에러 처리, 테스트 방식 등은 `~/.claude/guidelines/go.md`/`~/.claude/guidelines/go-cli.md`의 공통 지침을 따른다.
- CLI 프레임워크는 `go-gitlab-cli`와 동일하게 `cobra`+`pflag`+`viper` 고정.
- GitHub API 클라이언트는 `github.com/google/go-github/v69`를 사용한다 — `internal/cli` 레이어가 결과 뷰(`repoResult`, `issueResult`, `prResult` 등) 생성에 go-github의 타입(`*github.Repository`, `*github.Issue`, `*github.PullRequest` 등)을 직접 참조하므로, SDK를 통한 간접 사용과 별개로 go.mod의 직접 의존성으로도 유지한다(`go-gitlab-cli`가 `xanzy/go-gitlab`을 동일하게 직접 의존하는 것과 같은 이유).
- 빌드 스크립트(`build.sh`, `.gitmessage.txt`)는 `go-gitlab-cli`의 것을 거의 그대로 이식했다(CI는 이후 GitHub Actions로 옮겼다)(바이너리명·환경변수 접두사만 치환).
