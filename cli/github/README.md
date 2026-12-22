# go-github-cli

GitHub(github.com, 프로필로 GitHub Enterprise Server도)를 대상으로 저장소·이슈·Pull Request·라벨·댓글·코드리뷰를 터미널에서 관리하는 CLI다. 사람이 직접 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화 도구가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

기본 대상은 github.com이다. GitHub Enterprise Server는 연결 프로필의 `host`로 지정한다(아래 「연결 프로필」).

자세한 설계는 [`docs/design.md`](docs/design.md)를 참고한다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 모두 `dist/`에 빌드하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/github-cli`로 자동 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 없다면 셸 설정에 추가해야 한다.

설치 후 `~/.github-cli/config.yaml`이 없으면(대화형 터미널에서 실행한 경우) Personal Access Token만 물어본 뒤 최소 설정 파일을 생성한다. 나머지 옵션(`output.*`, `repo.*`, `agent.*` 등)은 [`config.yaml.example`](config.yaml.example)을 참고해 필요할 때 직접 추가한다. 파이프/CI처럼 비대화형으로 실행되면 생성을 건너뛰고 안내 메시지만 출력한다.

## 릴리스 (GitHub Release)

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리를 빌드해 이 저장소의 GitHub Release에 `github-cli-<os>-<arch>`(`darwin`·`linux`)로 올린다. linux 바이너리는 `CGO_ENABLED=0` 정적 빌드라 릴리스에서 받아 바로 쓸 수 있다. main push만으로는 발행되지 않는다.

## 설정

설정 파일 기본 경로는 `~/.github-cli/config.yaml`이며, `--config` 플래그로 다른 경로를 지정할 수 있다. `./build.sh`가 최초 실행 시 자동 생성해주며, 직접 만들려면 [`config.yaml.example`](config.yaml.example)을 복사해 사용한다.

우선순위: `CLI 플래그 > GITHUB_CLI_* 환경변수 > config.yaml`

`GITHUB_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다.

### 연결 프로필 (계정·호스트 여럿)

토큰(계정)이나 GitHub Enterprise 호스트가 여럿이면 최상위 `profiles.<이름>`에 `token`·`host`를 적는다. **`profiles`가 없는 기존 파일은 프로필 `default`로 읽어 동작이 그대로다.**

```yaml
default:
  token: "ghp_personal"
  profile: work            # 기본 프로필 (생략하면 default = 위 default.token/host)
profiles:
  work:
    token: "ghp_work"
  ghe:
    token: "ghp_enterprise"
    host: "https://github.example.com/"   # GitHub Enterprise Server. 비우면 github.com
```

- 선택 순서: `--profile` → `GITHUB_CLI_PROFILE` → `default.profile` → `default`. 없는 프로필은 오류(`--agent`에서는 code 400, exit 5).
- `--token`·`GITHUB_CLI_TOKEN`은 선택된 프로필의 토큰을 덮는다.
- 설정에 없어도 로그인 토큰 파일이 있는 이름은 프로필이다(아래 「로그인」).
- 프로필에 없는 필드는 `default.*`로 채우지 않는다(다른 계정 토큰·호스트와 섞이지 않게) — `host`가 없는 프로필은 github.com이다. `timeout`·`output`·`repo`·`agent`는 전역이다.
- `host`는 `https://<host>/` 또는 `https://<host>/api/v3/` — `/api/v3/`가 없으면 붙인다.
- `github-cli config profile list` — 프로필 이름·host·기본 여부(토큰은 출력하지 않는다).

### 로그인 (OAuth 기기 코드) — `auth`

토큰을 직접 만들어 넣는 대신 브라우저 승인으로 로그인할 수 있다. 토큰 방식(`token`)은 그대로다.

```bash
github-cli auth login                     # 주소와 코드가 stderr에 나온다. 브라우저에서 코드를 넣어 승인
github-cli --profile work auth login      # 설정에 없는 프로필 이름도 받는다
github-cli auth status                    # 네트워크 없음, 토큰 값은 보이지 않는다
```

| 명령 | 하는 일 |
|---|---|
| `auth login [--scopes repo,workflow,read:org] [--client-id ID\|--builtin-client] [--no-browser] [--timeout 15m] [--print-refresh-token]` | 기기 코드 로그인. `~/.github-cli/tokens/<프로필>.json`(0600)에 저장 |
| `auth status` | `builtinClientReady`(이 빌드에 내장 클라이언트가 있는가) · `clientSource`(`config`·`file:<경로>`·`builtin`·빈 값) · `tokenSource`(`config`·`file`·`none`) · `expiresAt` |
| `auth export` | 지금 쓰는 토큰 `access_token`·`refresh_token`·`expires_at`(RFC 3339)·`fingerprint`·`builtin_client`. **비밀 값이 출력된다** |
| `auth refresh` | 한 번 갱신하고 새 쌍을 `export`와 같은 모양으로 낸다. **비밀 값이 출력된다** |
| `auth logout` | 로그인 토큰 파일 삭제(GitHub의 앱 승인은 남는다) |

- **클라이언트**: `--builtin-client` → 내 OAuth 앱(`--client-id`·`GITHUB_CLI_CLIENT_ID`·프로필 `client_id`) → 내장 앱. 프로필에 `builtin_client: true`를 두면 `client_id`가 있어도 내장을 쓴다. OAuth 앱 설정에서 **Device Flow**를 켜야 한다. 내장 앱은 github.com에만 쓰고, Enterprise(`host`)는 `client_id`가 있어야 한다. 비밀(client secret)은 쓰지 않는다.
- **토큰을 고르는 순서**: `--token`·`GITHUB_CLI_TOKEN` → 프로필 `token` → 프로필 `oauth_token` → 로그인 토큰 파일. 로그인 토큰 파일은 발급한 서버가 프로필 `host`와 같을 때만 쓴다.
- **갱신**: 로그인 토큰 파일은 만료가 가까우면 알아서 갱신한다(파일 잠금으로 한 번만). 설정의 `oauth_token`은 갱신하지 않고, 만료되면 인증 오류(exit 2)다 — 갱신하면 옛 쌍이 죽으므로, 토큰을 보관하는 쪽이 `auth refresh`를 불러 새 쌍을 저장한다. `auth refresh`는 설정에 `oauth_refresh_token`이 있으면 그것으로 갱신하고 파일에 쓰지 않는다.

설정으로 로그인 토큰을 넘길 때(프로필마다, 모두 선택):

```yaml
profiles:
  work:
    oauth_token: "..."            # auth export의 access_token
    oauth_refresh_token: "..."    # auth export의 refresh_token
    oauth_expires_at: "2026-01-02T15:04:05Z"
    client_id: "..."              # 내 OAuth 앱 (내장 앱이면 builtin_client: true)
```

`GITHUB_CLI_CONFIG_DATA`로 돌 때는 로그인 토큰 파일을 읽지도 쓰지도 않는다. 이때 `auth login`은 `--print-refresh-token`이 있어야 하고 발급 결과를 출력만 한다.

## 사용법

```bash
github-cli --help
```

대상 저장소는 `--repo` 플래그(`owner/repo` 형식) 또는 `GITHUB_CLI_REPO` 환경변수로 지정한다. `repo view`/`repo create`처럼 저장소 자체를 다루는 커맨드는 인자로 직접 받는다.

### 전체 커맨드

| 커맨드 | 설명 |
|---|---|
| `config profile list` | 연결 프로필 이름·host·기본 여부 (토큰 제외) |
| `auth login\|status\|export\|refresh\|logout` | OAuth 로그인 — 위 「로그인」 |
| `repo list` | 저장소 목록 조회. `--org`/`--user` 생략 시 인증된 사용자 자신의 저장소 |
| `repo view <owner/repo>` | 저장소 상세 조회 |
| `repo create <name>` | 저장소 생성 (`config.yaml`의 `repo.*` 기본값 + `webhooks`/`protected_branches`/`secrets` 함께 적용) |
| `repo update <owner/repo>` | 저장소 설정 수정 (`--name`/`--description`/`--visibility`/`--default-branch`, 생략한 값은 유지). `webhooks`/`protected_branches`/`secrets` 재적용(drift 교정) |
| `repo archive <owner/repo>` | 저장소 아카이브(읽기 전용). **해제는 GitHub 웹(Settings › Danger Zone)에서만 가능** — API가 해제를 지원하지 않는다 |
| `repo delete` | **기본으로 막힘** — 허용 목록에 있으면 확인 뒤 실행(아래 참고) |
| `issue list` | 이슈 목록 조회 (`--repo` 단일 저장소만) |
| `issue view <number>` | 이슈 상세 조회 |
| `issue create` | 이슈 생성 |
| `issue update <number>` | 이슈 수정 (제목/본문/담당자/라벨/마일스톤 등) |
| `issue close <number>` / `issue reopen <number>` | 이슈 닫기/다시 열기 |
| `issue comment list/create/update <issue-number>` | 이슈 댓글 조회/생성/수정 (`--body` 없으면 `$EDITOR`) |
| `issue comment delete <issue-number> <comment-id>` | 이슈 댓글 삭제 — **기본으로 막힘**, 허용 목록에 `issue comment delete` (`--yes`) |
| `pr list` | PR 목록 조회 (`--repo` 단일 저장소만) |
| `pr view <number>` | PR 상세 조회 |
| `pr diff <number>` | PR 변경 파일과 unified diff 조회 — AI 코드리뷰용 |
| `pr create` | PR 생성 |
| `pr update <number>` | PR 수정 (제목/본문/대상 브랜치) |
| `pr close <number>` | PR 닫기 (병합 없이) |
| `pr reopen <number>` | 닫힌 PR을 다시 열기 |
| `pr merge <number>` | PR 병합 실행 (기본은 fast-forward — base 브랜치를 PR head로 옮겨 머지 커밋이 생기지 않는다. 리베이스가 필요하면 실패한다. `--merge-method`로 ff/merge/squash/rebase 지정. `--delete-branch`로 병합 후 head 브랜치 삭제(같은 저장소 브랜치만, 허용 목록 없이 된다). `git revert`로 되돌릴 수 있다) |
| `pr comment list/create/update <pr-number>` | PR 대화형 댓글 조회/생성/수정 |
| `pr comment delete <pr-number> <comment-id>` | PR 대화형 댓글 삭제 — **기본으로 막힘**, 허용 목록에 `pr comment delete` (`--yes`) |
| `pr review list <pr-number>` | 인라인 diff 코드리뷰 댓글 목록 |
| `pr review delete <pr-number> <comment-id>` | PR 인라인 리뷰 댓글 삭제 — **기본으로 막힘**, 허용 목록에 `pr review delete` (`--yes`) |
| `pr review create <pr-number>` | 리뷰 제출 (`--event` 필수, `--comment path:line:body` 반복 지정으로 인라인 댓글 포함) |
| `workflow list` | 레포의 워크플로우 정의 목록 조회 |
| `workflow run <file\|id> --ref <branch\|tag>` | 워크플로우 수동 실행(workflow_dispatch) — `--input KEY=VALUE` 반복, 확인 프롬프트(`--yes`·`--agent`면 생략). 새 run ID는 주지 않으니 `run list --branch <ref> --event workflow_dispatch`로 찾는다 |
| `workflow enable\|disable <file\|id>` | 워크플로우 활성화/비활성화 — 서로 되돌려 확인 프롬프트 없음 |
| `variable list` / `variable get <name>` | 저장소 Actions 변수 조회 |
| `variable set <name> --value <v>` | 변수 설정(없으면 생성, 있으면 수정) — 결과 `created` |
| `variable delete <name>` | 변수 삭제 — 확인 프롬프트(`--yes`·`--agent`면 생략), 지운 값을 결과로 돌려줘 `set`으로 되살릴 수 있다 |
| `actions permission view` | Actions 사용 여부·허용 액션·GITHUB_TOKEN 기본 권한 조회 |
| `actions permission update` | `--enabled`·`--allowed-actions`·`--github-owned-allowed`·`--verified-allowed`·`--patterns-allowed`·`--default-workflow-permissions`·`--can-approve-pull-request-reviews` — 지정한 플래그가 속한 API만 호출 |
| `run list` | 레포 전체 워크플로우 실행 이력 조회 (`--status`/`--branch`/`--event`/`--actor` 필터) |
| `run view <id>` | 워크플로우 실행 상세 조회 |
| `run rerun <id>` | run 내 실패한 job을 모두 재시도 |
| `run cancel <id>` | 실행 중인 run을 취소 |
| `run job view <job-id>` | job 상세 조회 |
| `run job list <run-id>` | 실행 내 job 목록 조회 |
| `run job rerun <job-id>` | job 재시도 |
| `run job log <job-id>` | job 로그 조회 |
| `label list` | 라벨 목록 조회 (저장소 단위만) |
| `label view <name>` | 라벨 상세 조회 |
| `label create` | 라벨 생성 (`--name`/`--color` 필수) |
| `label update <name>` | 라벨 수정 (이름/색상/설명) |
| `label delete` | **기본으로 막힘** — 허용 목록에 있으면 확인 뒤 실행(아래 참고) |
| `webhook apply` | config의 `repo.webhooks`(또는 `--url`로 지정한 단일 webhook)를 저장소에 선언적으로 등록 |
| `file get <path>` | 저장소 파일 전체 내용 조회 (`--ref`로 브랜치·태그·커밋 SHA 지정) |
| `release list [--limit]` / `release view <tag>` | Release 목록·상세(본문·자산) 조회 |
| `release create <tag> [파일…] [--title --notes\|--notes-file --generate-notes --target --draft --prerelease --latest]` | Release를 만들고 파일을 자산으로 올림 |
| `release edit <tag> [--notes\|--notes-file --title --draft=true\|false --latest true\|false\|legacy]` | 기존 Release의 본문·제목·초안 여부·Latest 표시를 바꾼다(준 것만, 본문은 통째로 교체). 초안 흐름: `create --draft 파일…`(또는 `upload`)로 다 올린 뒤 `edit <tag> --draft=false --latest true` |
| `release upload <tag> <파일…> [--clobber]` | 기존 Release(초안 포함, 태그로 못 찾으면 초안 목록에서 찾음)에 자산 추가. 큰 파일도 견디게 파일 크기에 맞춘 올리기 시간 상한을 쓴다. 같은 이름이 있으면 거부, `--clobber`(바꾸기)는 **기본으로 막힘** — 허용 목록 `release upload --clobber` |
| `secret list [--env]` | Actions 시크릿 이름·만든/바꾼 시각(값은 API로 읽을 수 없다). 설정·삭제는 없다 |
| `api <경로> [-X 메서드] [-f k=v] [--input 파일] [--paginate]` | REST API를 직접 부른다(`{owner}`·`{repo}`는 `--repo`). GET·HEAD 그대로, POST·PUT·PATCH는 **허용 목록 `api POST` 등**, DELETE는 늘 막힘 — 아래 「api」 |
| `credential <get\|store\|erase>` | git credential helper — `get`이 요청 host와 같은 프로필의 토큰을 username/password로 출력, `store`·`erase`는 무동작. 등록: `git config --global credential.https://github.com.helper '!github-cli credential'` |

각 커맨드의 전체 플래그는 `github-cli <커맨드> --help`로 확인한다. 삭제 관련 커맨드의 위험도는 아래 "삭제 제약 안내"를 반드시 읽고 사용한다.

### api — 범용 호출

타입 명령에 없는 조회·변경은 `github-cli api`로 한다(새 조회마다 SDK·명령을 더하지 않는다). 위험한 것만 CLI가 거른다.

```bash
github-cli api repos/{owner}/{repo}/commits -f per_page=5 --repo my-org/my-service
github-cli api repos/{owner}/{repo}/issues -X POST --input body.json
```

| 호출 | 판정 |
|---|---|
| GET·HEAD | 그대로 보낸다 |
| POST·PUT·PATCH | 기본으로 막힌다(`not_allowed`). 사람이 `~/.config/hive-cli/allow.yaml`의 `github-cli:` 아래에 `- api POST`처럼 메서드를 적으면 열린다 — 경로 단위로는 열지 않는다 |
| DELETE | 늘 막힌다 — allow.yaml로도 열리지 않는다. 삭제는 이 명령으로 하지 않는다 |

- `-X`(기본 GET) · `-f key=value`(쿼리, 반복) · `--input <파일|->`(본문, POST·PUT·PATCH만) · `--paginate`(GET의 배열 응답을 모두 모은다).
- 경로는 서비스 안의 상대 경로만 받는다 — `://`·맨 앞 `//`·`\`가 있으면 요청 없이 거부한다. 앞 `/`는 있어도 없어도 된다.
- 응답이 JSON이면 JSON을, 아니면 문자열을 돌려준다(`--agent`는 `data`에).
- 값이 노출되는 GET 경로는 알려진 것이 없어 막는 경로가 없다. 찾으면 `cli/github/internal/cli/apicmd/api.go`의 `policy`에 이유와 함께 더한다.
- `{owner}`·`{repo}`는 `--repo`(또는 `GITHUB_CLI_REPO`)로 채운다.

### 예시

```bash
# 저장소 조회/생성/수정 (삭제는 지원하지 않음)
github-cli repo list --org my-org
github-cli repo view my-org/my-service
github-cli repo create my-service --org my-org --visibility private
github-cli repo update my-org/my-service --description "새 설명" --visibility public
github-cli repo archive my-org/old-service

# 이슈 조회/생성/수정/종료
github-cli issue list --repo my-org/my-service
github-cli issue create --repo my-org/my-service -t "버그: 로그인 실패" -a sj.kim,ms.gong
github-cli issue update --repo my-org/my-service 7 --title "새 제목"
github-cli issue close --repo my-org/my-service 7
github-cli issue reopen --repo my-org/my-service 7

# 이슈 댓글 조회/생성/수정
github-cli issue comment list --repo my-org/my-service 7
github-cli issue comment create --repo my-org/my-service 7 -b "확인했습니다"
github-cli issue comment update --repo my-org/my-service 7 <comment-id> -b "수정된 내용"

# PR 조회/생성/수정/종료/재오픈 (삭제 자체가 GitHub API에 없음)
github-cli pr list --repo my-org/my-service
github-cli pr create --repo my-org/my-service -t "feat: 기능 추가" --head feature/x --base main
github-cli pr update --repo my-org/my-service 42 --title "새 제목"
github-cli pr close --repo my-org/my-service 42
github-cli pr reopen --repo my-org/my-service 42

# PR 병합 (확인 프롬프트, --yes로 skip)
github-cli pr merge --repo my-org/my-service 42 --merge-method squash

# PR 변경 파일·diff 조회 (AI 코드리뷰용)
github-cli pr diff --repo my-org/my-service 42

# 워크플로우 정의 조회·수동 실행(workflow_dispatch)
github-cli workflow list --repo my-org/my-service
github-cli workflow run --repo my-org/my-service deploy.yml --ref main --input env=prod
github-cli run list --repo my-org/my-service --branch main --event workflow_dispatch  # 방금 실행한 run 찾기

# Actions 저장소 변수·워크플로우 켜기/끄기·Actions 권한
github-cli variable set --repo my-org/my-service DEPLOY_ENV --value prod
github-cli workflow disable --repo my-org/my-service deploy.yml
github-cli actions permission update --repo my-org/my-service --default-workflow-permissions read

# run 조회/재시도/취소 (새 실행은 workflow run)
github-cli run list --repo my-org/my-service --status failure
github-cli run view --repo my-org/my-service 123456789
github-cli run rerun --repo my-org/my-service 123456789   # 실패한 job만 재시도
github-cli run cancel --repo my-org/my-service 123456789  # 실행 중인 run 취소

# job 조회/재시도/로그
github-cli run job list --repo my-org/my-service 123456789
github-cli run job view --repo my-org/my-service 987654321
github-cli run job rerun --repo my-org/my-service 987654321
github-cli run job log --repo my-org/my-service 987654321   # 로그 내용 출력

# PR 대화형 댓글 조회/생성/수정
github-cli pr comment list --repo my-org/my-service 42
github-cli pr comment create --repo my-org/my-service 42 -b "LGTM"

# PR 인라인 코드리뷰: 댓글 목록 조회 후 리뷰 제출
github-cli pr review list --repo my-org/my-service 42
github-cli pr review create --repo my-org/my-service 42 \
  --event COMMENT \
  --comment "src/main/java/com/example/Foo.java:87:에러 처리가 없습니다"

# 라벨 조회/생성/수정 (삭제는 지원하지 않음)
github-cli label list --repo my-org/my-service
github-cli label create --repo my-org/my-service --name bug --color FF0000 --description "버그"
github-cli label update --repo my-org/my-service bug --color CC0000

# webhook 선언적 등록 (config의 repo.webhooks 또는 --url)
github-cli webhook apply --repo my-org/my-service
github-cli webhook apply --repo my-org/my-service --url https://example.com/webhook --events push,pull_request

# 저장소 파일 전체 내용 조회 (브랜치 또는 커밋 SHA 기준)
github-cli file get --repo my-org/my-service src/Foo.tsx
github-cli file get --repo my-org/my-service src/Foo.tsx --ref abc1234
```

## ⚠️ 삭제 제약 안내

`github-cli`는 삭제(Delete)에 해당하는 위험 기능을 제공하지 않는다.

- `pr delete`는 커맨드 자체가 없다 — **GitHub API에 애초에 PR 삭제 개념이 없다**(PR은 항상 close만 가능).
- `issue delete`는 커맨드 자체가 없다 — GitHub REST API에 일반 사용자가 쓸 수 있는 이슈 삭제 엔드포인트가 없다(GraphQL 전용, 저장소 관리자 권한 필요).
- `issue comment delete`/`pr comment delete`는 커맨드 자체가 없다 — SDK가 제공하지 않는다.
- `repo delete`/`label delete`는 커맨드가 존재하지만 **항상 거부**하도록 설계됐다(저장소·라벨 연결이 통째로 사라지는 되돌릴 수 없는 작업이라 이 CLI에서 의도적으로 막아둔 것). 실행 전 반드시 아래 표로 위험도를 확인한다.

| 커맨드 | 되돌릴 수 있는가 | 확인 프롬프트 | 위험 범위 |
|---|---|---|---|
| `issue close` / `issue reopen` | ✅ 가능 (서로 되돌릴 수 있음) | 없음 | 삭제가 아니라 상태 변경일 뿐 |
| `pr close` / `pr reopen` | ✅ 가능 (서로 되돌릴 수 있음) | 없음 | 삭제가 아니라 상태 변경일 뿐 |
| `pr merge` | ✅ 가능 — 이력을 지우지 않으므로 `git revert`로 되돌린다 | **있음**(`--yes`·`--agent`로 skip) | base 브랜치에 커밋이 더해진다 |
| `run rerun` / `run cancel`, `run job rerun` | ✅ 가능 (재시도로 취소를, 취소로 실행 중이던 재시도를 되돌릴 수 있음) | 없음 | 실행 상태를 바꿀 뿐 데이터가 사라지지 않음 |
| `repo delete` | — | 해당 없음 | **기본으로 막는다 — 허용 목록에 있으면 확인 뒤 실행한다.** 저장소·이슈·PR·Actions·Release가 통째로 사라지는 작업이라 이 CLI에서 실행 자체를 막아뒀다. GitHub 웹 UI(Settings > Danger Zone)에서 직접 삭제해야 한다 |
| `label delete` | — | 해당 없음 | **기본으로 막는다 — 허용 목록에 있으면 확인 뒤 실행한다.** 그 라벨이 붙어 있던 모든 이슈·PR에서 연결이 되돌릴 수 없이 사라지는 작업이라 이 CLI에서 실행 자체를 막아뒀다. GitHub 웹 UI(Issues > Labels)에서 직접 삭제해야 한다 |

`repo delete`/`label delete`는 에이전트 모드 여부와 무관하게 기본으로 막힌다. 여는 방법은 플래그·환경변수가 아니라 사람이 `~/.config/hive-cli/allow.yaml`에 명령 경로를 넣는 것뿐이다(예: `github-cli:` 아래 `- repo delete`). 열려도 확인 프롬프트가 있다(`--yes`·`--agent`면 생략).

## 출력 형식

일반 모드에서는 사람이 읽기 좋은 human(텍스트/테이블) 형식이 기본이다. `config.yaml`의 `output.format`(`human` | `json` | `yaml`) 또는 매 실행 시 `--json`/`--yaml` 플래그로 바꿀 수 있다.

```bash
github-cli pr list --repo my-org/my-service            # human (테이블)
github-cli pr list --repo my-org/my-service --json     # JSON
github-cli pr list --repo my-org/my-service --yaml     # YAML
```

**`--agent`가 켜지면 이 설정과 무관하게 항상 JSON으로 고정된다.** human으로 떨어지는 경우는 없다 — 아래 "AI 에이전트 모드" 참고.

## AI 에이전트 모드

`--agent` 플래그(또는 `GITHUB_CLI_AGENT_MODE=true`, `config.yaml`의 `agent.enabled: true`)를 주면 확인 프롬프트·`$EDITOR` 없이 항상 JSON으로만 결과를 출력해 n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다. `output.format`이 무엇으로 설정돼 있든 무시하고 JSON을 강제한다 — 다른 형식으로 바꾸는 옵션은 없다.

```bash
github-cli pr list --repo my-org/my-service --agent
echo $?   # 0=성공, 2=인증 오류, 3=권한 없음, 4=리소스 없음, 5=입력 오류, 6=네트워크 오류
```

에이전트 모드에서 AI 코드리뷰 워크플로우:

```bash
# 1. PR 변경 파일·diff 조회 (파일별 unified diff 포함)
github-cli pr diff --repo my-org/my-service 42 --agent

# 2. 필요 시 파일 전체 내용 조회
github-cli file get --repo my-org/my-service src/Foo.tsx --agent

# 3. AI가 리뷰 후 인라인 댓글과 함께 리뷰 제출
github-cli pr review create --repo my-org/my-service 42 \
  --event COMMENT \
  --comment "src/main/java/com/example/Foo.java:87:리뷰 내용" --agent

# 4. 인라인 댓글 목록 조회
github-cli pr review list --repo my-org/my-service 42 --agent
```

리뷰 스레드 해결(`discussion resolve`에 대응하는 기능)은 GitHub가 REST가 아닌 GraphQL로만 지원해 아직 없다 — `docs/design.md`의 "현재 구현 한계" 참고.

성공/오류 JSON 구조는 [`docs/design.md`](docs/design.md#ai-에이전트-모드)를 참고한다.

## Agent Skill

`skills/github-cli/SKILL.md`로 [Agent Skills](https://agentskills.io) 오픈 스펙을 따르는 Skill을 제공한다(Claude Code 등에서 사용). github-cli는 전역 설치형이라, 다른 프로젝트에서 작업할 때도 자동 인식되게 하려면 Claude Code의 개인 스킬 디렉터리에 연결한다.

```bash
ln -s "$(pwd)/skills/github-cli" ~/.claude/skills/github-cli
```
