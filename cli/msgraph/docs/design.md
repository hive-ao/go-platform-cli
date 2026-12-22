# m365-cli 설계

## 개요

`cli/msgraph`(바이너리 `m365-cli`)는 `pkg/msgraph`(Microsoft Graph v1.0 클라이언트) 위에 얹은 CLI다. 메일·캘린더·To Do·OneDrive·OneNote와 범용 `api`를 덮는다. 요구 원문(하이브 할일 #818a449b): "단순하게 만들지마라 api 연동이다." — 목록의 제품마다 읽기·쓰기 주요 자원을 다 둔다.

구조는 `cli/youtube`(OAuth 사용자 동의 CLI)를 따랐다. 클라이언트는 이 저장소 `pkg/msgraph`(독립 모듈, 표준 라이브러리만)에 있고 SDK(go-integrations-sdk)에는 없다 — 루트 `docs/design.md` 결정(#45a12f7f).

## 결정

| 결정 | 이유 |
|---|---|
| 리소스는 `Object`(디코드된 JSON)로 돌려준다 | Graph가 주는 필드를 구조체에 가두지 않는다. 사람용 표는 CLI가 필요한 칸만 뽑는다(`cliutil.Col`) |
| OAuth를 직접 구현(표준 라이브러리) — 인가 코드 + PKCE, 루프백 `http://localhost:<포트>`, 공용 클라이언트 | 흐름이 짧아 의존을 늘릴 이유가 없고, 직접 쓰면 `RefreshSource.Save`가 실패할 때 호출을 실패시키는 순서(저장 먼저)를 우리가 정할 수 있다 |
| 클라이언트는 내 `client_id`, 없으면 내장(`builtin.go`, id만). 토큰 파일에 `builtin_client`를 남긴다 | Azure 앱 없이도 로그인하게 한다. 토큰은 발급한 클라이언트로만 갱신된다 |
| `profiles.<이름>`이 프로필마다 클라이언트·토큰을 갖는다. 토큰은 물려받지 않고, 클라이언트를 적은 항목은 `default`의 클라이언트·`tenant`·`scopes`도 물려받지 않는다. `youtube`·`google`과 같은 규칙이다 | 프로필마다 다른 계정·인증 방식을 둔다. 회사 `tenant`가 개인 계정 프로필에 섞이지 않게 |
| 삭제 메서드는 클라이언트에 없다. `api`는 DELETE를 열지 않는다 | 저장소 규칙. 테스트가 명령 트리의 `delete·remove·rm·destroy·purge·empty` 이름을 막는다 |
| 되돌릴 수 없는 것만 `pkg/guard`: `mail send`, `mail draft send`, `calendar event respond`, `calendar event create --attendee`, `drive share`, `drive upload --overwrite`, `api <METHOD>` | 보낸 메일·응답·초대·공유 링크는 회수할 수 없다. 덮어쓰기는 내용을 잃는다. 그 밖은 초안·이동·표시처럼 되돌릴 수 있다 |
| 업로드·폴더 만들기는 충돌하면 실패(`conflictBehavior=fail`) | 실수로 덮어쓰지 않는다. 덮어쓰기는 위 가드 |
| 큰 파일(4MiB 초과)은 업로드 세션(10MiB 조각). 세션 URL에는 Bearer를 보내지 않는다 | 세션 URL은 미리 인증돼 있고, 토큰을 Graph 밖으로 보내지 않는다. `@odata.nextLink`도 Graph 호스트 밖이면 따라가지 않는다 |
| 오류 종료 코드 2 인증·3 인자·4 없음·5 제한(429)·6 네트워크·7 금지·8 `not_allowed`·1 그 밖 | `cli/youtube`와 같은 틀 + `not_allowed` |
| 동의 오류(AADSTS65001·90094·90095·650057, `consent_required`)는 원문 대신 안내로 바꾼다 | 회사 계정은 관리자 동의가 필요할 수 있다. 안내에 `adminconsent?client_id=…` 주소를 넣고, 로그인으로는 못 고치니 `auth login` 힌트는 붙이지 않는다 |

## 리프레시 토큰 회전 — 하이브 키 저장소 정본과 어긋나지 않게

문제: 정본은 하이브 키 저장소(`auth.refresh_token`을 `M365_CLI_CONFIG_DATA`로 받는다). Microsoft는 갱신 때 새 리프레시 토큰을 줄 수 있고 옛 값은 무효가 된다. CLI가 새 값을 자기 설정에만 쓰면 정본이 낡는다.

결정:

1. **CLI가 새 값을 먼저 토큰 파일(`~/.m365-cli/token[-프로필].json`, 600)에 쓴다**(상태 파일 — `docs/tasks/20261122-config-data-env.md` 결정 5처럼 설정 YAML과 별개). 쓰기가 실패하면 그 호출을 실패시킨다(다음에 못 들어오는 것보다 낫다).
2. 토큰 파일은 시작값(설정 `auth.refresh_token`)의 **지문**(sha256 앞 12자)을 같이 기억한다. 시작값이 같으면 파일의 토큰(회전된 값)이 이기고, 시작값이 바뀌면(사람이 다시 로그인해 키 저장소에 새로 넣음) 설정 값이 이긴다. `auth login`은 지문을 현재 시작값으로 맞춰 새 로그인이 이기게 한다.
3. **하이브가 다시 들여오는 길**: `auth status --agent`의 `refreshTokenRotated`(true면 설정의 값이 낡았다 — 값은 안 보이고 `refreshTokenFingerprint`만)를 하이브/MCP 래퍼가 각 호출 뒤(또는 `config export` 때) 확인하고, true이면 `auth export --agent`로 현재 `refresh_token`을 받아 키 저장소의 정본에 쓴다. 비밀을 내는 명령은 `auth export` 하나뿐이다.
4. 실행기가 메모리 전용으로 설정을 받는 경우(`M365_CLI_CONFIG_DATA`)에도 토큰 파일은 `M365_CLI_HOME`(기본 `~/.m365-cli`)에 남는다. 디스크에 아무것도 남기지 않아야 하면 호출마다 `M365_CLI_HOME`을 임시 디렉터리로 주고 `auth export`로 값을 회수한다 — MCP 할일과 맞출 몫이다(go-mcp-server 쪽 계획자).

## 남은 것

- 라이브 확인(실계정·Azure 앱 필요)은 이 구현의 완료 조건이 아니다.
- 공유 메일함(`/users/{id}/…`), 첨부 파일 올리기·내려받기, 일정 반복 규칙 만들기, To Do 확인 목록(checklistItems)은 `api`로 부른다. 쓰임이 확인되면 명령으로 올린다.
- 릴리스(버전 올리기)는 이 구현의 범위 밖이다.
