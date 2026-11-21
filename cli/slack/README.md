# go-slack-cli

`go-integrations-sdk/pkg/slack` 위에 얹은 CLI다. Slack 채널·스레드·사용자를 조회하고 메시지를 전송한다. 사람이 직접 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화 도구가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**Socket Mode(이벤트 수신)와 메시지 삭제는 제공하지 않는다** — 내부적으로 쓰는 SDK 자체가 그 기능을 갖고 있지 않기 때문이다. 자세한 배경은 [`docs/design.md`](docs/design.md)를 참고한다.

## Slack 봇 토큰 발급

이 CLI는 봇 토큰(`xoxb-`)만 쓴다(Socket Mode용 앱 토큰 `xapp-`는 불필요). [api.slack.com/apps](https://api.slack.com/apps)에서 앱을 만들고 **OAuth & Permissions → Bot Token Scopes**에 아래 스코프를 추가한 뒤 워크스페이스에 설치하면 `xoxb-`로 시작하는 토큰이 발급된다.

| 스코프 | 이 CLI가 호출하는 API | 필요한 이유 |
|---|---|---|
| `channels:read` | `conversations.list`/`.info`/`.members` (공개 채널) | `channel_list`/`channel_view`/`channel_members` |
| `groups:read` | 위와 동일 (비공개 채널) | 비공개 채널도 같은 커맨드로 조회 |
| `channels:history` | `conversations.history`/`.replies` (공개 채널) | `message_list`/`thread_view` |
| `groups:history` | 위와 동일 (비공개 채널) | 비공개 채널 메시지·스레드 조회 |
| `users:read` | `users.list`/`.info` | `user_list`/`user_view` |
| `chat:write` | `chat.postMessage`/`.update` | `message_send`/`message_reply`/`message_update`/`dm_send` |
| `im:write` | `conversations.open` | `dm_send`가 DM 채널을 여는 데 필요 |
| `chat:write.public`(선택) | — | 봇을 초대하지 않은 공개 채널에도 바로 전송하려면 필요. 안 넣으면 전송 전에 `/invite @봇이름`으로 그 채널에 봇을 초대해야 한다(비공개 채널은 이 스코프와 무관하게 항상 초대 필요) |

이 CLI에는 `conversations.join`을 감싸는 커맨드가 없다 — 초대는 Slack 쪽에서 사람이 해야 한다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 모두 `dist/`에 빌드하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/slack-cli`로 자동 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 없다면 셸 설정에 추가해야 한다.

설치 후 `~/.slack-cli/config.yaml`이 없으면(대화형 터미널에서 실행한 경우) 봇 토큰만 물어본 뒤 최소 설정 파일을 생성한다. 나머지 옵션(`output.*`/`agent.*`)은 [`docs/design.md`](docs/design.md#configyaml-전체-스키마)를 참고해 필요할 때 직접 추가한다.

## 필요한 봇 스코프

`chat:write`, `channels:read`, `groups:read`, `channels:history`, `groups:history`, `users:read`, `im:write`

## 릴리스 (GitHub Release)

main에 릴리스 대상 변경(`cmd/`·`internal/`·`go.mod`·`go.sum`)이 머지되면 GitHub Actions(`.github/workflows/release.yml`)가 다음 버전 태그 `vX.Y.Z`를 단다(마지막 태그 이후 `feat` 커밋이 있으면 minor, 아니면 patch). 그리고 darwin·linux × arm64/amd64 바이너리를 이 저장소 GitHub Release에 `slack-cli-<os>-<arch>`(`slack-cli-darwin-arm64`·`slack-cli-darwin-amd64`·`slack-cli-linux-arm64`·`slack-cli-linux-amd64`)로 올린다. 같은 이름의 garble 난독화 빌드본은 공개 저장소 [hive-ao/hive-releases](https://github.com/hive-ao/hive-releases)의 `slack-cli/vX.Y.Z` Release(Latest 아님)에 올라가 토큰 없이 받을 수 있다. 사람이 태그를 치지 않는다. 문서만 바뀐 머지는 릴리스하지 않는다. 재시도·강제 릴리스는 Actions에서 release.yml을 main으로 Run workflow 한다. 비공개 SDK는 저장소 시크릿 `SDK_GITHUB_TOKEN`, 공개 업로드는 시크릿 `HIVE_RELEASES_TOKEN`·변수 `PUBLIC_RELEASE_REPO`를 쓴다.

## 설정

설정 파일 기본 경로는 `~/.slack-cli/config.yaml`이며, `--config` 플래그로 다른 경로를 지정할 수 있다.

```bash
slack-cli config init
```

봇 토큰(`xoxb-...`)만 입력받아(화면에 표시되지 않음) 저장한다. `--bot-token` 플래그로 미리 값을 줄 수도 있다.

우선순위: `CLI 플래그 > SLACK_CLI_* 환경변수 > config.yaml`

`SLACK_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다. 이 값이 있으면 설정을 파일에 저장하는 명령은 종료 코드 2로 거절한다.

### 연결 프로필 (워크스페이스 여럿)

봇 토큰(워크스페이스) 하나가 아니라 여럿을 쓰려면 최상위 `profiles.<이름>.bot_token`에 적는다. **`profiles`가 없는 기존 파일은 프로필 `default`로 읽어 동작이 그대로다.**

```yaml
default:
  profile: work            # 기본 프로필 (생략하면 default = 위 default.bot_token)
  bot_token: "xoxb-..."
profiles:
  work:
    bot_token: "xoxb-work-..."
```

- 선택 순서: `--profile` → `SLACK_CLI_PROFILE` → `default.profile` → `default`. 없는 프로필은 오류(`--agent`에서는 code `invalid_argument`, exit 5).
- `--bot-token`·`SLACK_CLI_BOT_TOKEN`은 선택된 프로필의 토큰을 덮는다.
- 프로필에 토큰이 없으면 `default.bot_token`으로 채우지 않는다(다른 워크스페이스 토큰과 섞이지 않게). `default.timeout`·`output`·`agent`는 전역이다.
- `slack-cli config init --profile <이름>` — 그 프로필에 토큰을 저장한다.
- `slack-cli config profile list` — 프로필 이름·기본 여부(봇 토큰은 출력하지 않는다).

## 사용법

```bash
slack-cli --help
```

### 전체 커맨드

`<channel>`은 채널 ID 또는 이름(`#` 선택)이다. 못 찾으면 이름이 비슷한 채널을 오류에 담는다. 작성자와 `<@U…>` 멘션은 이름으로 풀어 표시한다(`--user-names=false`로 끈다). 봇이 채널 멤버가 아니면 읽을 수 없고 초대하라는 오류를 낸다(자동 가입하지 않는다). 시간 값은 Slack ts · `2h`/`3d`/`1w` · RFC3339.

| 커맨드 | 설명 |
| `api <API 메서드> [-f key=value]...` | Slack Web API 메서드를 직접 부른다. 조회 메서드는 그대로, 그 밖은 **허용 목록 `api chat.postMessage` 등** — 아래 「api」 |
|---|---|
| `config init [--bot-token]` | 봇 토큰을 입력받아(생략 시 프롬프트) 선택된 프로필에 저장 |
| `config profile list` | 연결 프로필 이름·기본 여부 조회 (토큰 제외) |
| `channel list [--types] [--query] [--limit]` | 채널 목록 조회 (기본: public+private, 이름 부분 일치·개수 제한) |
| `channel view <channel>` | 채널 상세(토픽·목적) 조회 |
| `channel members <channel>` | 채널 멤버 ID 목록 조회 |
| `message list <channel> [--limit] [--oldest] [--latest] [--query] [--threads-only] [--scan-limit] [--max-chars] [--user-names]` | 채널 최근 메시지 조회 (기본 20). 스레드 찾기: `--threads-only`(답글 있는 것만)·`--query`(본문 검색)·`--oldest 3d`(기간) — 받아 온 창(최대 `--scan-limit`, 기본 1000) 안에서 거르고 `--limit`은 거른 뒤 개수. 스레드 부모는 `reply_count`·`latest_reply`가 붙는다 |
| `message send <channel> --text [--code]` | 메시지 전송 |
| `message reply <channel> <thread-ts> --text [--code]` | 스레드 답글 전송 |
| `message update <channel> <timestamp> --text` | 메시지 수정 |
| `thread view <channel> <thread-ts> [--limit] [--latest] [--max-chars] [--user-names]` | 부모 메시지(첫 원소) + 최근 답글 `--limit`개(기본 20, 0이면 전부). 이전 답글은 `--latest <ts>`로. `--agent`면 `meta.total`(전체 답글 수)·`meta.truncated` |
| `user list` | 워크스페이스 사용자 목록 조회 |
| `user view <id>` | 사용자 상세 조회 |
| `dm send <user> --text [--code]` | 다이렉트 메시지 전송 |

### api — 범용 호출

타입 명령에 없는 조회는 `slack-cli api <API 메서드>`로 한다(새 조회마다 SDK·명령을 더하지 않는다). 위험한 것만 CLI가 거른다.

```bash
slack-cli api conversations.history -f channel=C123 -f limit=5
slack-cli api users.lookupByEmail -f email=a@b.com
```

| 메서드 | 판정 |
|---|---|
| `auth.test` · 마지막 마디가 `list`·`info`·`history`·`replies`·`members`인 것 · `users.lookupByEmail`·`users.getPresence`·`users.profile.get` · `search.*` | 그대로 보낸다 |
| 그 밖(`chat.postMessage`·`conversations.create` …) | 기본으로 막힌다(`not_allowed`). 사람이 `~/.config/hive-cli/allow.yaml`의 `slack-cli:` 아래에 `- api chat.postMessage`처럼 메서드 이름을 적으면 열린다 |
| 마지막 마디가 `delete`로 시작(`chat.delete`·`files.delete`) | 늘 막힌다(SDK가 거부) |

- `-f key=value`(매개변수, 반복). `-X`·`--input`은 없다.
- 응답 JSON을 그대로 돌려준다(`--agent`는 `data`에). 읽기 목록은 `cli/slack/internal/cli/apicmd/api.go`의 `IsRead`.

### 예시

```bash
# 채널 목록/상세
slack-cli channel list
slack-cli channel view C0123ABCD

# 메시지 전송 및 스레드 답글
ts=$(slack-cli message send C0123ABCD --text "배포 시작" --json | jq -r .timestamp)
slack-cli message reply C0123ABCD "$ts" --text "배포 완료" --code

# DM 전송
slack-cli dm send U0123ABCD --text "확인해주세요"
```

## 출력 형식

일반 모드에서는 사람이 읽기 좋은 human(텍스트/테이블) 형식이 기본이다. `config.yaml`의 `output.format`(`human` | `json` | `yaml`) 또는 매 실행 시 `--json`/`--yaml` 플래그로 바꿀 수 있다.

```bash
slack-cli channel list            # human (테이블)
slack-cli channel list --json     # JSON
slack-cli channel list --yaml     # YAML
```

**`--agent`가 켜지면 이 설정과 무관하게 항상 JSON으로 고정된다.**

## AI 에이전트 모드

`--agent` 플래그(또는 `SLACK_CLI_AGENT_MODE=true`, `config.yaml`의 `agent.enabled: true`)를 주면 항상 JSON으로만 결과를 출력해 n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.

```bash
slack-cli channel list --agent
echo $?   # 0=성공, 6=타임아웃/네트워크 오류, 1=그 외(Slack의 invalid_auth 등 API 오류 포함)
```

성공/오류 JSON 구조는 [`docs/design.md`](docs/design.md#ai-에이전트-모드)를 참고한다.
