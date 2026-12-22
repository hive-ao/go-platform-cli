# google-cli 설계

## 개요

구글 워크스페이스(지메일·챗·캘린더·드라이브·킵) REST API를 터미널·에이전트(`--agent`)에서 다루는 CLI. 클라이언트는 이 저장소 `pkg/google`(독립 모듈, 표준 라이브러리만), CLI는 `cli/google`. 하이브 비서 앱의 MCP(`go-mcp-server/services/google-mcp`)가 이 CLI를 서브프로세스로 부른다.

## 결정

| 결정 | 이유 |
|---|---|
| 클라이언트는 `pkg/google`에 두고 SDK(go-integrations-sdk)에는 넣지 않는다 | 저장소 결정 #45a12f7f. 공개 저장소에서 `go install`이 되려면 태그 없는 SDK 패키지의 저장소 밖 `replace`를 피해야 한다 |
| `pkg/google`은 `golang.org/x/oauth2`·구글 공식 클라이언트 라이브러리 없이 표준 라이브러리만 쓴다 | OAuth(PKCE·리프레시)는 짧고, 의존성이 없으면 5개 API를 한 모듈로 덮으면서 garble 빌드·공개 릴리스가 가볍다 |
| 인증은 OAuth 2.0 설치형 앱(루프백 + PKCE) — 클라이언트는 **사용자가 자기 구글 클라우드 프로젝트에 만든 것**, 없으면 **내장 클라이언트**(`builtin.go`, id만 — 비밀 없음) | 로그인만으로도, 자기 앱으로도 쓰게 한다. 토큰은 발급한 클라이언트에 묶여 토큰 파일에 `builtin_client`를 남긴다 |
| `profiles.<이름>`이 프로필마다 클라이언트·토큰을 갖는다. 토큰은 물려받지 않고, 클라이언트를 적은 항목은 `default`의 클라이언트·scopes도 물려받지 않는다. `youtube`·`m365`와 같은 규칙이다 | 프로필마다 다른 계정·인증 방식을 둔다. `default.scopes`의 지메일이 내장 프로필의 캘린더 로그인을 깨지 않게 |
| 내장 클라이언트는 캘린더·지메일·챗만 동의를 받고 기본은 `calendar:write`다. `auth status --verify`는 API를 부르지 않고 토큰 갱신만 본다 | 내장 앱은 검증받은 범위만 연다. 동의한 범위가 무엇이든 확인이 되게 |
| 비밀 값(client_secret·refresh_token)의 정본은 하이브 키 저장소다. 이 CLI는 하이브를 모르고 설정·환경변수로만 받는다(`GOOGLE_CLI_*`, `GOOGLE_CLI_CONFIG_DATA`) | 사람 결정: 키 정보·개인 정보는 하이브 키 관리에 등록해 쓴다. 디스크에 남기지 않는 길이 `pkg/configsrc`다 |
| 다시 로그인한 토큰은 설정의 `refresh_token`보다 먼저다 — 토큰 파일에 그때 설정 토큰의 지문(`seed`)을 적고, 설정 값이 바뀌면 설정이 이긴다. `m365`와 같은 규칙 | 설정에 옛 토큰이 있는 프로필에서 다시 로그인한 값이 `auth export`로 나가게 |
| `auth login`은 설정이 env로 오면 파일에 저장하지 않고 `--print-refresh-token`으로만 토큰을 내보낸다 | env 설정(읽기 전용)과 토큰 파일 저장이 충돌하지 않게. 토큰은 사람이 키 저장소에 넣는다 |
| 동의 범위는 **서비스별 수준 프로필**(`gmail: readonly` …)로 고른다 — `auth login --services`·`default.scopes` | 사람 요구: 지메일 범위는 제품별로 최소 범위를 고르는 칸 |
| 챗·킵의 403/FAILED_PRECONDITION에는 계정 종류 안내를 붙이고 `account_type`(종료 7)으로 낸다 | 두 API가 워크스페이스 계정 전용으로 **추정**된다 — 실계정으로 확인하지 못했다. 안내는 "알려져 있다"로 쓰고 원 오류를 보존한다 |
| 클라이언트에 `Delete*` 메서드를 두지 않는다. 허용 목록으로 열린 삭제 명령은 `Client.Raw`로 DELETE를 보낸다 | 저장소 규칙(SDK와 같다) |
| 되돌릴 수 없는 것을 막는다 — 삭제 전부, 메일·챗 보내기, 휴지통 비우기, `anyone`·`domain` 공유, 참석자 알림(`--notify` ≠ none) | 요구: 삭제·휴지통 비우기·영구 삭제·보내기 취소 불가 동작을 `pkg/guard`로. 알림 메일과 링크 공유도 취소·회수할 수 없는 효과라 같이 막았다(추정: 사람이 같은 범위로 읽을 것) |
| 휴지통 이동(`trash`)은 열어 둔다 | 되돌릴 수 있다 |
| 일정 참석자 알림 기본은 `none` | 에이전트가 일정을 만져도 사람에게 메일이 나가지 않게 |
| `api` 명령은 `pkg/rawapi` — GET·HEAD 그대로, POST·PUT·PATCH는 `api <METHOD>`, DELETE는 늘 거부 | 저장소 공통 규칙. 값이 그대로 노출되는 GET 경로는 알려진 것이 없어 `Blocked`는 비웠다 |
| 인자로 받은 ID는 `url.PathEscape`해 경로에 넣는다 | `a/b`·`../`로 다른 자원·API 경로를 때리지 못하게 |
| 업로드는 multipart를 메모리에 올려 보낸다(재개 가능 업로드 없음) | 단순함. 큰 파일은 후속(재개 업로드) |
| 테스트는 httptest 가짜 서버 — 실계정 없이 | 라이브 확인은 사람 계정이 있어야 한다 |

## 미확인(실계정으로 확인할 것)

- 챗·킵이 개인 계정에서 실제로 어떤 오류를 내는지(403 `PERMISSION_DENIED`로 가정했다).
- 테스트 상태 OAuth 동의 화면의 리프레시 토큰 7일 만료, 워크스페이스 관리자 설정(앱 접근 제어)에 따른 거절 형태.
- 챗 API의 앱 인증이 아닌 **사용자 인증** 범위(`chat.spaces`·`chat.messages`·`chat.memberships`)가 조직 정책에서 허용되는지.
