# go-slack-cli

`go-integrations-sdk/pkg/slack` 위에 얹은 CLI다. Slack 채널·스레드·사용자를 조회하고 메시지를 전송한다. 사람이 직접 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화 도구가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**Socket Mode(이벤트 수신)와 메시지 삭제는 제공하지 않는다** — 내부적으로 쓰는 SDK 자체가 그 기능을 갖고 있지 않기 때문이다. 자세한 배경은 [`docs/design.md`](docs/design.md)를 참고한다.

## 사전 준비

🔴 `go-integrations-sdk/pkg/slack`가 아직 git tag를 발행하지 않았다(2026-08-23 기준). 이 저장소를 빌드하려면 `go-integrations-sdk`를 형제 디렉터리로 clone하고, 로컬 전용(커밋하지 않는) `go.work`로 오버레이해야 한다:

```bash
cd ..
git clone <go-integrations-sdk repo> go-integrations-sdk   # 이미 있다면 생략
cd go-slack-cli

cat > go.work <<'GOWORK'
go 1.25.0

use (
	.
	../go-integrations-sdk/pkg/slack
)
GOWORK
```

태그가 발행되면 이 절은 필요 없어진다 — `go get gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/slack@v버전`으로 바꾼다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 모두 `dist/`에 빌드하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/slack-cli`로 자동 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 없다면 셸 설정에 추가해야 한다.

설치 후 `~/.slack-cli/config.yaml`이 없으면(대화형 터미널에서 실행한 경우) 봇 토큰만 물어본 뒤 최소 설정 파일을 생성한다. 나머지 옵션(`output.*`/`agent.*`)은 [`docs/design.md`](docs/design.md#configyaml-전체-스키마)를 참고해 필요할 때 직접 추가한다.

## 필요한 봇 스코프

`chat:write`, `channels:read`, `groups:read`, `channels:history`, `groups:history`, `users:read`, `im:write`

## 설정

설정 파일 기본 경로는 `~/.slack-cli/config.yaml`이며, `--config` 플래그로 다른 경로를 지정할 수 있다.

```bash
slack-cli config init
```

봇 토큰(`xoxb-...`)만 입력받아(화면에 표시되지 않음) 저장한다. `--bot-token` 플래그로 미리 값을 줄 수도 있다.

우선순위: `CLI 플래그 > SLACK_CLI_* 환경변수 > config.yaml`

## 사용법

```bash
slack-cli --help
```

### 전체 커맨드

| 커맨드 | 설명 |
|---|---|
| `config init [--bot-token]` | 봇 토큰을 입력받아(생략 시 프롬프트) 설정 파일에 저장 |
| `channel list [--types]` | 채널 목록 조회 (기본: public+private) |
| `channel view <id>` | 채널 상세(토픽·목적) 조회 |
| `channel members <id>` | 채널 멤버 ID 목록 조회 |
| `message list <channel> [--limit]` | 채널 최근 메시지 조회 (기본 20) |
| `message send <channel> --text [--code]` | 메시지 전송 |
| `message reply <channel> <thread-ts> --text [--code]` | 스레드 답글 전송 |
| `message update <channel> <timestamp> --text` | 메시지 수정 |
| `thread view <channel> <thread-ts>` | 스레드 답글 조회 (첫 원소는 부모 메시지) |
| `user list` | 워크스페이스 사용자 목록 조회 |
| `user view <id>` | 사용자 상세 조회 |
| `dm send <user> --text [--code]` | 다이렉트 메시지 전송 |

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
