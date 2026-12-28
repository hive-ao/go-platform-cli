# go-dooray-cli

Dooray REST API를 대상으로 프로젝트·태그·업무(포스트)·위키·드라이브·메신저·회원·조직을 터미널에서 조회·등록·수정하는 CLI다. 사람이 직접 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화 도구가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

자세한 설계는 [`docs/design.md`](docs/design.md)를 참고한다.

## 빌드

```bash
./build.sh
```

arm64/amd64 바이너리를 모두 `dist/`에 빌드한다. 현재 아키텍처에 맞는 바이너리를 `~/.local/bin/dooray-cli`로 자동 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 없다면 셸 설정에 추가해야 한다.

## 릴리스 (GitHub Release)

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리를 빌드해 이 저장소의 GitHub Release에 `dooray-cli-<os>-<arch>`(`dooray-cli-darwin-arm64`·`dooray-cli-darwin-amd64`·`dooray-cli-linux-arm64`·`dooray-cli-linux-amd64`)로 올린다. linux에서도 받을 수 있다. main push만으로는 발행되지 않는다.

## 설정

설정 파일 기본 경로는 `~/.config/dooray-cli/config.yaml`이며, `--config` 플래그로 다른 경로를 지정할 수 있다. 연결(API 토큰)은 `config init`으로 저장한다 — 저장되는 모양은 [`config.yaml.example`](config.yaml.example)에 있다.

```bash
# 토큰은 플래그로 받지 않는다 — 환경변수로 주거나, 비우면 TTY에서 숨김 입력
DOORAY_CLI_INIT_TOKEN='tenantA:apiToken' DOORAY_CLI_INIT_ADMIN_TOKEN='…' \
  dooray-cli config init --profile work --host https://api.dooray.com
```

- `config init [--profile NAME] [--host URL] [--web URL] [--admin-host URL]` — 프로필 기본 `default`, `--host` 기본은 그 프로필의 기존 값 → `https://api.dooray.com`.
- 그 프로필(`profiles.<NAME>`)과, Admin 토큰을 줬을 때만 그 회사의 `admins.<테넌트>`를 쓴다. 다른 프로필·다른 회사 Admin·`output`·`agent`·`cache`·주석은 그대로 둔다. `default.profile`은 비어 있을 때만 NAME으로 채운다.
- API 토큰 env가 비고 그 프로필에 이미 토큰이 있으면 기존 토큰을 둔다(Admin만 다시 넣을 때).
- 옛 단일 파일(`dooray.host/token`)에 init하면 먼저 `profiles.default`·`admins.<테넌트>`로 옮기고 원본을 `config.yaml.bak-<시각>`으로 백업한다.
- 토큰 값은 어떤 출력·오류에도 나오지 않는다. 파일 권한은 600.

옛 모양 키(`dooray.*` 단일 계정)도 그대로 읽힌다:

| 키 | 설명 | 필수 |
|---|---|---|
| `dooray.host` | Dooray API 베이스 URL (예: `https://api.dooray.com`) | ✓ |
| `dooray.token` | API 토큰 (`tenantId:apiToken` 형식) | ✓ |
| `dooray.web` | 웹 UI 베이스 URL — 답의 업무·위키 링크(`url`)에 쓴다. 비우면 찾아서 쓴다(아래 「웹 링크」) | |
| `dooray.registry` | 레지스트리 파일 경로 — 기본값: `~/.config/dooray-cli/registry.json` | |
| `dooray.adminHost` · `dooray.adminToken` | 옛 단일 파일의 Admin — 지금은 `admins.<테넌트>`에 둔다(아래 「Admin API」) | |
| `dooray.fileHost` | 드라이브 파일 업로드/다운로드/버전갱신 전용 호스트 — 생략 시 SDK가 `dooray.host`에서 자동 유도(`https://api.` → `https://file-api.`). 사내 프록시 등 다른 규칙의 배포에서만 지정 | |
| `output.format` | 기본 출력 형식(`human`\|`json`\|`yaml`) | |
| `agent.enabled` | `true`면 `--agent` 플래그 없이도 항상 에이전트 모드로 동작 | |
| `cache.ttl_minutes` | 프로젝트/위키 조회 캐시 유효 기간(분), 기본 1440(24시간) | |
| `cache.path` | 캐시 파일 경로 — 기본값: `~/.config/dooray-cli/cache.json` | |

우선순위: `CLI 플래그 > DOORAY_CLI_* 환경변수 > config.yaml`

`DOORAY_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다. 이 값이 있으면 설정을 파일에 저장하는 명령은 종료 코드 2로 거절한다.

### 웹 링크

`post list`·`post get`·`post create`·`post update`·`wiki create`·`wiki update`의 답에는 웹 주소 `url`이 있다(업무는 `<웹 주소>/task/<postId>`, 위키는 `<웹 주소>/wiki/<wikiId>/<pageId>`). `post list`·`post get`은 `postId`도 낸다. 웹 주소는 아래 차례로 얻고, 모두 실패하면 `url` 칸만 빠진다.

1. 이 프로필의 `web`
2. 같은 테넌트인 다른 프로필의 `web`
3. 캐시에 적어 둔 값(`cache.ttl_minutes` 동안, `--refresh`로 다시 얻는다)
4. 추정 — 계정 메일 도메인의 첫 마디로 `https://<첫 마디>.<두레이 도메인>`을 만들고, 그 로그인 화면이 열릴 때만(토큰 없이 확인, 3초) 쓴다. API 호스트가 `api.<도메인>` 꼴이 아니거나 gmail.com 같은 공용 메일이면 추정하지 않는다.

추정한 값은 설정 파일에 쓰지 않는다. 메일 도메인과 회사 주소 이름이 다른 회사라면 틀린 주소가 나올 수 있으니 `web`을 적는다.

### 연결 프로필 (사용자·호스트 여럿)

API 토큰(사용자) 여럿은 최상위 `profiles.<이름>`에 `host`·`token`·`web`·`fileHost`로 둔다(`config init --profile <이름>`이 쓴다). **`profiles`가 없는 옛 파일은 `dooray.*`를 프로필 `default`로 읽어 동작이 그대로다.**

```yaml
default:
  profile: work            # 기본 프로필
profiles:
  work:
    host: https://api.dooray.com
    token: "tenantA:workToken"
  bot:
    host: https://api.dooray.com
    token: "tenantA:botToken"
admins:
  tenantA:                 # API 토큰의 회사ID(":" 앞)
    adminToken: "…"
```

- 선택 순서: `--profile` → `DOORAY_CLI_PROFILE` → `default.profile` → `dooray.profile`(옛 키) → `default`. 없는 프로필은 오류(`--agent`에서는 code 400, exit 5).
- `--host`·`--token`·`DOORAY_CLI_HOST`·`DOORAY_CLI_TOKEN`은 선택된 프로필 값을 덮는다(회사ID는 덮은 뒤의 토큰에서 뽑는다).
- 프로필에 없는 필드는 `dooray.*`로 채우지 않는다(다른 사람 토큰과 섞이지 않게). `output`·`agent`·`cache.ttl_minutes`는 전역이다.
- 캐시·레지스트리는 `default` 외 프로필에서 `cache-<이름>.json`·`registry-<이름>.json`으로 나뉜다. `cache.path`·`dooray.registry`·`--registry`를 직접 지정하면 그 경로를 그대로 쓰고 프로필별로 나뉘지 않는다.
- `dooray-cli config profile list` — NAME·HOST·TENANT·ADMIN(있음/없음)·DEFAULT. 토큰 값은 출력하지 않는다.

### 레지스트리

`post create`/`wiki create` 실행 시 등록 결과(postId, wikiId+pageId)를 레지스트리(기본 `~/.config/dooray-cli/registry.json`)에 자동 저장한다. 이후 같은 파일을 `post update`/`wiki update`로 수정할 때 `--id`를 생략하면 여기서 자동으로 조회한다. 영구 이력이므로 삭제하지 않는다.

### 캐시

프로젝트 코드→ID, 위키 홈페이지 ID, 드라이브 ID처럼 거의 모든 명령에서 반복 조회되는 값을 `~/.config/dooray-cli/cache.json`에 TTL 기반으로 캐싱한다(기본 24시간). 레지스트리와 달리 언제 지워도 안전한 임시 저장소다.

- `--refresh` 플래그: 캐시를 무시하고 강제로 다시 조회한 뒤 캐시를 갱신한다.
- `dooray-cli cache clear`: 캐시 파일을 초기화한다.
- **드라이브 커맨드 도입(2026-09-08) 이전에 캐싱된 프로젝트 항목엔 드라이브 ID가 없다.** `--project`로 드라이브 커맨드(`drive file list`/`upload`/`folder create`)를 쓰는데 "프로젝트에 드라이브가 없습니다" 오류가 나면, 캐시가 그 이전 버전으로 남아있는 경우다 — `--refresh`를 붙이거나 `dooray-cli cache clear` 후 다시 실행하면 해결된다(캐시는 TTL이 지나면 자동으로도 해소된다).

### Admin API (`member list`/`get`, `organization list`)

Dooray 일반 API(`GET /common/v1/members`)는 이메일 필터가 필수라 조직 전체 회원을 자유 조회할 수 없다. 이 세 커맨드만 별도의 **Admin API**(기본 `https://admin-api.dooray.com`)와 별도 Admin 토큰을 쓴다. Admin 토큰은 Dooray에 이메일로 발급을 요청해야 하며 Basic 요금제 이상에서만 발급된다.

**Admin 토큰은 회사(두레이 조직)당 하나다.** `admins.<테넌트ID>`에 두고, 그 회사 API 토큰을 쓰는 모든 프로필이 함께 쓴다 — 테넌트ID는 API 토큰의 첫 `:` 앞부분이다. `config init`에 `DOORAY_CLI_INIT_ADMIN_TOKEN`을 주면 어느 프로필로 넣든 그 회사 칸에 저장된다(API 토큰과 Admin 토큰의 회사가 다르면 오류).

- 해석 순서(고른 프로필 기준): `admins.<테넌트>` → 그 프로필의 `adminToken`/`adminHost`(v0.4.x) → 옛 단일 파일의 `dooray.adminToken`/`adminHost`.
- Admin 토큰이 없으면 이 세 커맨드는 네트워크 호출 전에 명확한 에러로 실패한다. `member me`(내 정보 조회)는 일반 토큰으로 동작한다.

## 사용법

업무 명령은 담당자·참조자·만기일·우선순위·태그·단계 지정을 지원한다.
`member project-list`로 담당자 ID를, `milestone list`로 단계 ID를
조회한다. `post list`는 작성자·담당자·참조자·담당자 수·태그·워크플로·
단계·상위 업무·기간 필터를 제공하며 `post children`은 직접 하위 업무를
조회한다. 첨부파일 목록·다운로드, 업무 템플릿, 프로젝트 간 이동,
상위·하위 관계 설정·변경은 지원하지 않는다.

```bash
dooray-cli --help
```

프로젝트를 대상으로 하는 명령은 `--project` 플래그(또는 `DOORAY_CLI_PROJECT` 환경변수)로 프로젝트 코드 또는 ID를 지정한다.

### 별칭(alias)과 실제ID — 왜 변환이 필요한가

Dooray의 업무·프로젝트는 사람이 쓰는 **별칭**(업무 `"DEV/42"`, 프로젝트 `"DEV"`)과 API가 요구하는 **실제ID**(긴 snowflake 숫자)가 따로 있다. 이 CLI의 명령 대부분이 `<number|id>`나 `--project`로 둘 다 받아서 내부적으로 실제ID로 변환(`ResolvePost`/`FindProject`)한 뒤에야 Dooray API를 호출하는 이유는, **GitLab/GitHub 같은 협업 도구와 연동할 때 브랜치명이 별칭 기준으로 만들어지기 때문**이다.

Dooray 업무 화면은 `"DEV/42"` 같은 별칭을 클릭 한 번으로 복사하도록 UX를 제공한다 — 개발자는 이 값을 그대로 브랜치명(`feat/DEV-42-xxx`)이나 커밋 메시지에 붙여 GitLab MR/GitHub PR과 업무를 연결한다. 하지만 브랜치명·커밋 메시지엔 별칭만 남고, 그 업무를 다시 조회·수정·상태변경하려면 Dooray API가 요구하는 실제ID가 필요하다. 즉 "브랜치명에서 별칭을 뽑아 그 업무를 찾는" 흐름이 성립하려면 별칭→실제ID 변환이 필수다.

- **업무**: Dooray가 `postNumber` 정확매치 쿼리를 제공해 API 호출 1번으로 변환된다(`FetchPostByNumber`).
- **프로젝트**: 코드 기반 조회 API 자체가 없어(위 "캐시" 절 참고) 접근 가능한 프로젝트 전체를 나열해 클라이언트에서 직접 찾아야 한다 — 그래서 24시간 TTL 캐시(`internal/cache`)로 이 비용을 줄인다.

### 전체 커맨드

| 커맨드 | 설명 |
|---|---|
| `project list` | 접근 가능한 프로젝트 목록 조회 (`--page`, `--size`, `--type`, `--scope`, `--state`) |
| `project get <code\|id>` | 프로젝트 상세 조회 |
| `project create` | 프로젝트 생성 (`--code`(필수), `--description`, `--scope`, `--category-id`) |
| `project update` | 커맨드는 있지만 **항상 거부**함 — 아래 "삭제·수정 제약" 참고 |
| `tag list` | 프로젝트 태그 목록 조회 (`--project`, `--page`, `--size`) |
| `tag get <tag-id>` | 태그 상세 조회 (`--project`) |
| `tag create` | 태그 생성 (`--project`, `--name`(필수, `"그룹:태그"` 형식이면 그룹 태그), `--color`) |
| `tag group update <group-id>` | 태그 그룹의 `--mandatory`/`--select-one` 속성 변경 (`--project`) |
| `tag update` / `tag delete` | 커맨드는 있지만 **항상 거부**함 — 아래 참고 |
| `workflow list` | 프로젝트 워크플로(상태) 목록 조회 (`--project`) — `post workflow --workflow-id`에 넘길 ID를 조회하는 유일한 경로 |
| `post list` | 업무 목록 조회 (`--project`, `--page`, `--size`, `--tag`, `--workflow-class`, `--workflow-id`, `--subject`, `--order`) |
| `post get <number\|id>` | 업무 상세 조회(본문 포함) (`--project`) |
| `post create <md-file>` | 업무 등록 (`--project`, `--subject`로 제목을 따로 주면 파일 내용이 그대로 본문이 된다(H1을 제목으로 뽑지 않음)) |
| `post update <md-file>` | 업무 수정 (`--project`, `--subject`로 제목을 따로 주면 파일 내용이 그대로 본문이 된다(H1을 제목으로 뽑지 않음), `--id` 생략 시 레지스트리에서 자동 조회) |
| `post delete` | 커맨드는 있지만 **항상 거부**함 — 아래 참고 |
| `post tag set <number\|id>` | 업무 태그 지정 (`--project`, `--tag`(필수, 반복 지정 가능)) — **기존 태그를 전부 교체함**(부분 추가/제거 API 없음) |
| `post workflow <number\|id>` | 업무 워크플로(상태) 변경 (`--project`, `--workflow-id`(필수)) |
| `post done <number\|id>` | 업무를 완료 처리 (`--project`) |
| `post comment list <number\|id>` | 업무 댓글 목록 조회 (`--project`, `--page`, `--size`) |
| `post comment get <number\|id> <log-id>` | 업무 댓글 상세 조회 (`--project`) |
| `post comment create <number\|id>` | 업무 댓글 등록 (`--project`, `--body`(필수)) |
| `post comment update <number\|id> <log-id>` | 업무 댓글 수정 (`--project`, `--body`(필수)) |
| `post comment delete <number\|id> <log-id>` | 업무 댓글 삭제 (`--project`, `--yes`). 기본으로 막힘 — `~/.config/hive-cli/allow.yaml`의 `dooray-cli`에 `post comment delete`가 있어야 한다 |
| `wiki list` | 위키 페이지 목록 조회 (`--project`, `--parent` 생략 시 최상위 페이지) |
| `wiki get <page-id>` | 위키 페이지 상세 조회 (`--project` 불필요 — page-id만으로 조회 가능) |
| `wiki create <md-file>` | 위키 페이지 등록 (`--project`, `--subject`로 제목을 따로 주면 파일 내용이 그대로 본문이 된다(H1을 제목으로 뽑지 않음), `--parent` 생략 시 루트에 생성, `--referrer` 참조자 id·이메일, 반복 지정 가능) |
| `wiki update <md-file>` | 위키 페이지 수정 (`--project`, `--subject`로 제목을 따로 주면 파일 내용이 그대로 본문이 된다(H1을 제목으로 뽑지 않음), `--id` 생략 시 레지스트리에서 자동 조회, `--referrer`를 주면 참조자 목록을 통째로 교체하고 생략하면 참조자를 건드리지 않음) |
| `wiki comment list <page-id>` | 위키 댓글 목록 조회 (`--project` 불필요, `--page`, `--size`) |
| `wiki comment get <page-id> <comment-id>` | 위키 댓글 상세 조회 (`--project` 불필요) |
| `wiki comment create <page-id>` | 위키 댓글 등록 (`--project` 불필요, `--body`(필수)) |
| `wiki comment update <page-id> <comment-id>` | 위키 댓글 수정 (`--project` 불필요, `--body`(필수)) |
| `drive list` | 드라이브 목록 조회 (`--project` 불필요, `--type`, `--scope`, `--state`) |
| `drive get <drive-id>` | 드라이브 상세 조회 (`--project` 불필요, drive-id로 직접 조회) |
| `drive changes <drive-id>` | 드라이브 파일 변경사항 커서 조회 (`--project` 불필요, `--since`, `--file-id`, `--size`, 폴링용) |
| `drive file list` | 드라이브 내 파일/폴더 목록 조회 (`--drive-id` 또는 `--project`, `--parent`, `--type`, `--sub-type`, `--page`, `--size`) |
| `drive file get <file-id>` | 파일 메타 조회 (drive-id 불필요, file-id만으로 조회) |
| `drive file upload <local-file>` | 파일 1건 업로드 (`--drive-id` 또는 `--project`, `--parent`) |
| `drive file download <file-id>` | 파일 원본 다운로드 (drive-id 불필요, `--output`(필수)) |
| `drive file update <file-id> <local-file>` | 파일 새 버전 업로드 (drive-id 불필요) |
| `drive file rename <file-id>` | 파일/폴더 이름 변경 (drive-id 불필요, `--name`(필수)) |
| `drive file copy <file-id>` | 파일 복사 (drive-id 불필요, `--dest-drive-id`, `--dest-folder-id`(필수)) |
| `drive file move <file-id>` | 파일 이동 (drive-id 불필요, `--dest-folder-id`(필수) — `trash`는 휴지통 이동일 뿐 영구삭제 아님) |
| `drive folder create <parent-folder-id>` | 폴더 생성 (`--drive-id` 또는 `--project`, `--name`(필수)) |
| `drive shared-link create <file-id>` | 공유링크 생성 (drive-id 불필요, `--scope`, `--expires-at`(필수)) |
| `drive shared-link list <file-id>` | 공유링크 목록 조회 (drive-id 불필요, `--valid`, 기본 true) |
| `drive shared-link get <file-id> <link-id>` | 공유링크 상세 조회 (drive-id 불필요) |
| `drive shared-link update <file-id> <link-id>` | 공유링크 수정 (drive-id 불필요, `--scope`/`--expires-at` 둘 다 필요) |
| `messenger send` | 메신저 채널에 메시지 전송 (`--channel`(필수), `--text`(필수)) |
| `messenger dm` | 메신저로 1:1 다이렉트 메시지 전송 (`--to`(필수, organizationMemberId), `--text`(필수)) |
| `messenger channel list` | 내가 속한 메신저 채널 목록 조회 |
| `messenger channel members <channel-id>` | 메신저 채널의 참여자 목록 조회 — 이름·이메일 포함 (채널 목록 응답에서 파생, 구성원별 단건 조회) |
| `messenger message list <channel-id>` | 메신저 채널·스레드 채널의 메시지 조회 (읽기 전용, 공식 문서 밖 엔드포인트) — 기본 최신순 `--size`(기본 50), `--before <메시지 id>`(더 오래된 것 최신순), `--after <메시지 id>`(더 새것 오래된 순), `--since <RFC 3339>`(그 시각 이후 오래된 순 최대 `--size`개). 멘션 대상은 `mentionedMemberIds`, 스레드는 `threadChannelId`를 채널 id로 다시 넣어 읽는다 |
| `member me` | 내 회원 정보 조회 (일반 토큰) |
| `member search` | 이름·이메일·사용자 코드로 구성원 검색 (일반 토큰, `--name`, `--email`, `--user-code` 중 하나 이상) |
| `member list` | 조직 전체 회원 목록 조회 (**Admin API 토큰 필요**, `--email`, `--user-code`, `--tenant-role`) |
| `member get <member-id>` | 회원 상세 조회 (**Admin API 토큰 필요**) |
| `organization list` | 테넌트의 하위 조직 목록 조회 (**Admin API 토큰 필요**) |
| `cache clear` | 로컬 조회 캐시 초기화 |
| `config init` | 연결(프로필)·회사 Admin 토큰 저장 — 토큰은 `DOORAY_CLI_INIT_TOKEN`·`DOORAY_CLI_INIT_ADMIN_TOKEN` 또는 숨김 입력 |
| `config profile list` | 프로필 목록 (NAME·HOST·TENANT·ADMIN·DEFAULT) |
| `api <경로> [-X 메서드] [-f k=v] [--input 파일]` | REST API를 직접 부른다. GET·HEAD 그대로, POST·PUT·PATCH는 **허용 목록 `api POST` 등**, DELETE는 늘 막힘 — 아래 「api」 |

각 커맨드의 전체 플래그는 `dooray-cli <커맨드> --help`로 확인한다. `wiki comment` 계열은 `wiki get`과 같은 이유로 page-id만으로 wiki-id를 내부에서 자동 조회해 `--project`가 필요 없다.

### api — 범용 호출

타입 명령에 없는 조회·변경은 `dooray-cli api`로 한다(새 조회마다 SDK·명령을 더하지 않는다). 위험한 것만 CLI가 거른다.

```bash
dooray-cli api common/v1/members/me
dooray-cli api project/v1/projects -f size=5
```

| 호출 | 판정 |
|---|---|
| GET·HEAD | 그대로 보낸다 |
| POST·PUT·PATCH | 기본으로 막힌다(`not_allowed`). 사람이 `~/.config/hive-cli/allow.yaml`의 `dooray-cli:` 아래에 `- api POST`처럼 메서드를 적으면 열린다 — 경로 단위로는 열지 않는다 |
| DELETE | 늘 막힌다 — allow.yaml로도 열리지 않는다 |

- `-X`(기본 GET) · `-f key=value`(쿼리, 반복) · `--input <파일|->`(본문, POST·PUT·PATCH만).
- 경로는 호스트 뒤 부분(`/` 포함 경로, 예: `/common/v1/members/me`)만 받는다 — `://`·맨 앞 `//`·`\`가 있으면 요청 없이 거부한다. 앞 `/`는 있어도 없어도 된다.
- 응답이 JSON이면 JSON을, 아니면 문자열을 돌려준다(`--agent`는 `data`에).
- 값이 노출되는 GET 경로는 알려진 것이 없어 막는 경로가 없다. 찾으면 `cli/dooray/internal/cli/apicmd/api.go`의 `policy`에 이유와 함께 더한다.

### 예시

```bash
# 프로젝트 조회/생성
dooray-cli project list --size 20
dooray-cli project get DEV
dooray-cli project create --code NEWPROJ --description "설명" --scope private

# 태그 조회/생성/그룹 수정
dooray-cli tag list --project DEV
dooray-cli tag get 4353063638110408375 --project DEV
dooray-cli tag create --project DEV --name "BE:new-service" --color ffffff
dooray-cli tag group update 4353063637996197202 --project DEV --mandatory

# 업무 조회/등록/수정
dooray-cli post list --project DEV --workflow-class working
dooray-cli post get 42 --project DEV
dooray-cli post create --project DEV docs/feat-login.md
dooray-cli post update --project DEV docs/feat-login.md          # --id 생략: 레지스트리 자동 조회
dooray-cli post update --project DEV --id 42 docs/feat-login.md

# 업무 태그/워크플로 변경
dooray-cli workflow list --project DEV                            # post workflow에 넘길 --workflow-id 조회
dooray-cli post tag set 42 --project DEV --tag 4353063638110408375 --tag 4360022091415946537
dooray-cli post workflow 42 --project DEV --workflow-id 4352576494391748705
dooray-cli post done 42 --project DEV

# 업무 댓글 조회/등록/수정
dooray-cli post comment list 42 --project DEV
dooray-cli post comment create 42 --project DEV --body "확인했습니다"
dooray-cli post comment update 42 --project DEV <log-id> --body "수정된 내용"

# 위키 조회/등록/수정
dooray-cli wiki list --project DEV                                # 최상위 페이지 목록
dooray-cli wiki list --project DEV --parent 4352577218056445721   # 특정 페이지의 하위 목록
dooray-cli wiki get 4352577218056445721                           # --project 불필요
dooray-cli wiki create --project DEV docs/feat-login.md
dooray-cli wiki create --project DEV --parent 3521165468947041024 docs/feat-login.md
dooray-cli wiki update --project DEV docs/feat-login.md          # --id 생략: 레지스트리 자동 조회
dooray-cli wiki update --project DEV --referrer user@example.com --referrer <organizationMemberId> docs/feat-login.md   # 참조자 교체

# 위키 댓글 조회/등록/수정 (--project 불필요)
dooray-cli wiki comment list 4352577218056445721
dooray-cli wiki comment create 4352577218056445721 --body "확인했습니다"
dooray-cli wiki comment update 4352577218056445721 <comment-id> --body "수정된 내용"

# 드라이브 조회
dooray-cli drive list --type project                       # --project 불필요
dooray-cli drive get <drive-id>                             # --project 불필요
dooray-cli drive file list --project DEV                    # 드라이브 루트 목록
dooray-cli drive file list --project DEV --parent <folder-id>
dooray-cli drive file get <file-id>                         # drive-id 불필요

# 드라이브 파일 업로드/다운로드/버전갱신
dooray-cli drive file upload --project DEV ./report.pdf
dooray-cli drive file download <file-id> --output ./report.pdf
dooray-cli drive file update <file-id> ./report-v2.pdf      # 새 버전 업로드

# 드라이브 파일 관리 (drive-id 불필요 — file-id에서 자동 조회)
dooray-cli drive file rename <file-id> --name "새이름.pdf"
dooray-cli drive folder create <parent-folder-id> --project DEV --name "새 폴더"
dooray-cli drive file copy <file-id> --dest-folder-id <folder-id>
dooray-cli drive file move <file-id> --dest-folder-id trash # 휴지통 이동 (영구삭제 아님)

# 드라이브 공유링크
dooray-cli drive shared-link create <file-id> --expires-at 2026-12-31T23:59:59+09:00
dooray-cli drive shared-link list <file-id>
dooray-cli drive shared-link update <file-id> <link-id> --scope member --expires-at 2027-01-01T00:00:00+09:00

# 메신저 채널/DM 전송, 채널 조회
dooray-cli messenger send --channel <channel-id> --text "배포 완료했습니다"
dooray-cli messenger dm --to <organizationMemberId> --text "확인 부탁드립니다"
dooray-cli messenger channel list
dooray-cli messenger channel members <channel-id>

# 회원/조직 조회
dooray-cli member me
dooray-cli member search --name 홍길동             # 일반 토큰, 부분 일치
dooray-cli member list --email user@example.com    # Admin API 토큰 필요
dooray-cli member get <member-id>                  # Admin API 토큰 필요
dooray-cli organization list                       # Admin API 토큰 필요

# 캐시 초기화
dooray-cli cache clear
```

## ⚠️ 삭제·수정 제약 안내

`dooray-cli`는 업무 댓글 삭제(`post comment delete`, 허용 목록으로 열었을 때만)를 빼고 삭제(wiki/drive 등) 기능을 제공하지 않는다 — 내부적으로 쓰는 [`go-integrations-sdk`](https://github.com/hive-ao/go-integrations-sdk)가 정책상 삭제 API를 감싸지 않기 때문이다(과거엔 `post comment delete`/`wiki delete`/`wiki comment delete`가 확인 프롬프트와 함께 존재했으나 2026-07-09 SDK 전환 시 완전히 제거했다. `drive file delete`/`drive shared-link delete`는 애초에 만들지 않았다). 이름은 `delete`/`update`지만 Dooray REST API 자체에 엔드포인트가 없어 실행 전에 항상 거부되는 stub 커맨드도 별도로 있다. 실행 전 아래 표로 확인한다.

| 커맨드 | 상태 | 비고 |
|---|---|---|
| `post done` | 정상 동작 | 삭제가 아니라 상태 변경일 뿐. `post workflow`로 다른 상태로 되돌릴 수 있음 |
| `post tag set` | 정상 동작 | 태그가 아니라 전체 목록을 교체하는 것 — 기존 태그를 빠짐없이 다시 나열해야 유지됨 |
| `drive file move --dest-folder-id trash` | 정상 동작 | 삭제가 아니라 휴지통 폴더로 이동. 다른 폴더 ID로 다시 `move`하면 되돌릴 수 있음 |
| `project update` | **항상 거부** | Dooray REST API에 프로젝트 수정 엔드포인트가 없다 — 코드/설명/카테고리 변경은 두레이 웹 UI에서 직접 해야 한다 |
| `tag update` | **항상 거부** | Dooray REST API에 태그 이름·색상 수정 엔드포인트가 없다 (`tag group update`로 태그 그룹의 mandatory/selectOne만 변경 가능) |
| `tag delete` | **항상 거부** | Dooray REST API에 태그 삭제 엔드포인트가 없다 |
| `post delete` | **항상 거부** | Dooray REST API에 업무 삭제 엔드포인트가 없다 (`post done`으로 완료 처리만 가능) |
| `drive file delete`(영구삭제)/`drive shared-link delete` | **커맨드 자체가 없음** | Dooray REST API는 지원하지만 SDK가 정책상 제공하지 않는다 — `tag delete`류(항상 거부 stub)와 달리 `--help`에도 나타나지 않는다 |

`project update`/`tag update`/`tag delete`/`post delete`는 에이전트 모드 여부와 무관하게 항상 거부되며, 이 동작은 플래그로 바꿀 수 없다.

`dooray-cli cache clear`는 위 기능들과 무관하게 로컬 캐시 파일(`~/.config/dooray-cli/cache.json`)만 초기화한다 — Dooray 서버 데이터는 건드리지 않는다.

## 출력 형식

일반 모드에서는 사람이 읽기 좋은 human(텍스트/테이블) 형식이 기본이다. `config.yaml`의 `output.format`(`human`\|`json`\|`yaml`) 또는 매 실행 시 `--json`/`--yaml` 플래그로 바꿀 수 있다.

```bash
dooray-cli post list --project DEV            # human (테이블)
dooray-cli post list --project DEV --json     # JSON
dooray-cli post list --project DEV --yaml     # YAML
```

**`--agent`가 켜지면 이 설정과 무관하게 항상 JSON으로 고정된다.**

## AI 에이전트 모드

`--agent` 플래그(또는 `DOORAY_CLI_AGENT_MODE=true`, `config.yaml`의 `agent.enabled: true`)를 주면 확인 프롬프트 없이 항상 JSON으로만 결과를 출력해 n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.

```bash
dooray-cli post list --project DEV --agent
echo $?   # 0=성공, 2=인증 오류, 3=권한 없음, 4=리소스 없음, 5=입력 오류, 6=네트워크 오류, 7=충돌, 8=rate limit
```

성공/오류 JSON 구조:

```json
// 성공
{ "status": "success", "data": { }, "meta": { "total": 42, "page": 0, "per_page": 20 } }

// 오류
{ "status": "error", "error": { "code": 404, "message": "project \"DEV2\" not found" } }
```

## Agent Skill

`skills/dooray-cli/SKILL.md`로 [Agent Skills](https://agentskills.io) 오픈 스펙을 따르는 Skill을 제공한다(Claude Code 등에서 사용). dooray-cli는 전역 설치형이라, 다른 프로젝트에서 작업할 때도 자동 인식되게 하려면 Claude Code의 개인 스킬 디렉터리에 연결한다.

```bash
ln -s "$(pwd)/skills/dooray-cli" ~/.claude/skills/dooray-cli
```
