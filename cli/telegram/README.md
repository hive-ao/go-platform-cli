# telegram-cli

텔레그램을 두 갈래로 덮는 CLI다. 사람이 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화가 부르는 에이전트 모드(`--agent`: 항상 JSON, 프롬프트 없음)를 함께 지원한다.

| 갈래 | 인증 | 할 수 있는 일 |
|---|---|---|
| **`bot`** — 봇 API(HTTPS) | 봇 토큰(@BotFather) | 메시지 받기(`updates`)·보내기·편집·전달·고정, 파일 올리기·내려받기, 채팅 정보·인원·관리자·구성원, 웹훅 등록·상태 |
| **`user`** — 사용자 계정 API(MTProto) | api id·api hash(my.telegram.org) + 로그인 세션 | 대화 목록·메시지 읽기·보내기·검색, 연락처, 상대 찾기 |
| **`api`** | 봇 토큰 | 타입 명령에 없는 봇 API 메서드를 이름으로 직접 호출 |

클라이언트는 이 저장소 [`pkg/telegram`](../../pkg/telegram)이다(SDK에는 두지 않는다).

## ⚠ 계정 API 사용 위험

**계정 API를 자동화에 쓰면 텔레그램이 계정을 제한하거나 정지할 수 있다.** 봇 API와 달리 사람 계정이고, 텔레그램은 비정상적인 자동 호출(짧은 시간의 대량 전송·무작위 연락처 조회·새 계정의 대량 메시지)을 감지하면 FLOOD_WAIT, 일시 제한, 영구 정지로 대응한다. 이 CLI는 다음을 넣었지만 **위험을 없애지는 못한다.**

- 보내기 사이 최소 간격 1초(`DefaultSendInterval`), 서버가 `FLOOD_WAIT_n`(봇 API는 429 `retry_after`)을 주면 **30초까지는 기다렸다 다시 보내고(최대 3회) 넘으면 기다리지 않고 종료 코드 7(`rate_limited`)로 끝낸다** — 그 시간 동안은 호출하지 않는다.
- 삭제·세션 폐기 같은 되돌릴 수 없는 동작은 허용 목록 없이는 막는다.
- 대화 목록·히스토리·검색은 `--limit` 상한을 두고 한 번에 한 번만 부른다(자동 전체 훑기 없음).

대량 전송·알림 폭주·타인에게 원치 않는 메시지를 보내는 용도로 쓰지 않는다. 봇으로 되는 일은 봇 API를 쓴다.

## 빌드·설치

```bash
make -C ../.. build              # 저장소 루트에서 전체 빌드
cd cli/telegram && ./build.sh    # 개발용 — ./dist 빌드 + ~/.local/bin 설치
```

## 설정

`--config` 또는 `~/.telegram-cli/config.yaml`(예시: [config.yaml.example](config.yaml.example)). 우선순위는 **플래그 > 환경변수 > 설정 파일**이다.

| 설정 키 | 환경변수 | 설명 |
|---|---|---|
| `default.bot_token` | `TELEGRAM_CLI_BOT_TOKEN` · `--bot-token` | 봇 토큰 |
| `default.api_id` | `TELEGRAM_CLI_API_ID` | 계정 API id(정수) |
| `default.api_hash` | `TELEGRAM_CLI_API_HASH` | 계정 API hash |
| `default.session` | `TELEGRAM_CLI_SESSION` | 로그인 세션 문자열(`auth login`이 만든다) |
| `default.base_url` | `TELEGRAM_CLI_BASE_URL` | 봇 API 서버 주소(자체 호스팅·테스트용) |
| `default.timeout` | — | 요청 제한 시간(초, 기본 30) |
| `default.profile` | `TELEGRAM_CLI_PROFILE` · `--profile` | 기본 프로필 |
| `output.format` · `agent.enabled` | `TELEGRAM_CLI_OUTPUT` · `TELEGRAM_CLI_AGENT_MODE` | 출력 형식·에이전트 모드 |
| (파일 내용 전체) | `TELEGRAM_CLI_CONFIG_DATA` | 설정 파일과 같은 YAML. 있으면 파일을 읽지도 쓰지도 않는다(설정을 저장하는 명령은 종료 코드 2로 거절) |

봇·계정이 여럿이면 `profiles.<이름>`에 `bot_token`·`api_id`·`api_hash`·`session`을 두고 `--profile`로 고른다(프로필은 `default.*`를 물려받지 않는다).

```bash
telegram-cli config init --bot-token "123:AA..."                 # 봇만 쓸 때
telegram-cli config init --api-id 12345678 --api-hash 0123…      # 계정 API를 쓸 때
telegram-cli auth login                                          # 사람이 터미널에서 한 번 — 전화번호·코드·2단계 비밀번호
telegram-cli auth status
```

`auth login`은 대화형이다(에이전트 모드·파이프 입력은 거절). 만들어진 세션 문자열은 선택한 프로필의 `session`에 저장된다. 세션은 계정 비밀번호와 같으니 남에게 보이지 않는다 — 하이브 같은 관리 도구는 설정(YAML)의 `session`을 비밀 칸으로 들여온다.

## 명령

음수 id(그룹·채널 `-100…`)는 플래그로 읽히므로 `--` 뒤에 쓴다: `telegram-cli bot send --silent -- -1001234567890 "안녕"`.

| 명령 | 설명 |
|---|---|
| `bot me` | 봇 정보(getMe) — 토큰 확인 |
| `bot send <chat> <text…\|->` | 텍스트 전송 — `--parse-mode --reply-to --thread --silent --no-preview --protect --reply-markup` |
| `bot send-file <chat> <경로\|file_id\|URL>` | `--kind document\|photo\|video\|audio\|voice\|animation --caption` |
| `bot edit <chat> <message_id> <text…>` · `bot forward <to> <from> <id>` | 편집·전달 |
| `bot action <chat> <typing…>` · `bot pin\|unpin` | 입력 중 표시·고정 |
| `bot updates` | getUpdates — `--offset --limit --timeout(롱폴링) --allowed` |
| `bot webhook set <url>` · `bot webhook info` | 웹훅 등록·상태 |
| `bot chat info\|members-count\|admins\|member` | 채팅 정보 |
| `bot file info\|download <file_id>` | 파일 정보·내려받기(`-o`, 기존 파일은 덮어쓰지 않음) |
| `bot delete <chat> <message_id>` | **허용 목록**(`bot delete`) |
| `user me\|dialogs\|history\|send\|search\|contacts\|resolve` | 계정 API — `<peer>`는 `me`·`@이름`·`+전화번호`·숫자 id |
| `auth login\|status` · `auth logout` | 로그인·상태 · **허용 목록**(`auth logout`, 서버 세션 폐기) |
| `config init` · `config profile list` | 설정 저장·프로필 조회(값은 출력하지 않는다) |
| `api <메서드> [-f k=v] [--input]` | 봇 API 직접 호출 — `get*`는 그대로, 그 밖은 허용 목록 `api <메서드>`, `delete*`·`logOut`·`close`는 열리지 않음 |

## 되돌릴 수 없는 명령 — 허용 목록

메시지 삭제(`bot delete`)·서버 세션 폐기(`auth logout`)와 쓰기 `api` 호출은 사람이 `~/.config/hive-cli/allow.yaml`에 적기 전에는 막혀 있다.

```yaml
telegram-cli:
  - bot delete
  - auth logout
  - api sendMessage
```

## 출력과 종료 코드

`--json`·`--yaml`·`--agent`. 에이전트 모드는 성공 `{"status":"success","data":…,"meta":{"total":n}}`, 실패 `{"status":"error","error":{"code":"…","message":"…"}}`(stderr).

| 종료 코드 | `error.code` | 뜻 |
|---|---|---|
| 0 | | 성공 |
| 1 | `error` | 그 밖의 오류 |
| 2 | `usage`·`not_allowed` | 사용법·설정이 env로 주어져 저장 불가 · 허용 목록에 없음 |
| 3 | `unauthorized`·`forbidden` | 401·403·로그인 안 됨 |
| 4 | `not_found` | 404 |
| 5 | `invalid_argument` | 400·없는 프로필 |
| 6 | `network`·`timeout` | 연결·시간 초과 |
| 7 | `rate_limited` | 속도 제한(flood wait) — 기다릴 수 있는 한도를 넘음 |

## 테스트

실계정 없이 돈다 — 봇 API는 `httptest` 가짜 서버, 계정 API는 `tg.Invoker` 가짜(`pkg/telegram`). 라이브 확인(봇 토큰·계정 로그인)은 사람 계정이 있어야 한다. 설계·결정은 [docs/design.md](docs/design.md).
