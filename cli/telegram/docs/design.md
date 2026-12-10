# telegram-cli 설계

## 개요

텔레그램 봇 API와 사용자 계정 API(MTProto)를 한 바이너리 `telegram-cli`로 덮는다. 하이브 할일 #3f30f553(주제 #ffdc6ed0 「하이브 비서 앱용 MCP·CLI 개발과 배포」)의 한 조각이다. MCP(`go-mcp-server`의 `telegram-mcp`)는 이 CLI를 서브프로세스로 부른다.

요구 원문: 「단순하게 만들지마라 api 연동이다.」 → 봇 API만이 아니라 계정 API까지, 그리고 범용 `api` 명령.

## 결정

| 결정 | 이유 |
|---|---|
| 클라이언트는 `pkg/telegram`(이 저장소 독립 모듈) — 봇 API(`Bot`)와 계정 API(`Account`)를 한 패키지에 | 사람 답 #45a12f7f — SDK(go-integrations-sdk)에 넣지 않는다. 두 갈래가 같은 보내기 간격·flood wait 규칙을 쓴다 |
| MTProto는 **gotd/td**(`github.com/gotd/td`) | 순수 Go(cgo 없음 — 애플 cgo 금지 규칙에 맞고 크로스 빌드가 단순)인 Go MTProto 구현으로, 암호화·DC 이전·세션 직렬화·`FLOOD_WAIT` 분류(`tgerr`)를 직접 구현하지 않는다. 공식 TDLib는 C++이라 cgo가 필요하다 |
| 세션은 gotd 세션 바이트를 base64url로 만든 **세션 문자열**을 설정의 `session`에 둔다 | 하이브가 비밀 칸으로 한 값으로 들여올 수 있다. 연결 중에는 메모리 저장소(`session.StorageMemory`)만 쓰고 파일을 만들지 않는다. 로그인(`auth login`)만 설정에 저장한다 |
| 로그인은 대화형 `auth login`(사람이 터미널에서 한 번) — 에이전트 모드·비터미널은 거절 | 전화번호·로그인 코드·2단계 비밀번호는 사람만 안다 |
| 보내기 속도 제한을 클라이언트에 — 보내기 사이 최소 1초, FLOOD_WAIT·429는 30초 이하면 기다려 다시(최대 3회), 넘으면 `FloodWaitError`(종료 코드 7) | 계정 API 자동화는 계정 제한 위험이 있다(README ⚠). 상한을 넘는 대기는 호출자가 정한다 |
| 되돌릴 수 없는 것만 `pkg/guard`: `bot delete`, `auth logout`, 쓰기 `api <메서드>`. `delete*`·`logOut`·`close`는 `api`로 열리지 않는다 | 삭제된 메시지·폐기된 세션은 되돌릴 수 없다. 클라이언트에 `Delete*` 메서드는 없다 — 허용 목록으로 연 `bot delete`가 `Bot.Call("deleteMessage")`를 직접 부른다(SDK와 같은 규칙). 계정 API에는 삭제를 두지 않았다 |
| 보내기(`bot send`·`user send`)는 허용 목록에 넣지 않는다 | 보낸 메시지는 지울 수 있다(별개의 guard 명령). 보내기까지 막으면 이 CLI의 목적이 사라진다 |
| `api`는 봇 API 전용, 이름이 `get`으로 시작하면 읽기 | 봇 API 메서드는 전부 이름으로 부르는 RPC다(slack과 같은 `rawapi.CheckName`). 계정 API의 임의 RPC는 열지 않는다 — 타입 명령만 |
| 요청은 폼(`application/x-www-form-urlencoded`), 파일은 multipart | 봇 API가 항상 받는 형식. 중첩 값은 JSON 문자열 |
| 오류 문자열에서 토큰을 가린다(`net/http` 오류는 요청 URL을 담는다) | 토큰이 URL 경로에 들어간다 |
| 설정 파일 내용을 `TELEGRAM_CLI_CONFIG_DATA`로 받을 수 있다(`pkg/configsrc`) | 저장소 공통 규칙(docs/tasks/20261122-config-data-env.md). env가 있으면 `config init`·`auth login`은 2로 거절 |

## 하이브 설정 표준과의 관계

원본 CLI는 하이브를 모른다. 하이브 설정(`config schema|get|export|apply|verify`)은 MCP 래퍼의 몫이고, 래퍼가 쓰는 YAML 키는 아래다.

| 키 | kind | 비고 |
|---|---|---|
| `default.bot_token` | secret | 봇 토큰 |
| `default.api_id` | text(정수) | 계정 API id |
| `default.api_hash` | secret | |
| `default.session` | secret | `auth login`이 만든 세션 — 사람이 한 번 로그인하고 하이브가 들여온다 |
| `default.base_url` · `default.timeout` | text | |
| `profiles.<이름>.{bot_token,api_id,api_hash,session}` | | |

## 한계

- 계정 API의 숫자 id 해석은 대화 목록(최대 5쪽×100)에서 찾는다 — 목록에 없는 상대는 `@이름`·`+전화번호`로 부른다.
- 계정 API는 텍스트 보내기만 한다(파일·편집·삭제 없음). 필요해지면 `Account`에 더한다.
- `user history`·`search`는 일반 메시지만 보인다(서비스 메시지는 건너뛰고, 미디어는 캡션 본문만 나온다).
- 라이브 확인(실제 봇 토큰·계정 로그인)은 사람 계정이 필요해 이 CLI의 완료 조건에 넣지 않았다.
