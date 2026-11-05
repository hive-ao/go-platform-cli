# go-slack-cli 설계 문서

## 개요

`go-slack-cli`는 `go-integrations-sdk/pkg/slack` 위에 얹은 CLI로, Slack 채널·스레드·사용자를 조회하고 메시지를 전송한다. 사람이 직접 사용하는 대화형 모드와 AI 에이전트(n8n, Claude Code 등)가 자동화 워크플로우에서 호출하는 비대화형 모드를 모두 지원한다.

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈명(레포) | `go-slack-cli` |
| 설치 바이너리명 | `slack-cli` |
| 언어 | Go |
| 내부 API 클라이언트 | `github.com/hive-ao/go-integrations-sdk/pkg/slack` |
| 설정 파일 | `~/.slack-cli/config.yaml` |
| 출력 형식 | human-readable(기본), JSON(`--json`), YAML(`--yaml`) |

## 운영 환경·제약

- `go-integrations-sdk/pkg/slack`가 Socket Mode(이벤트 수신)와 메시지 삭제를 제공하지 않으므로, 이 CLI에도 그런 커맨드가 없다. Socket Mode는 상시 연결이 필요한 daemon형 작업이라 이 CLI의 성격(단발 실행)과 다르다.
- **앱 토큰(`xapp-`)은 받지 않는다.** 봇 토큰(`xoxb-`)만으로 충분하다 — 앱 토큰은 Socket Mode 전용이다.
- 전역 설치형 CLI 도구다. `build.sh`가 arm64/amd64를 모두 빌드해 `dist/`에 저장하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/slack-cli`로 자동 복사한다.
- CI는 GitHub Actions(`.github/workflows/ci.yml`)다. `push`/`pull_request`마다 `go vet`·`go test`·`go build`를 돌고, 릴리스는 `.github/workflows/release.yml`이 맡는다 — main push 때 릴리스 대상 변경이 있으면 자동 태그 `vX.Y.Z` → 일반 빌드(이 저장소 Release) + garble 빌드(`scripts/release/check-strings.sh` 문자열 점검·`json-diff.sh` JSON 대조 통과 뒤 hive-ao/hive-releases `slack-cli/vX.Y.Z`, Latest 아님). 비공개 SDK는 `GOPRIVATE=github.com/hive-ao/*`와 `SDK_GITHUB_TOKEN`(hive-ao 저장소 read 권한 토큰, Actions 시크릿)으로 받는다. 로컬은 `gh auth login` 자격증명으로 충분하다.
- 설정 파일 경로는 Go 공통 지침의 기본값이 아닌 `~/.slack-cli/config.yaml`을 명시적으로 사용한다 — `go-grafana-cli`/`go-kafka-cli`와 동일한 관례.

## 컴포넌트 역할과 현재 상태

| 컴포넌트 | 역할 | 상태 |
|---|---|---|
| `cmd/main` | 진입점. `internal/cli.Execute()` 호출만 담당 | 완료 |
| `internal/cli/root` | 루트 커맨드, 글로벌 플래그 파싱 | 완료 |
| `internal/cli/config` | `config init` — 봇 토큰 입력받아 설정 파일 저장 | 완료 |
| `internal/cli/channel` | 채널 목록/상세/멤버 조회 커맨드 | 완료 |
| `internal/cli/message` | 메시지 조회/전송/답글/수정 커맨드 | 완료 |
| `internal/cli/thread` | 스레드 부모 + 최근 답글 조회 커맨드 | 완료 |
| `internal/cli/user` | 사용자 목록/상세 조회 커맨드 | 완료 |
| `internal/cli/dm` | DM 전송 커맨드 | 완료 |
| `internal/cli/cliutil` | 에이전트 모드 JSON 래핑·exit code, SDK 클라이언트 연결, 메시지 리스트 공유 결과 타입, 에이전트 모드 사전 판별 | 완료 |
| `internal/config` | config.yaml 로드 + 우선순위 병합(Flag > Env > config.yaml) | 완료 |
| `internal/output` | human/json/yaml 출력 포매터 | 완료 |

## 디렉토리 구조

```
go-slack-cli/
├── cmd/
│   └── main.go               진입점. internal/cli.Execute() 호출만
├── internal/
│   ├── cli/
│   │   ├── root.go           루트 커맨드, 글로벌 플래그
│   │   ├── cliutil/
│   │   │   ├── agent.go      WriteResult() — 에이전트 모드 JSON 성공 래핑
│   │   │   ├── error.go      PrintAgentError()/ExitCode() — JSON 오류 래핑 + exit code 분류
│   │   │   ├── detect.go     ResolveAgentMode() — RunE 진입 전 에이전트 모드 사전 판별
│   │   │   ├── client.go     Connect() — config 로드 + SDK 클라이언트 생성을 한 번에
│   │   │   ├── message.go    MessageListResult — message list/thread view가 공유하는 결과 타입
│   │   │   ├── resolve.go    ResolveChannel()(채널 이름 → ID)·HintNotInChannel()
│   │   │   ├── names.go      NameCache — 작성자·멘션 이름 풀기(users.info, ID당 1회)
│   │   │   └── timespec.go   ParseTimeSpec()(ts·2h·RFC3339 → ts)·Truncate()
│   │   ├── config/
│   │   │   ├── config.go     config 서브커맨드 진입점
│   │   │   └── init.go       config init — 봇 토큰 프롬프트(마스킹) 또는 플래그로 입력받아 저장
│   │   ├── channel/
│   │   │   ├── channel.go    channel 서브커맨드 진입점, 공유 결과 타입
│   │   │   ├── list.go       channel list
│   │   │   ├── view.go       channel view
│   │   │   └── members.go    channel members
│   │   ├── message/
│   │   │   ├── message.go    message 서브커맨드 진입점, sentResult
│   │   │   ├── list.go       message list
│   │   │   ├── send.go       message send
│   │   │   ├── reply.go      message reply
│   │   │   └── update.go     message update
│   │   ├── thread/
│   │   │   ├── thread.go     thread 서브커맨드 진입점
│   │   │   └── view.go       thread view
│   │   ├── user/
│   │   │   ├── user.go       user 서브커맨드 진입점, 공유 결과 타입
│   │   │   ├── list.go       user list
│   │   │   └── view.go       user view
│   │   └── dm/
│   │       ├── dm.go         dm 서브커맨드 진입점, sentResult
│   │       └── send.go       dm send
│   ├── config/
│   │   ├── config.go         config 구조체, 코드 기본값(defaultConfig)
│   │   ├── resolve.go        우선순위 병합 로직 + 프로필 선택(Profiles·ProfileError) + ResolvePath()
│   │   └── save.go           SaveDefault() — 선택된 프로필의 bot_token만 갱신, 나머지 섹션 보존
│   └── output/
│       ├── formatter.go      human / json / yaml 출력
│       └── table.go          테이블 렌더러
├── docs/
│   └── design.md
├── changelog/
├── dist/                     빌드 산출물 (커밋 금지)
├── go.mod
├── go.sum
├── build.sh
├── README.md
└── CHANGELOG.md
```

`message list`와 `thread view`가 둘 다 `[]api.Message`를 다루는데, 서로 다른 CLI 서브커맨드 패키지(`message`/`thread`)라 한쪽이 다른 쪽의 타입을 직접 참조하면 형제 패키지 간 결합이 생긴다(`~/.claude/guidelines/go.md`의 패키지 경계 원칙). 그래서 공유 결과 타입(`MessageListResult`)을 두 패키지의 공통 상위 계층인 `cliutil`에 뒀다 — `cliutil.Connect`/`WriteResult`처럼 이미 모든 커맨드가 의존하는 자리다.

## 설정 (`~/.slack-cli/config.yaml`)

3단계 우선순위로 병합한다.

```
CLI 플래그 옵션 > 환경변수 > config.yaml
```

### config.yaml 전체 스키마

```yaml
# ~/.slack-cli/config.yaml

default:
  bot_token: "xoxb-xxxxxxxxxxxx"
  timeout: 30
  # profile: work                 # 선택, 기본 프로필 이름

# profiles:                       # 선택, 워크스페이스 여럿. 각 프로필은 default.bot_token을 물려받지 않는다
#   work:
#     bot_token: "xoxb-work-..."

output:
  format: "human"
  color: true
  pager: true
  date_format: "2006-01-02 15:04"

agent:
  enabled: false
```

### 연결 프로필

`profiles.<이름>.bot_token` + `default.profile`(기본 프로필 이름). 선택 순서 `--profile` → `SLACK_CLI_PROFILE` → `default.profile` → `default`. `Load`가 선택된 프로필의 토큰을 `cfg.Default.BotToken`에 채우므로 명령 코드는 그대로 `cfg.Default.BotToken`을 읽는다(`cfg.Active`가 선택된 이름).

- `profiles`가 없거나 `profiles.default`가 없으면 `default.bot_token` 자체가 프로필 `default`다 — 기존 파일 동작 불변.
- 프로필에 없는 토큰은 `default.bot_token`으로 채우지 않는다. `--bot-token`·`SLACK_CLI_BOT_TOKEN`이 선택된 프로필 값을 덮는다. `default.timeout`·`output`·`agent`는 프로필과 무관한 전역 값이다.
- 없는 프로필은 `config.ProfileError` → exit 5, `--agent` code `invalid_argument`.
- `config init`은 선택된 프로필에 쓴다 — `default`(그리고 `profiles.default`가 없을 때)면 `default.bot_token`, 그 외는 `profiles.<이름>.bot_token`.
- `config profile list`는 이름·기본 여부만 출력한다. 계정에 묶인 로컬 상태(캐시·등록부)가 없어 프로필별 경로 분리는 없다.

### 환경변수 매핑

| 환경변수 | 설명 | config.yaml 대응 |
|---|---|---|
| `SLACK_CLI_PROFILE` | 연결 프로필 선택 | `default.profile` |
| `SLACK_CLI_BOT_TOKEN` | Slack 봇 토큰 | 선택된 프로필의 `bot_token`을 덮음 |
| `SLACK_CLI_OUTPUT` | 출력 형식 | `output.format` |
| `SLACK_CLI_AGENT_MODE` | AI 에이전트 모드 활성화 | `agent.enabled` |

## 컴포넌트 간 데이터 흐름

```
[CLI Layer]  internal/cli/channel, internal/cli/message, internal/cli/thread,
             internal/cli/user, internal/cli/dm
      │  (파싱된 플래그)
      ▼
[Config Resolver]  internal/config/resolve.go
  우선순위: Flag > Env(SLACK_CLI_*) > config.yaml
      │
      ▼
[cliutil.Connect]  internal/cli/cliutil/client.go
  config 로드 + api.NewClient(botToken, timeout) 한 번에
      │
      ▼
[SDK Client]  github.com/hive-ao/go-integrations-sdk/pkg/slack (외부 SDK, `api` 별칭)
  - slack-go/slack 기반, Slack Web API 호출
  - Socket Mode(수신)·메시지 삭제 없음
      │
      ▼
[Output Formatter]  internal/output/formatter.go
  human / json / yaml 분기 출력
```

## 커맨드 개요 (외부 인터페이스)

### 글로벌 플래그

```
--config string    설정 파일 경로 (기본값: ~/.slack-cli/config.yaml)
--profile string   연결 프로필 이름 (기본값: SLACK_CLI_PROFILE → default.profile → default)
--bot-token string  Slack 봇 토큰 (config 오버라이드)
--json / --yaml      출력 형식 지정
--no-color            컬러 출력 비활성화
--agent               AI 에이전트 모드 (항상 JSON 출력)
```

### config

- `config profile list` — 연결 프로필 이름·기본 여부. 봇 토큰은 출력하지 않는다. `--profile`이 없는 이름이어도 실패하지 않는다.
- `config init [--bot-token]` — 봇 토큰을 선택된 프로필에 저장한다. 플래그로 주어지지 않으면 대화형 프롬프트로 물어본다(`term.ReadPassword`로 에코 없이 입력). 비대화형 실행인데 값이 없으면 에러.

### channel

채널을 받는 모든 커맨드(`channel view/members`, `message *`, `thread view`)는 ID 또는 이름(`#` 선택)을 받는다(`cliutil.ResolveChannel`). Slack ID 모양(`C/G/D` + 대문자·숫자 8자 이상)은 그대로 쓰고, 나머지는 `conversations.list`에서 이름이 정확히 같은 채널을 찾는다. 없으면 이름에 인자가 들어간 채널을 최대 5개 오류에 담는다(`api.ErrChannelNotFound`를 감쌈, code `"error"`). `not_in_channel`은 "봇을 초대하라"는 안내로 바꿔 보인다 — 채널 가입은 워크스페이스에 보이는 행동이라 CLI가 스스로 하지 않는다.

- `channel list [--types] [--query] [--limit]` — 채널 목록. `--types` 생략 시 `public_channel,private_channel`. `--query`는 이름 부분 일치(대소문자 무시), `--limit`은 최대 개수(0이면 제한 없음).
- `channel view <channel>` — 채널 상세(토픽·목적 포함).
- `channel members <channel>` — 멤버 ID 목록.

### message

- `message list <channel> [--limit] [--oldest] [--latest] [--query] [--threads-only] [--scan-limit] [--max-chars] [--user-names]` — 최근 메시지(최신순). SDK `ListMessagesPage`로 페이지(필터가 있으면 100개)씩 읽어 `--threads-only`(`reply_count > 0`)·`--query`(본문 부분 일치, 대소문자 무시)로 거르고, 거른 뒤 `--limit`개(기본 20, 0이면 제한 없음)가 차거나 `--scan-limit`(기본 1000)개를 훑으면 멈춘다. `--oldest`/`--latest`는 Slack ts·상대 시간(`30m`·`2h`·`3d`·`1w`)·RFC3339를 받아 API에 그대로 범위로 넘긴다. 결과 행에 `reply_count`·`latest_reply`(스레드 부모만), `user_name`, `truncated`(`--max-chars`로 잘렸을 때, 글자 수는 rune 기준 + `…`)가 붙는다.
- `message send <channel> --text [--code]` — 메시지 전송. 반환값은 timestamp.
- `message reply <channel> <thread-ts> --text [--code]` — 스레드 답글.
- `message update <channel> <timestamp> --text` — 메시지 수정.

### thread

- `thread view <channel> <thread-ts> [--limit] [--latest] [--max-chars] [--user-names]` — 부모 메시지 + 최근 `--limit`개 답글(기본 20, 0이면 전부, 오래된 순). **첫 원소는 스레드의 부모 메시지다**. Slack은 답글을 오래된 순으로만 주므로 SDK `ListThreadRepliesLatest`가 전 페이지를 읽고 최근 것만 남긴다. 더 이전 답글은 받은 가장 오래된 답글의 ts를 `--latest`로 주어 거슬러 읽는다. 잘렸으면 사람 모드는 stderr에 안내 한 줄, `--agent`는 `meta.total`(전체 답글 수, 부모의 `reply_count`)·`meta.truncated`.
- 작성자 이름·멘션(`<@U…>` → `@이름`)은 `users.info`를 ID당 한 번 불러 푼다(`cliutil.NameCache`). 조회가 실패하면(`users:read` 없음 등) ID를 그대로 둔다 — 이름 때문에 읽기가 실패하지 않게. `--user-names=false`로 끈다.

### user

- `user list` — 워크스페이스 사용자 목록.
- `user view <id>` — 사용자 상세.

### dm

- `dm send <user> --text [--code]` — 다이렉트 메시지 전송(대화 열기 + 전송을 CLI 한 번 호출로 처리).

## AI 에이전트 모드

### 활성화 우선순위

1. `--agent` 플래그
2. `SLACK_CLI_AGENT_MODE=true` 환경변수
3. `config.yaml`의 `agent.enabled: true`

### 성공/오류 JSON 구조

성공 시:

```json
{
  "status": "success",
  "data": { ... }
}
```

`thread view`만 `"meta": {"total": <전체 답글 수>, "truncated": <최근 --limit개만 돌려줬으면 true>}`를 더한다(`pkg/agent.Meta`).

오류 시:

```json
{
  "status": "error",
  "error": { "code": "error", "message": "..." }
}
```

`code`는 HTTP 상태 코드가 아니라 의미 기반 문자열이다(`go-kafka-cli`와 동일한 체계) — Slack Web API는 거의 항상 HTTP 200에 `{"ok":false,"error":"..."}` 형태로 실패를 담아 보내, HTTP 상태 코드가 실패 여부를 가리키지 않는다. 네 값을 쓴다: `"invalid_argument"`(설정 파일에 없는 프로필 지정), `"timeout"`(`context.DeadlineExceeded` 또는 `net.Error.Timeout() == true`), `"network"`(연결 거부·리셋 등 그 외 `net.Error`), `"error"`(그 외 전부 — Slack이 반환하는 `invalid_auth`, `channel_not_found`, rate limit 등 `{"ok":false}` 오류가 전부 여기 속한다). 종료 코드 매핑: `5`=invalid_argument, `6`=timeout/network, `1`=그 외 전부.

## 비자명한 설계 결정

- **에러 코드가 문자열인 이유**: `go-kafka-cli`와 같은 이유다. Slack Web API의 실패는 HTTP 상태가 아니라 응답 바디의 `{"ok":false}`로 표현되므로, HTTP 상태 코드를 흉내 내면 오히려 오해를 준다.
- **rate limit을 별도 코드로 분리하지 않은 이유**: slack-go는 rate limit을 `*slack.RateLimitedError`(재시도 대기 시간 포함)로 반환하지만, 실제 rate limit을 트리거해 검증할 방법이 없어(호출량이 매우 커야 발생) 지금은 일반 `"error"`로 묻어둔다. 필요해지면 `errors.As`로 분리해 `"rate_limited"` 코드와 `Retry-After`를 노출하는 별도 작업으로 다룬다.
- **`message list`/`thread view`의 결과 타입을 `cliutil`에 둔 이유**: 위 "디렉토리 구조" 절 참고.
- **DM이 `open + send` 두 단계를 CLI 한 번 호출로 묶은 이유**: Slack API 자체가 DM 채널을 먼저 열어야(`conversations.open`) 그 결과로 받은 채널 ID로 메시지를 보낼 수 있는 2단계 구조다. 매번 채널 ID를 먼저 조회하게 하면 AI 호출 쪽에서 불필요한 중간 단계가 생겨, SDK의 `PostDM`이 이미 두 호출을 묶었고 CLI는 그대로 위임한다.
