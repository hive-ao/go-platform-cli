# go-slack-cli — 초기 구현 계획

`slack-mcp` 기능 2단계. `go-integrations-sdk/pkg/slack`(1단계, 별도 저장소) 위에 얹는 CLI.

전체 기능 진행 상태는 `go-mcp-server`의 [`docs/features/slack-mcp.md`](../../go-mcp-server/docs/features/slack-mcp.md)가 소유한다. 이 문서는 `go-slack-cli` 저장소 안에서의 개별 작업만 다룬다.

## 전제

- **선행 조건:** `go-integrations-sdk/pkg/slack`이 먼저 완료돼야 한다.
- **수신 기능은 만들지 않는다.** Socket Mode 관련 코드·설정을 넣지 않는다.
- **삭제 커맨드는 없다.** SDK에 삭제 함수가 없다.


저장소를 만들 때 **이 절을 그 저장소의 `docs/work-20260823-slack-cli.md`로 옮긴다.**

`go-grafana-cli` 구조를 따른다. 설정은 `~/.slack-cli/config.yaml`, `slack-cli config init`으로 생성(봇 토큰만 입력, 화면에 표시하지 않음). 우선순위 `플래그 > SLACK_CLI_* 환경변수 > config.yaml`. `build.sh` → `~/.local/bin/slack-cli`. **전 커맨드 `--agent --json` 필수.**

| 커맨드 | SDK 함수 | 주요 플래그 |
|---|---|---|
| `config init` | — | 봇 토큰(`xoxb-`) 입력 |
| `channel list` | `ListChannels` | `--types public,private` |
| `channel view <id>` | `GetChannel` | |
| `channel members <id>` | `ListChannelMembers` | |
| `message list <channel>` | `ListMessages` | `--limit`(기본 20) |
| `thread view <channel> <ts>` | `ListThreadReplies` | |
| `user list` | `ListUsers` | |
| `user view <id>` | `GetUser` | |
| `message send <channel>` | `PostMessage` | `--text`, `--code` |
| `message reply <channel> <ts>` | `PostReply` | `--text`, `--code` |
| `message update <channel> <ts>` | `UpdateMessage` | `--text` |
| `dm send <user>` | `PostDM` | `--text`, `--code` |

## 작업 순서

- [x] 저장소 뼈대 (`cmd/`, `internal/`, `go.mod`, `build.sh`) — `go-grafana-cli` 구조 복제. `build.bat`은 grafana-cli도 없어 만들지 않았다(macOS 전용 사용자 환경)
- [x] `config init` 커맨드 (봇 토큰 입력, 화면 미표시)
- [x] `channel list/view/members`, `message list/send/reply/update`, `thread view`, `user list/view`, `dm send` 커맨드
- [x] 전 커맨드 `--agent --json` 모드
- [x] `README.md` — 필요 스코프(`chat:write`, `channels:read`, `groups:read`, `channels:history`, `groups:history`, `users:read`, `im:write`) 명시
- [x] `docs/design.md`
- [x] `build.sh` → `~/.local/bin/slack-cli` 설치 검증
- [x] `go-integrations-sdk/pkg/slack`가 준비돼 빌드에 반영됨. 커맨드 12개 전부 실제 바이너리로 호출해 플래그 파싱→SDK 연결→에러 전달(가짜 토큰의 `invalid_auth`)까지 검증했다. **실제 봇 토큰으로의 성공 경로는 토큰이 없어 아직 미검증**
