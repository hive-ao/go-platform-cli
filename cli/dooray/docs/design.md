# go-dooray-cli 설계 문서

## 개요

`go-dooray-cli`는 Dooray REST API를 대상으로 프로젝트·태그·업무(포스트)·댓글·위키·메신저·회원·조직을 터미널에서 조회·등록·수정하는 CLI다. 사람이 직접 사용하는 대화형 모드와 AI 에이전트(n8n, Claude Code 등)가 자동화 워크플로우에서 호출하는 비대화형 모드를 모두 지원한다. `go-gitlab-cli`(`/Users/sk.choi/develop/devtools/go-gitlab-cli`)의 Cobra + AI 에이전트 모드 패턴을 참고해 설계했다.

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈명(레포) | `go-dooray-cli` |
| 설치 바이너리명 | `dooray-cli` |
| 언어 | Go |
| Dooray API | REST API (일반) + Admin API (조직 전체 회원/조직 조회 전용) |
| 설정 파일 | `~/.config/dooray-cli/config.yaml` |
| 출력 형식 | human-readable(기본), JSON(`--json`), YAML(`--yaml`) |

## 운영 환경·제약

- 로컬에서 직접 실행하는 CLI 도구 (서버·데몬 없음)
- AI가 문서를 작성하고 두레이에 등록·수정하거나, 업무/위키/메신저를 조회·관리하는 용도로 사용
- Dooray REST API 호출 후 결과를 stdout에 출력 (일반 모드: human/JSON/YAML, 에이전트 모드: JSON 고정)
- Dooray REST API 자체의 한계(프로젝트 수정 불가, 태그 수정·삭제 불가, 업무 삭제 불가, 조직 전체 회원 자유조회 불가 등)가 커맨드 설계에 직접 반영된다 — 자세한 내용은 `/Volumes/Develop/workspace/devtools/docs/apis/dooray-api-reference.md` 참고
- 회원/조직 전체 조회(`member list`/`get`, `organization list`)만 별도의 **Admin API**(다른 호스트·토큰 체계)를 사용한다
- CI는 GitHub Actions(`.github/workflows/ci.yml`)다. `push`/`pull_request`마다 `go vet`·`go test`·`go build`를 돌고, 태그(`v*`) push 시에는 darwin arm64/amd64 바이너리를 GitHub Release로 발행한다(`dooray-cli-darwin-arm64`·`dooray-cli-darwin-amd64`). 기존 `.gitlab-ci.yml`은 GitLab 시절 설정이라 남아 있을 뿐 현재 CI는 아니다.
- **비공개 SDK 인증은 `SDK_GITHUB_TOKEN`으로 한다**: SDK(`github.com/hive-ao/go-integrations-sdk`)가 hive-ao 비공개 저장소라 CI의 `go` 명령 전에 `GOPRIVATE=github.com/hive-ao/*`와 `git config --global url."https://x-access-token:${SDK_GITHUB_TOKEN}@github.com/hive-ao/".insteadOf "https://github.com/hive-ao/"`를 설정한다. `SDK_GITHUB_TOKEN`은 이 저장소의 Actions 시크릿(또는 조직 시크릿)이며, GitHub Actions 기본 `GITHUB_TOKEN`은 다른 private 저장소를 읽지 못해 별도 토큰이 필요하다. 로컬은 `gh auth login` 자격증명으로 충분하다.

---

## 디렉토리 구조

```
go-dooray-cli/
├── cmd/
│   └── main.go                       진입점. os.Exit(cli.Execute()) 한 줄
├── internal/
│   ├── cli/
│   │   ├── root.go                   Cobra 루트 커맨드, 글로벌 플래그, 서브커맨드 등록
│   │   ├── cliutil/
│   │   │   ├── agent.go              WriteResult() — 에이전트 모드 JSON 성공 봉투
│   │   │   ├── error.go              PrintAgentError()/ExitCode()/classify() — 에러 분류
│   │   │   ├── detect.go             ResolveAgentMode() — RunE 진입 전 에이전트 모드 사전 판별
│   │   │   ├── confirm.go            Confirm() — y/N 확인 프롬프트 (실제 삭제 커맨드에서 공유)
│   │   │   ├── project.go            ProjectCode() — --project 플래그/DOORAY_CLI_PROJECT 해석
│   │   │   ├── registry.go           RegistryPath() — --registry 플래그/config 해석
│   │   │   ├── resolve.go            ResolveProject()/ResolveWikiHomePage() — 캐시 경유 조회
│   │   │   └── admin.go              RequireAdminClient() — Admin API 토큰 검증 후 클라이언트 생성
│   │   ├── project/                  project list/get/create/update(stub)
│   │   ├── tag/                      tag list/get/create/update(stub)/delete(stub)/group update
│   │   ├── post/                     post list/get/create/update/delete(stub)/tag set/workflow/done
│   │   │   └── comment/              post comment list/get/create/update (delete 없음 — SDK 삭제 미제공)
│   │   ├── wiki/                     wiki list/get/create/update (delete 없음 — SDK 삭제 미제공)
│   │   │   └── comment/              wiki comment list/get/create/update (--project 불필요, delete 없음)
│   │   ├── messenger/                messenger send/dm
│   │   │   └── channel/              messenger channel list/members
│   │   ├── member/                   member me/list/get
│   │   ├── organization/             organization list
│   │   ├── cache/                    cache clear
│   │   └── config/                   config init(연결·회사 Admin 저장)/profile list
│   ├── config/
│   │   ├── config.go                 Config 구조체 (mapstructure 태그), defaultConfig()
│   │   └── resolve.go                Load(flags) — viper 기반 병합 (Flag > Env > yaml)
│   ├── cache/
│   │   └── cache.go                  임시 TTL 캐시 (project/wiki 조회 결과)
│   ├── registry/
│   │   └── registry.go               영구 등록 이력 (post/wiki create → update 매핑)
│   ├── mdparse/
│   │   └── mdparse.go                MD 파일 → subject + body 추출
│   └── output/
│       ├── formatter.go              human/JSON/YAML 출력
│       └── table.go                  Tabler 인터페이스 기반 테이블 렌더러
├── docs/
│   ├── design.md                     이 문서
│   └── work-20260703.md              작업 계획·진행 상태
├── changelog/
├── config.yaml.example
├── go.mod / go.sum
├── build.sh
├── README.md
└── CHANGELOG.md
```

### 폴더별 역할 원칙

Go 공통 지침(`~/.claude/guidelines/go.md`)을 따른다: `cmd/`는 진입점만, `internal/cli/`는 플래그 파싱 + Dooray API 클라이언트·`internal/output` 위임. 도메인 하나당 패키지 하나(`project`, `tag`, `post`, `wiki`, `messenger`, `member`, `organization`, `cache`) + 공용 헬퍼를 모은 `cliutil`.

Dooray API 클라이언트는 더 이상 이 저장소 안에 없다 — `github.com/hive-ao/go-integrations-sdk/pkg/dooray`(외부 SDK)를 사용한다(2026-07-09 전환). 기존 `internal/dooray/`가 제공하던 `Client`/`AdminClient`와 프로젝트·태그·업무·댓글·위키·메신저·회원 메서드는 이름 그대로 SDK에 있다. 단, SDK는 삭제(Delete) 기능을 정책상 제공하지 않아 `post comment delete`/`wiki delete`/`wiki comment delete` 3개 커맨드는 이 전환과 함께 완전히 제거했다(스텁으로 남기지 않음 — 사용자 확인, 2026-07-09). SDK의 API 상세는 `go-integrations-sdk` 저장소의 `pkg/dooray/README.md`를 참고한다.

---

## 컴포넌트 역할과 현재 상태

| 컴포넌트 | 역할 | 상태 |
|---|---|---|
| `cmd/main.go` | 진입점 | 완료 |
| `internal/cli/root` | 루트 커맨드, 글로벌 플래그, 서브커맨드 등록 | 완료 |
| `internal/cli/cliutil` | 에이전트 모드, 에러 분류, 확인 프롬프트, 캐시 경유 조회, Admin 클라이언트 검증 | 완료 |
| `internal/cli/project` | 프로젝트 목록/상세/생성 | 완료 (수정은 API 미지원 stub) |
| `internal/cli/tag` | 태그 목록/상세/생성, 태그그룹 수정 | 완료 (수정·삭제는 API 미지원 stub) |
| `internal/cli/post` | 업무 목록/상세/등록/수정, 태그 지정, 워크플로 변경, 완료 처리 | 완료 (삭제는 API 미지원 stub) |
| `internal/cli/post/comment` | 업무 댓글 목록/상세/등록/수정 | 완료 (delete 없음 — SDK 삭제 미제공) |
| `internal/cli/wiki` | 위키 페이지 목록/상세/등록/수정 | 완료 (delete 없음 — SDK 삭제 미제공) |
| `internal/cli/wiki/comment` | 위키 댓글 목록/상세/등록/수정 | 완료 (delete 없음 — SDK 삭제 미제공) |
| `internal/cli/drive`(+`file`/`folder`/`sharedlink`) | 드라이브·파일 목록/상세/업로드/다운로드/버전갱신/이름변경/복사/이동, 폴더 생성, 공유링크 생성/목록/상세/수정 | 완료(2026-09-08, `go build`/`go vet` 통과). SDK 실 토큰 라이브 검증 전(`docs/tasks/20260908-dooray-drive-cli.md`) — file 영구삭제·공유링크 삭제는 SDK 삭제 미제공 stub 없음 |
| `internal/cli/messenger` | 채널 메시지 전송, DM, 채널 목록/참여자 조회 | 완료 |
| `internal/cli/member` | 내 정보, 조직 전체 회원 목록/상세(Admin API) | 완료 |
| `internal/cli/organization` | 테넌트 하위 조직 목록(Admin API) | 완료 |
| `internal/cli/cache` | 캐시 초기화 | 완료 |
| `internal/cli/config` | `config init`(프로필·`admins.<테넌트>` 저장, 옛 파일 이관)·`config profile list` | 완료(v0.5.0) |
| `internal/config` | YAML 로드 + viper 우선순위 병합, 프로필 선택·회사 Admin 해석 | 완료 |
| `internal/cache` | 임시 TTL 캐시 | 완료 |
| `internal/registry` | 영구 등록 이력 JSON 저장·조회 | 완료 (스키마 변경 없음) |
| `internal/mdparse` | MD 파일 → subject + body 추출 | 완료 |
| `internal/output` | human/JSON/YAML 출력, 테이블 렌더러 | 완료 |

---

## 설정 (`~/.config/dooray-cli/config.yaml`)

3단계 우선순위로 병합한다.

```
CLI 플래그 옵션 > 환경변수(DOORAY_CLI_*) > config.yaml
```

### config.yaml 전체 스키마

`config init`이 쓰는 모양이다. 옛 모양(`dooray.host/token/adminToken` 단일 계정, `profiles.<이름>.adminToken`)도 그대로 읽힌다.

```yaml
default:
  profile: work                         # 기본 프로필 이름 (하이브가 읽고 고치는 키)

profiles:                               # 연결(API 토큰) 여럿. 각 프로필은 dooray.*를 물려받지 않는다
  work:
    host: https://api.dooray.com
    token: "tenantA:workToken"          # 회사ID(":" 앞)가 Admin을 고르는 열쇠
    web: https://xxx.dooray.com         # 선택, 등록/수정 후 링크 출력
    fileHost: ""                        # 선택, 생략 시 SDK가 host에서 유도

admins:                                 # 회사(테넌트)당 Admin 하나 — 같은 회사 프로필이 함께 쓴다
  tenantA:
    adminToken: "…"
    adminHost: https://admin-api.dooray.com   # 선택, 기본값

dooray:
  registry: /path/to/registry.json      # 선택, 기본 ~/.config/dooray-cli/registry.json

output:
  format: human                         # human | json | yaml

agent:
  enabled: false                        # true면 --agent 없이도 항상 에이전트 모드

cache:
  path: /path/to/cache.json             # 선택, 기본 ~/.config/dooray-cli/cache.json
  ttl_minutes: 1440                     # 기본 24시간
```

### 연결 프로필과 회사 Admin

`profiles.<이름>.{host,token,web,fileHost}` + `default.profile`(기본 프로필). 선택 순서 `--profile` → `DOORAY_CLI_PROFILE` → `default.profile` → `dooray.profile`(옛 키) → `default`. `Load`가 선택된 프로필 값과 해석된 Admin을 `cfg.Dooray`에 채우므로 명령 코드는 그대로 `cfg.Dooray.*`를 읽는다(`cfg.Active`가 선택된 이름).

- `profiles`가 없거나 `profiles.default`가 없으면 `dooray.*` 자체가 프로필 `default`다 — 옛 파일 동작 불변.
- 프로필에 없는 필드는 `dooray.*`로 채우지 않는다. `--host`·`--token`·`DOORAY_CLI_HOST/TOKEN`이 선택된 프로필 값을 덮고, 테넌트는 덮은 뒤의 token에서 뽑는다.
- **Admin 해석**(고른 프로필 기준): 테넌트 = token의 첫 `:` 앞. `admins.<테넌트>` → 그 프로필의 `adminToken/adminHost`(v0.4.x) → 프로필이 `default`이고 `profiles.default`가 없을 때 `dooray.adminToken/adminHost`.
- 없는 프로필은 `config.ProfileError` → exit 5, `--agent` code 400.
- 캐시·레지스트리: `default`는 `cache.json`·`registry.json`, 그 외는 `cache-<이름>.json`·`registry-<이름>.json`(`cliutil.profilePath`). 명시 경로(`cache.path`·`dooray.registry`·`--registry`)는 그대로 쓴다. 프로필 이름은 `[A-Za-z0-9._-]`만 파일명에 허용.
- `config profile list`는 NAME·HOST·TENANT·ADMIN(있음/없음)·DEFAULT를 낸다. JSON 필드 `name`·`host`·`default`는 그대로 두고 `tenant`·`admin`을 더했다 — go-mcp-server `dooray-mcp`의 `profile_list`가 이 출력을 그대로 넘긴다.

### `config init` — 하이브 연결 규약

하이브 연결 화면(init 방식)이 부르는 쓰기 명령이다. 계약: `dooray-cli config init [--profile NAME] [--host URL] [--web URL] [--admin-host URL]`, 비밀값은 env `DOORAY_CLI_INIT_TOKEN`·`DOORAY_CLI_INIT_ADMIN_TOKEN`으로만(값이 있을 때만 온다).

- API 토큰 env가 비면 TTY면 숨김 입력, 비TTY면 오류 — 단 그 프로필에 token이 이미 있으면 그대로 둔다.
- Admin 테넌트 키: Admin 토큰이 `X:…`면 X, 아니면 API 토큰의 테넌트. 둘이 다르면 오류(다른 회사 Admin을 섞지 않는다).
- `profiles.<NAME>`과 `admins.<테넌트>`만 고친다. Admin을 새로 쓰면 그 프로필의 옛 `adminToken/adminHost`를 지운다. `default.profile`은 비어 있을 때만 채운다.
- 옛 단일 파일이면 먼저 `profiles.default`·`admins.<테넌트>`로 이관하고 원본을 `config.yaml.bak-<YYYYMMDDHHMMSS>`로 백업한다 — 하이브는 `profiles` 없는 파일에서 계정을 0개로 본다.
- `gopkg.in/yaml.v3` 노드 단위로 고쳐 다른 키·주석을 보존하고 권한 600으로 쓴다(viper `WriteConfig`는 키와 주석을 잃는다). 토큰 값은 출력·오류에 넣지 않는다.

### 환경변수 매핑

| 환경변수 | 대응 config 키 |
|---|---|
| `DOORAY_CLI_PROFILE` | `default.profile` (선택 프로필) |
| `DOORAY_CLI_INIT_TOKEN` · `DOORAY_CLI_INIT_ADMIN_TOKEN` | `config init` 입력 전용 — 다른 명령은 읽지 않는다 |
| `DOORAY_CLI_HOST` | 선택된 프로필의 `host`를 덮음 |
| `DOORAY_CLI_TOKEN` | 선택된 프로필의 `token`을 덮음 |
| `DOORAY_CLI_OUTPUT` | `output.format` |
| `DOORAY_CLI_AGENT_MODE` | `agent.enabled` |
| `DOORAY_CLI_PROJECT` | `--project` 플래그 대체 (저장값 아님) |

Admin API(`adminHost`/`adminToken`)는 런타임 환경변수·플래그 없이 config.yaml(`admins.<테넌트>`)로만 읽는다 — 넣는 길은 `config init`뿐이다.

---

## 컴포넌트 간 데이터 흐름

```
[CLI Layer]  internal/cli/{project,tag,post,wiki,messenger,member,organization,cache}
      │  (파싱된 플래그 + 위치 인자)
      ▼
[Config Resolver]  internal/config/resolve.go (viper)
  우선순위: Flag > Env(DOORAY_CLI_*) > config.yaml
      │
      ├──────────────────────────────────────────────┐
      ▼                                               ▼
[Cache]  internal/cache + cliutil.ResolveProject/    [일반 조회/쓰기]
         ResolveWikiHomePage                          바로 아래로
  project code → {id, wikiId, wikiHomePageId}
  TTL 만료/--refresh 시에만 API 재조회
      │
      ▼
[API Client]  (외부 SDK: github.com/hive-ao/go-integrations-sdk/pkg/dooray)
  dooray.Client (일반 API, dooray.host/token)
  dooray.AdminClient (Admin API, dooray.adminHost/adminToken)
      │
      ▼
[Output Formatter]  internal/output
  human(테이블)/JSON/YAML, 에이전트 모드는 JSON 봉투로 감쌈
```

---

## 커맨드 개요 (외부 인터페이스)

전체 커맨드·플래그 목록은 [`README.md`](../README.md)를 참고한다. 여기서는 아키텍처 관점의 규칙만 기록한다.

### 글로벌 플래그

```
--config string       설정 파일 경로 (기본값: ~/.config/dooray-cli/config.yaml)
--host string         Dooray API 호스트 (config 오버라이드)
--token string        API 토큰 (config 오버라이드)
--registry string     레지스트리 파일 경로 (config 오버라이드)
--project string      대상 프로젝트 코드
--json / --yaml       출력 형식 지정
--agent               AI 에이전트 모드 (프롬프트 없음, JSON 출력)
--refresh             프로젝트/위키 캐시를 무시하고 강제로 다시 조회
```

### `--project`는 persistent 플래그, `<code>`는 positional — 도메인별로 다름

- `project` 커맨드(list/get/create)는 프로젝트 자체가 명령의 주어이므로 `project get <code>`처럼 **위치 인자**로 받는다.
- `tag`/`post`/`wiki` 커맨드는 프로젝트가 부차적인 범위 지정자이므로 **`--project` 플래그**로 받는다.
- `wiki get`/`wiki comment *`는 `--project`가 아예 필요 없다 — 아래 "비자명한 설계 결정" 참고.

---

## 캐싱

`internal/registry`(영구 등록 이력, post/wiki `create` → `update` 매핑)와 `internal/cache`(임시 TTL 캐시)는 목적이 다르다.

- **레지스트리**: `post create`/`wiki create` 성공 시 `{프로젝트코드}:{파일경로}` 키로 postId/wikiId+pageId를 저장. `update`에서 `--id` 생략 시 조회. 절대 자동 만료·삭제되지 않는다.
- **캐시**: 프로젝트 코드 → `{id, wikiId, wikiHomePageId}`를 TTL(기본 24시간) 기반으로 저장. 거의 모든 명령이 반복 조회하는 "프로젝트 코드→ID" 해석과, `wiki create`(parent 생략 시)가 매번 다시 계산하던 "위키 홈페이지 ID" 조회를 캐싱해 API 호출을 줄인다. 언제 지워도 안전하다(`cache clear`).

캐시 미스/오류는 항상 API 폴백으로 처리되어 명령 실패로 이어지지 않는다. `--refresh`로 캐시를 무시하고 강제로 다시 조회한 뒤 캐시를 갱신할 수 있다.

---

## AI 에이전트 모드

### 활성화 우선순위

1. `--agent` 플래그
2. `DOORAY_CLI_AGENT_MODE=true` 환경변수
3. `config.yaml`의 `agent.enabled: true`

### JSON 출력 구조

성공:
```json
{ "status": "success", "data": { }, "meta": { "total": 42, "page": 0, "per_page": 20 } }
```

오류:
```json
{ "status": "error", "error": { "code": 404, "message": "project \"DEV2\" not found" } }
```

### Exit Code

```
0  성공
1  일반 오류 (분류 불가, 자체 검증 오류 등)
2  인증 오류 (401)
3  권한 없음 (403)
4  리소스 없음 (404)
5  입력 오류 (400)
6  네트워크/타임아웃 오류
7  충돌 (409)
8  rate limit (429)
```

`error.code`는 `*dooray.APIError`에서 추출한 HTTP 상태 코드를 그대로 담는다. Dooray API까지 가지 못한 자체 검증 오류(예: `--project` 미지정)는 코드를 알 수 없으므로 `1`로 채운다.

### 확인 프롬프트와 에이전트 모드

(과거 기록) `post comment delete`/`wiki delete`/`wiki comment delete`는 실제 데이터를 영구 삭제하는 커맨드라 y/N 확인 프롬프트(`--yes`/에이전트 모드 시 자동 skip)를 뒀었다. go-integrations-sdk 전환(2026-07-09)으로 SDK가 삭제 기능을 제공하지 않게 되면서 이 3개 커맨드와 확인 프롬프트 헬퍼(`cliutil.Confirm`)를 함께 제거했다 — 아래 "삭제·수정 제약" 참고.

---

## 삭제·수정 제약 (Dooray API 미지원)

| 커맨드 | 상태 |
|---|---|
| `project update` | stub, 항상 거부 — API 없음 |
| `tag update` | stub, 항상 거부 — API 없음 (태그그룹 mandatory/selectOne만 `tag group update`로 가능) |
| `tag delete` | stub, 항상 거부 — API 없음 |
| `post delete` | stub, 항상 거부 — API 없음 (`post done`으로 완료 처리만 가능) |
| `project delete` | 커맨드 자체를 두지 않음 — 애초에 요청 범위 밖 |
| `organization get` | 커맨드 자체를 두지 않음 — Admin API에 단일 조직 상세 조회 API가 없음 |

근거는 `/Volumes/Develop/workspace/devtools/docs/apis/dooray-api-reference.md`를 참고한다.

위 표는 **Dooray REST API 자체에 엔드포인트가 없는** 경우다. 아래는 이와 달리 **Dooray API는 지원하지만 SDK(go-integrations-sdk)가 정책상 감싸지 않는** 경우다 — 성격이 달라 별도 표로 둔다.

| 커맨드 | 상태 |
|---|---|
| `post comment delete` | 커맨드 자체를 두지 않음(2026-07-09 SDK 전환 시 완전 제거, 스텁 아님) — Dooray API는 삭제를 지원하지만 SDK가 삭제 기능을 제공하지 않음 |
| `wiki delete` | 위와 동일 |
| `wiki comment delete` | 위와 동일 |
| `drive file delete`(영구삭제) | 커맨드 자체를 두지 않음(2026-09-08, 처음부터 미구현) — Dooray API는 지원하지만 SDK가 제공하지 않음. 휴지통 "이동"은 `drive file move --dest-folder-id trash`로 가능(삭제가 아니라 되돌릴 수 있는 이동) |
| `drive shared-link delete` | 위와 동일 |

---

## 현재 구현 한계

- 위키 첨부 파일 업로드/다운로드 미지원
- 메신저 메시지 수정/삭제, 쓰레드, 채널 생성/멤버 초대·제거 미지원 (원래 요청 범위 밖)
- `post list`의 필터는 태그/워크플로/제목/정렬만 지원 — 담당자·마일스톤·날짜 필터는 미구현
- 프로젝트 목록 캐시는 프로젝트 코드→ID/위키ID/위키홈페이지ID만 대상. 태그 목록 등은 캐싱하지 않음 (호출 빈도가 낮아 이득이 적다고 판단)
- 오류 시 stderr 출력 후 exit, 재시도 로직 없음 (429 rate limit도 사용자가 직접 재시도해야 함)
- 드라이브(2026-09-08 신규, 의존성 `pkg/dooray v0.7.0`): 읽기 전용 커맨드는 실 Dooray 토큰으로 라이브 검증 완료(`docs/tasks/20260908-dooray-drive-cli.md`) — 그 과정에서 SDK의 파일 업로드/다운로드 URL 버그를 실제로 재현해 SDK 쪽에서 수정했다. 업로드·이름변경·이동·복사·폴더생성·공유링크 같은 쓰기 커맨드는 실 토큰 테스트를 아직 하지 않았다(사용자가 보류 결정). 멀티파트 업로드 필드명 등은 SDK가 확정한 형태를 그대로 따른다. `drive folder create`는 Dooray API 자체가 부모 폴더 ID를 요구해 드라이브 루트에 만들려면 먼저 `drive file list`로 루트 폴더 ID(subType=root)를 조회해야 한다 — 축약 커맨드 없음.

---

## 비자명한 설계 결정

- **stdlib `flag` → Cobra + viper 전환**: 기존 4개 명령(`post`/`put`/`wiki-post`/`wiki-put`)짜리 도구를 프로젝트/태그/업무/댓글/위키/메신저/회원/조직을 아우르는 다중 도메인 CLI로 확장하면서, `go-gitlab-cli`가 이미 검증한 AI 에이전트 UX 패턴(`--agent`, JSON 봉투, exit code 분류)을 그대로 재사용하기 위해 Cobra 서브커맨드 트리로 전환했다. 기존 명령어는 `post create`/`post update`/`wiki create`/`wiki update`로 breaking rename됐다(사용자 동의).
- **API가 지원하지 않는 기능은 "존재하되 항상 거부" stub으로 통일**: `project update`/`tag update`/`tag delete`/`post delete`는 `--help`에 노출하되 `RunE`가 네트워크 호출 전에 이유를 설명하며 즉시 거부한다. `go-gitlab-cli`의 `project delete` stub(API는 있지만 안전을 위해 호출하지 않음)과 동기는 다르지만(Dooray는 API 자체가 없음), "왜 없지?"라는 혼란을 없애는 효과는 동일하다.
- **SDK가 삭제를 미제공하는 경우는 stub이 아니라 완전 제거**: `post comment delete`/`wiki delete`/`wiki comment delete`는 위 stub들과 달리 Dooray API 자체는 삭제를 지원한다 — 다만 go-integrations-sdk가 정책상 삭제 메서드를 두지 않기로 했다. "API가 없어서 항상 거부"와 "API는 있는데 SDK가 안 감싸서 항상 거부"를 같은 stub 패턴으로 섞으면 사용자가 "정말 안 되는 건지, CLI가 아직 안 만든 건지" 구분할 수 없다고 판단해, 후자는 커맨드 자체를 지워 `--help`에서도 사라지게 했다(사용자 확인, 2026-07-09). 이 판단에 쓰인 `cliutil.Confirm`(y/N 프롬프트) 헬퍼도 다른 호출처가 없어 함께 제거했다.
- **레지스트리와 캐시를 분리**: 레지스트리(영구, 사용자가 등록한 것의 기록)와 캐시(임시, API 호출 절약용)는 무효화 시맨틱이 반대라서 같은 저장소를 공유하면 안 된다고 판단했다. 실패해도 절대 명령을 실패시키지 않는 캐시의 성질(`cache.Load`가 에러를 반환하지 않고 항상 빈 캐시로 폴백)이 이 분리의 핵심이다.
- **`project`는 위치 인자, 나머지는 `--project` 플래그**: `project get <code>`처럼 프로젝트 자체가 명령의 주어인 경우와, `post`/`tag`/`wiki`가 프로젝트를 부차적으로 참조하는 경우를 구분했다. `go-gitlab-cli`의 `project view <group/project>`(위치 인자) vs `mr`/`comment`의 `--project` 플래그와 동일한 구분 기준이다.
- **`wiki get`/`wiki comment *`는 `--project`가 필요 없음**: Dooray가 `GET /wiki/v1/pages/{page-id}`(wiki-id 없이 조회)를 별도로 제공하기 때문이다. `wiki comment` 계열은 이 엔드포인트로 페이지 상세를 한 번 조회해 `wikiId`를 얻은 뒤 댓글 API를 호출한다 — API 호출이 하나 늘지만 `--project` 플래그를 요구하지 않아도 되는 이점이 크다고 판단했다.
- **`post tag set`은 부분 추가/제거가 아니라 전체 교체**: Dooray의 업무 수정 API(`PUT /posts/{post-id}`)는 태그를 포함한 전체 필드를 한 번에 교체하는 구조라 개별 태그 추가/제거 API가 없다. `UpdatePostTags`는 현재 subject/body를 먼저 조회해 그대로 재전송하면서 `tagIds`만 갈아끼운다 — 호출자가 "현재 태그 전체 목록"을 알고 있어야 한다는 뜻이며, 이는 `--help`/README에 명시했다.
- **`post workflow`/`post done`을 분리**: 둘 다 업무 상태를 바꾸지만 Dooray API가 `set-workflow`(임의 워크플로 지정)와 `set-done`(완료 처리 전용)을 별도 엔드포인트로 나눠뒀기 때문에 커맨드도 그대로 나눴다. 원래 체크리스트에는 없었으나 실제 사용 중 필요성이 확인되어 추가했다.
- **Admin API를 별도 `AdminClient` 타입으로 분리**: 일반 API(`dooray.host`/`dooray.token`)와 Admin API(`dooray.adminHost`/`dooray.adminToken`)는 인증 주체와 호스트가 완전히 다른 별개의 API라서, 하나의 `Client`에 두 세트의 인증 정보를 욱여넣지 않고 별도 타입으로 분리했다. HTTP 응답 처리(`doHTTP`)만 공유하고 나머지는 독립적이다. `cliutil.RequireAdminClient`가 토큰 미설정을 네트워크 호출 전에 걸러낸다.
- **`member list`/`get`, `organization list`만 Admin API 사용**: 일반 API(`GET /common/v1/members`)는 이메일 필터가 필수라 조직 전체 자유 조회가 불가능하고, `GET /admin/v1/organizations`(조직 정보)는 애초에 Admin API에만 있다. `member me`는 일반 API(`GET /common/v1/members/me`)로 충분해 Admin 토큰이 필요 없다.
- **`messenger channel members`는 전용 API 없이 채널 목록에서 파생**: Dooray Messenger API에 "채널 멤버 목록"이라는 별도 엔드포인트가 없어, `GET /messenger/v1/channels`(내가 속한 채널 전체, 각 채널의 `participants` 포함)를 조회해 client-side로 원하는 채널 ID만 필터링한다.
- **`FetchPostByNumber`의 파라미터 버그를 수정**: 기존 코드(Cobra 전환 이전부터 존재)가 `postNumberFrom`/`postNumberTo`라는 존재하지 않는 파라미터를 사용해, Dooray가 이를 무시하고 필터링 안 된 기본 목록을 반환하고 있었다 — 우연히 목표 업무가 그 페이지에 있을 때만 "성공"하는 상태였다. `post get`/`post workflow`/`post done`/`post tag set` 등 `dooray.ResolvePost`를 쓰는 모든 신규 명령이 이 경로를 공유하면서 실제 API 문서를 재확인하다 발견했고, 문서에 명시된 단일 파라미터 `postNumber`로 수정했다.
- **exit code에 7(충돌)·8(rate limit)을 추가**: `go-gitlab-cli`의 6단계 체계(0~6)를 그대로 쓰지 않고 확장했다. Dooray는 409(태그/프로젝트 코드 중복 등)와 429(rate limit)를 문서에 명시적으로 나열하는데, 이 둘은 에이전트가 다르게 반응해야 하는 실패 모드(429는 재시도 가능, 409는 재시도 무의미)라서 별도 코드로 분리하는 것이 GitLab CLI와의 1:1 일치보다 실익이 크다고 판단했다.
- **`net.Error` 대신 `*url.Error`로 네트워크 오류 판별**: `errors.As(err, &netErr)`(`net.Error` 인터페이스)로 네트워크 오류를 분류하려 했으나, `syscall.Errno`(로컬 파일 no-such-file 에러 등)가 우연히 `Timeout() bool`을 구현해 `net.Error`를 만족시키는 Go의 알려진 함정에 걸려, mdparse의 로컬 파일 에러가 exit 6(네트워크 오류)으로 오분류됐다. `net/http`가 실제 네트워크 실패를 감싸는 구체 타입 `*url.Error`로 좁혀 수정했다.
- **`--project`/`project get`은 code와 id를 함께 받는다**: Dooray 프로젝트는 사람이 정하는 짧은 `code`(예: `DEV`)와 Dooray가 부여하는 긴 snowflake-style `id`(예: `4352576494051391146`)를 모두 갖는데, 실제 웹 URL·업무 상세 조회 등은 `id` 기반이라 사용자가 code 대신 id를 그대로 붙여 넣는 경우가 흔하다. `dooray.FindProject`가 프로젝트 목록을 훑을 때 `r.Code == code`뿐 아니라 `r.ID == code`도 함께 비교하도록 해, 이미 응답에 포함된 `id` 필드로 별도 API 호출 없이 매칭한다. `post get <number|id>`가 taskNumber와 postId를 함께 받는 것(`ResolvePost`, 15자 이상이면 id로 판단)과 동일한 동기다.
- **메신저 send/dm 응답의 `id`는 문자열/숫자를 모두 받는다(`flexID`)**: `POST /messenger/v1/channels/{id}/logs`, `POST /messenger/v1/channels/direct-send`가 `result.id`를 JSON 숫자로 내려주는 걸 실사용 중 발견했다 — 다른 대부분의 Dooray 엔드포인트가 같은 snowflake-style id를 문자열로 quote해서 주는 것과 다르다. `SendChannelMessage`/`SendDirectMessage`가 `string` 필드로 직접 파싱하다 `json: cannot unmarshal number into Go struct field` 오류로 실패했었고(메시지 자체는 서버에 정상 전송된 상태), `flexID`(문자열/숫자 모두 받는 커스텀 `UnmarshalJSON`) 타입으로 두 함수 모두 고쳤다. 실제 DM 전송으로 재현·검증했다 — 이 수정은 go-integrations-sdk 전환(2026-07-09) 때 `pkg/dooray/messenger.go`로 그대로 이관됐다.
- **`drive` 커맨드는 driveID를 세 가지 경로로 해석한다(2026-09-08)**: (1) 이미 파일이 존재하는 명령(`file get/download/update/rename/copy/move`, `shared-link *`)은 `--project`조차 요구하지 않는다 — `wiki comment`가 `GetWikiPage(pageID)`로 wikiID를 얻는 것과 똑같이, `GetFileMeta(fileID)`로 driveID를 얻는다. (2) 아직 파일이 없는 명령(`file list`, `file upload`, `folder create`)은 `--drive-id`(원시 ID, 개인 드라이브 등) 또는 `--project`(그 프로젝트의 드라이브, `cliutil.ResolveDriveID`) 중 하나를 요구한다 — `wiki list`/`wiki create`가 `--project`로 wikiID를 얻는 것과 동일한 자리다. (3) `drive get <drive-id>`/`drive changes <drive-id>`는 Dooray 엔드포인트 자체가 drive-id만으로 전역 조회가 가능해 위치 인자로 직접 받는다. `cache.json`의 `ProjectEntry`에도 `driveId`를 `wikiId`와 나란히 추가해 캐싱 경로를 공유한다.
- **`file-api.dooray.com`을 `dooray.fileHost` 설정으로 그대로 통과시킨다**: SDK(`pkg/dooray`)가 `host`에서 `https://api.` → `https://file-api.`로 기본값을 자동 유도하므로, 표준 SaaS 배포는 CLI가 아무것도 안 해도 된다. `dooray.fileHost`를 설정한 경우에만 `drive file upload/download/update`가 `client.SetFileHost`를 호출한다 — Admin API(`adminHost`/`adminToken`)와 달리 별도 클라이언트 타입을 만들지 않는다(같은 `Client`가 메서드별로 다른 호스트를 쓰는 SDK 쪽 설계를 그대로 반영).
- **`pkg/dooray` 의존성이 `v0.3.0`에 방치돼 2026-08-22부터 CI가 계속 실패 중이던 것을 드라이브 작업 중 발견(2026-09-09)**: 드라이브 기능에 필요한 SDK 최신 버전(`v0.7.0`)으로 `go.mod`를 갱신하려다, 이미 그 이전(v0.4.0~v0.6.0, 2026-07-24)에 추가된 `Milestone`/`PostUserInput`/`ParentPostID` 등을 코드는 쓰고 있는데 `go.mod`만 안 올라가 있어 원격 `main`의 `go vet` 단계가 계속 실패 중이었다는 게 드러났다. `develop` 브랜치가 없어 이 실패가 아무도 모르게 `main`에 쌓였다. v0.3.0 → v0.7.0으로 한 번에 올려 사이 공백을 전부 해소하고 CI를 복구했다 — 이 SDK 의존성 버전은 이후에도 새 SDK 태그가 나올 때마다 수동으로 확인해야 한다(자동화 여부는 별도 논의). 상세: `docs/tasks/20260908-dooray-drive-cli.md`.

## 공유 표준

저자 블록, 에러 처리, 테스트 방식, 빌드 스크립트 패턴은 `~/.claude/guidelines/go.md`의 Go 공통 지침을 따른다. Cobra 커맨드 구조, 에이전트 모드, 캐싱 개념은 `go-gitlab-cli`의 설계를 참고했다(정확한 이유는 위 "비자명한 설계 결정" 참고).
