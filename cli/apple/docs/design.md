# apple-cli 설계

## 목적

하이브 비서 앱이 맥의 메일·메모·캘린더·iCloud 드라이브를 읽고 쓰게 한다. 요구 원문(사람, 2026-12-10): 「단순하게 만들지마라 api 연동이다.」 — 다만 Apple에는 이 제품들의 공개 HTTP API가 없다(iCloud 웹 API는 비공개·비문서). 그래서 맥에 깔린 앱을 자동화한다.

## 결정

| 결정 | 이유 |
|---|---|
| SDK·`pkg/<이름>` 클라이언트를 만들지 않는다 | 호출할 HTTP API가 없다. 앱 자동화는 CLI 안 `internal/osa`가 맡는다 |
| 메일·메모·캘린더는 `osascript -l JavaScript`(JXA)로 부른다. 스크립트는 `internal/cli/scripts.go`의 상수이고 사용자 글은 `argv`로만 넘긴다 | 소스에 글을 붙이면 제목·본문이 스크립트가 된다(인젝션). JXA는 `JSON.stringify`로 구조화된 출력이 쉽다 |
| 캘린더도 EventKit 없이 Calendar 앱의 osascript로 | 릴리스 `scripts/release/build.sh`가 `CGO_ENABLED=0` 교차 빌드(실측)라 cgo가 필요한 EventKit은 못 쓴다. Swift 도우미 바이너리는 배포물이 둘이 되고 서명·공증이 따라와 보류한다 — osascript가 모자라면(알림·참석자 등) 그때 도우미를 따로 결정한다 |
| `api` 명령을 두지 않는다 | 우회할 HTTP API가 없다(「해당하면」). `pkg/rawapi`를 쓰지 않는다 |
| 인증은 맥 권한이다. `auth login\|status\|logout`·`verify`는 앱마다 가벼운 호출(`accounts().length` 등)로 권한을 건드려 보고, 거절이면 `permission` 행과 안내를 낸다 | 권한 창은 앱을 처음 부를 때만 뜬다 — 미리 한꺼번에 받게 한다. TCC 상태를 묻는 공개 API가 없어 「건드려 보기」가 유일한 검사다. `logout`은 맥 설정을 바꾸지 않고 방법만 안내 |
| 오류 분류는 osascript stderr 문자열(`-1743` 자동화 거절, `-1728` 대상 없음, `-10814`·`-600` 앱 없음)로 한다 | osascript가 종료 코드로 구분해 주지 않는다. 안 맞는 것은 `osascript`(종료 1)로 떨어져 원문이 그대로 보인다 |
| 되돌릴 수 없는 것은 `pkg/guard`: `mail send`(보낸 메일은 취소 불가), `drive get\|put --force`(덮어쓰기). 삭제 명령은 만들지 않는다 | 저장소 규칙. 새 일정·새 메모·덧붙이기는 사용자가 지울 수 있어 열어 둔다 |
| 드라이브는 파일 조작만 — 폴더 밖 경로(`..`·밖을 가리키는 링크)는 `usage`, 쓰기는 임시 파일 뒤 이름 바꾸기, 기존 파일 덮어쓰기는 `--force`+허용 목록 | 에이전트가 이 명령으로 임의 경로를 읽고 쓰는 통로가 되지 않게 한다 |
| macOS가 아니면 `mac_only`(종료 6). 드라이브는 `APPLE_CLI_DRIVE_DIR`이 있을 때만 예외 | 빌드는 모든 OS 대상이지만(릴리스 4개 대상) 동작은 맥 전용 |

## 구조

```
cli/apple/
├── cmd/main.go
├── internal/osa/        osascript 실행·오류 분류 (Runner.Goos로 맥 전용 판정)
├── internal/cli/        root · mail · notes · calendar · drive · auth(verify) · scripts(JXA) · run(출력 헬퍼)
└── internal/cli/cliutil 에이전트 모드·오류 분류·종료 코드·가드·확인 프롬프트
```

## 한계와 남은 것

- JXA 스크립트는 맥·계정이 있어야 끝까지 확인된다. 이 저장소 테스트는 가짜 osascript(`APPLE_CLI_OSASCRIPT_BIN`)로 인자 전달·출력 해석·오류 분류·가드를 본다. 라이브 확인은 사람 맥에서 `apple-cli verify`로 시작한다.
- Mail 대용량 편지함은 `messages` 순회가 느릴 수 있어 `--limit`을 둔다. 메일 첨부·답장·이동·읽음 표시는 아직 없다.
- 하이브 설정 표준의 `config schema|get|export|apply|verify`는 MCP 몫이다 — 이 CLI는 하이브를 모르고 설정 파일도 없다(비밀 값 없음).
