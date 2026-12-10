# apple-cli

맥의 **메일·메모·캘린더·iCloud 드라이브**를 다루는 CLI다(macOS 전용). Apple에는 이 앱들의 공개 HTTP API가 없어 `api` 명령도 SDK도 계정 키도 없다 — 메일·메모·캘린더는 `osascript`(JXA)로 앱을 부르고, iCloud 드라이브는 로컬 폴더(`~/Library/Mobile Documents/com~apple~CloudDocs`)를 파일로 읽는다. cgo를 쓰지 않아 다른 CLI와 같은 `CGO_ENABLED=0` 교차 빌드로 만들어진다. 주 소비자는 AI 에이전트·MCP(`--agent`)이고, 사람이 써도 된다. 배경과 결정은 [`docs/design.md`](docs/design.md).

**되돌릴 수 없는 명령(`mail send`·`drive get|put --force`)은 기본으로 막혀 있다.** 삭제 명령은 없다.

## 설치

이 저장소 Release `cli/apple/vX.Y.Z`에서 받는다(자산 `apple-cli-darwin-{arm64,amd64}`). 개발 중에는 `cd cli/apple && ./build.sh`(darwin 바이너리를 `~/.local/bin`에 설치).

## 인증 — 맥 권한

계정 키가 없다. 처음 쓸 때 macOS가 앱마다 한 번 허용 창을 띄운다(「'터미널'이 'Mail'을 제어하려고 합니다」). **허용**을 누르면 끝이다.

```bash
apple-cli verify          # Mail·Notes·Calendar·iCloud 드라이브를 한 번씩 건드려 본다(처음이면 허용 창이 뜬다)
apple-cli auth login      # 위와 같은 검사 — 허용 창을 한꺼번에 받고 싶을 때
apple-cli auth status     # 권한 상태
apple-cli auth logout     # 맥 설정은 바꾸지 않는다 — 권한을 거두는 방법만 안내
```

거절했거나 창이 안 뜨면: 시스템 설정 → 개인정보 보호 및 보안 → **자동화**에서 이 터미널(또는 apple-cli를 실행한 앱)의 Mail·Notes·Calendar를 켠다. 창을 다시 보려면 `tccutil reset AppleEvents`(캘린더는 `tccutil reset Calendar`) 후 다시 실행한다. iCloud 드라이브는 터미널의 **파일 및 폴더**(또는 전체 디스크 접근) 권한이 필요할 수 있다. 거절은 `permission` 오류(종료 코드 5)로 이 안내와 함께 나온다. 검사하는 동안 Mail·Notes·Calendar 앱이 실행된다.

## 사용

| 영역 | 명령 |
|---|---|
| 메일 | `mail mailboxes` · `mail list [--account] [--mailbox] [--limit] [--unread]` · `mail get <id> [--account] [--mailbox]` · `mail send --to … --subject … --body\|--body-file` |
| 메모 | `notes folders` · `notes list [--folder] [--limit]` · `notes get <id>` · `notes create --title … [--folder] [--body\|--body-file]` · `notes append <id> --text\|--text-file` |
| 캘린더 | `calendar list` · `calendar events list [--calendar] [--from] [--to] [--limit]` · `calendar events create --calendar … --title … --start … [--end] [--location] [--notes] [--all-day]` |
| iCloud 드라이브 | `drive ls [경로]` · `drive get <드라이브 경로> <로컬>` · `drive put <로컬> <드라이브 경로>` |
| 권한 | `verify` · `auth login\|status\|logout` |
| 기본으로 막힘 | `mail send` · `drive get --force` · `drive put --force`(이미 있는 파일 덮어쓰기) |

- 시각(`--from`·`--to`·`--start`·`--end`)은 RFC3339(`2026-12-10T09:00:00+09:00`) 또는 날짜(`2026-12-10`, 로컬 자정). 일정 기본은 지금부터 7일(`list`), 시작 +1시간(`create`).
- `mail list`는 `--account`가 없으면 통합 받은편지함을 읽는다. `mail get`은 list와 같은 `--account`·`--mailbox`를 준다.
- 드라이브 경로는 iCloud 드라이브 폴더 기준이고 폴더 밖(`..`·밖을 가리키는 심볼릭 링크)은 거절한다. 클라우드에만 있는 파일은 `cloud_only: true`로 보이고 먼저 Finder에서 내려받아야 복사된다.
- 사용자가 준 글(제목·본문·이름)은 스크립트 소스가 아니라 `osascript` 인자로만 전달된다.
- `APPLE_CLI_OSASCRIPT_BIN`(osascript 경로)·`APPLE_CLI_DRIVE_DIR`(드라이브 폴더)로 바꿀 수 있다(테스트·옮긴 라이브러리용).

### 되돌릴 수 없는 명령 — 허용 목록

사람이 `~/.config/hive-cli/allow.yaml`의 `apple-cli` 아래에 명령 경로를 넣은 것만 열린다. 열려도 확인 프롬프트가 있다(`--yes`·`--agent`면 생략). 에이전트는 이 파일을 고치지 않는다.

```yaml
apple-cli:
  - mail send
  - drive put --force
```

## AI 에이전트 모드 (`--agent`)

`--agent`는 결과·오류를 항상 JSON으로 stdout에 쓰고 프롬프트를 띄우지 않는다. 성공은 `{"status":"success","data":…,"meta":{"total":N}}`(목록), 오류는 `{"status":"error","error":{"code":…,"message":…}}`.

| 오류 코드 | 종료 코드 | 뜻 |
|---|---|---|
| `osascript` | 1 | osascript 실패(그 밖) |
| `not_allowed` | 2 | 허용 목록에 없어 막힘 |
| `usage` | 3 | 잘못된 인자·시각·경로 |
| `not_found` | 4 | 메일함·폴더·캘린더·메시지·파일이 없음 |
| `permission` | 5 | macOS가 접근을 허용하지 않음 — 안내 문구가 메시지에 있다 |
| `mac_only` | 6 | macOS가 아니다 |
| `app` | 7 | 앱을 열 수 없음 |

## 한계

JXA 스크립트는 실제 맥·계정에서만 끝까지 확인된다 — 이 저장소 테스트는 가짜 osascript로 인자·출력·오류 분류·가드를 확인한다. 메일 본문은 일반 텍스트, 메모 본문은 일반 텍스트를 HTML로 이스케이프해 쓴다.
