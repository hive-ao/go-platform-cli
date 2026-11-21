# go-cloudflare-cli

`go-integrations-sdk/pkg/cloudflare`(공식 `cloudflare-go/v4` 래퍼) 위에 얹은 CLI다. Cloudflare 존·DNS 레코드·Workers 스크립트·Pages 프로젝트/배포를 터미널에서 조회하고, 위험하지 않은 생성 하나(DNS 레코드 **추가**)를 한다. 사람이 쓰는 모드와, n8n·Claude Code·MCP 서버가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**수정·삭제는 없다.** DNS 레코드 추가도 같은 타입·이름이 이미 있으면 만들지 않고 `conflict` 오류를 낸다 — 기존 레코드를 바꾸면 운영 트래픽이 바뀔 수 있기 때문이다. 기능은 하이브를 쓰며 필요할 때 하나씩 늘린다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 `dist/`에 빌드하고, 현재 아키텍처의 것을 `~/.local/bin/cloudflare-cli`로 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 있어야 한다. 설치 후 `~/.cloudflare-cli/config.yaml`이 없고 대화형 터미널이면 `config init`을 이어서 실행한다.

GitHub 릴리스에는 `cloudflare-cli-<darwin|linux>-<arm64|amd64>` 바이너리가 올라가므로 linux에서는 해당 파일을 받아 쓴다.

### 로컬 개발

`go.mod`는 SDK를 `pkg/cloudflare/v0.1.0` 태그로 고정하므로 `go.work` 없이 빌드된다. 비공개 모듈이라 `GOPRIVATE=github.com/hive-ao/*`가 필요하다.

```bash
go build ./... && go vet ./... && gofmt -l . && go test ./...
```

SDK를 함께 고칠 때만 저장소 루트에 `go.work`를 둔다(`.gitignore`에 있어 커밋되지 않는다).

```text
go 1.25.0

use .

replace github.com/hive-ao/go-integrations-sdk/pkg/cloudflare v0.1.0 => ../go-integrations-sdk/pkg/cloudflare
```

## 토큰 준비

API 토큰(Bearer)으로 인증한다. Cloudflare 대시보드 → **My Profile › API Tokens › Create Token › Custom token**에서 필요한 권한만 골라 발급한다.

### 토큰 권한

| 명령 | 권한 |
|---|---|
| `zone list`, `zone view` | Zone › Zone › Read |
| `dns list` | Zone › DNS › Read |
| `dns create` | Zone › DNS › **Edit** (추가만 하지만 Cloudflare는 쓰기 권한 하나로만 나눈다) |
| `worker list` | Account › Workers Scripts › Read |
| `pages list`, `pages deployments` | Account › Cloudflare Pages › Read |

- 읽기 전용으로만 쓰려면 `DNS › Edit`를 빼면 된다 — `dns create`만 `auth`(403)로 실패한다.
- Zone Resources / Account Resources는 필요한 계정·존으로 좁힌다.
- 키는 설정 파일(권한 `600`)이나 환경변수로만 둔다. 저장소·문서·로그에 넣지 않는다.

## 설정

설정 파일 기본 경로는 `~/.cloudflare-cli/config.yaml`(`--config`로 변경)이고 전체 항목은 [`config.yaml.example`](config.yaml.example)에 있다. 토큰은 **프로필**로 나눈다 — 계정마다 하나씩 두고 `--profile`로 고른다.

`CLOUDFLARE_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다. 이 값이 있으면 설정을 파일에 저장하는 명령은 종료 코드 2로 거절한다.

```bash
cloudflare-cli config init                      # default 프로필: 토큰(입력이 보이지 않음)·계정 ID를 프롬프트로 입력
cloudflare-cli config init --profile work --account-id <계정ID>
CLOUDFLARE_CLI_API_TOKEN=... cloudflare-cli config init --profile ci   # 비대화형
```

토큰은 플래그로 받지 않는다(셸 기록에 남는다). `config init`은 다른 프로필·설정을 보존하고 파일을 `600`으로 쓴다.

| config.yaml | 환경변수 | 플래그 |
|---|---|---|
| `default.profile` | `CLOUDFLARE_CLI_PROFILE` | `--profile` |
| `profiles.<이름>.api_token` | `CLOUDFLARE_CLI_API_TOKEN` (선택된 프로필 값을 덮어쓴다) | — |
| `profiles.<이름>.account_id` | `CLOUDFLARE_CLI_ACCOUNT_ID` (선택된 프로필 값을 덮어쓴다) | — |
| `default.timeout` | — | — |
| `output.format` | `CLOUDFLARE_CLI_OUTPUT` | `--json` · `--yaml` |
| `agent.enabled` | `CLOUDFLARE_CLI_AGENT_MODE` | `--agent` |

`account_id`를 비우면 토큰이 보는 계정이 정확히 하나일 때 그 계정을 쓰고, 아니면 Workers·Pages 명령이 오류를 낸다.

## 명령

`<zone>`은 존 ID(32자 hex) 또는 도메인 이름이다.

| 명령 | 설명 |
| `api <경로> [-X 메서드] [-f k=v] [--input 파일]` | API를 직접 부른다(`client/v4` 뒤 경로). GET·HEAD 그대로, POST·PUT·PATCH는 **허용 목록 `api POST` 등**, DELETE는 늘 막힘 — 아래 「api」 |
|---|---|
| `config init [--profile] [--account-id]` | 프로필 저장 |
| `zone list [--name] [--limit]` | 존 목록 (기본 50·최대 500) |
| `zone view <zone>` | 상태·네임서버·플랜 |
| `dns list <zone> [--type] [--name] [--limit]` | DNS 레코드. `--name`은 `www`·`@`·전체 이름 |
| `dns create <zone> --type --name --content [--ttl] [--proxied] [--comment]` | 레코드 추가. 같은 타입·이름이 있으면 만들지 않고 오류. `--ttl` 0이면 자동 |
| `worker list` | Workers 스크립트 이름·생성/수정 시각 |
| `pages list` | Pages 프로젝트·도메인·프로덕션 브랜치·최근 배포 상태 |
| `pages deployments <project> [--limit]` | 최근 배포 상태(최신순, 기본 10건) |

### api — 범용 호출

타입 명령에 없는 조회·변경은 `cloudflare-cli api`로 한다(새 조회마다 SDK·명령을 더하지 않는다). 위험한 것만 CLI가 거른다.

```bash
cloudflare-cli api zones -f per_page=5
cloudflare-cli api zones/<id>/settings
```

| 호출 | 판정 |
|---|---|
| GET·HEAD | 그대로 보낸다 |
| POST·PUT·PATCH | 기본으로 막힌다(`not_allowed`). 사람이 `~/.config/hive-cli/allow.yaml`의 `cloudflare-cli:` 아래에 `- api POST`처럼 메서드를 적으면 열린다 — 경로 단위로는 열지 않는다 |
| DELETE | 늘 막힌다 — allow.yaml로도 열리지 않는다 |

- `-X`(기본 GET) · `-f key=value`(쿼리, 반복) · `--input <파일|->`(본문, POST·PUT·PATCH만).
- 경로는 호스트 뒤 부분만 받는다 — `://`·맨 앞 `//`·`\`가 있으면 요청 없이 거부한다. 앞 `/`는 있어도 없어도 된다.
- 응답이 JSON이면 JSON을, 아니면 문자열을 돌려준다(`--agent`는 `data`에).
- 터널·커넥터 토큰을 주는 GET(`accounts/*/cfd_tunnel/*/token`, `accounts/*/warp_connector/*/token`)은 막는다(`client/v4`를 붙인 경로·`.json` 접미도 같은 경로로 본다). 더 찾으면 `cli/cloudflare/internal/cli/apicmd/api.go`의 `policy`에 이유와 함께 더한다.

## 출력과 오류

`--agent`를 주면(또는 `CLOUDFLARE_CLI_AGENT_MODE=true`) 항상 JSON이다.

```json
{"status": "success", "data": {"zones": [...]}, "meta": {"total": 3}}
{"status": "error", "error": {"code": "auth", "message": "cloudflare: status 403: Invalid access token"}}
```

| 코드 | 종료 코드 | 원인 |
|---|---|---|
| `auth` | 2 | 토큰 없음·무효·권한 부족(401/403) |
| `invalid_argument` | 3 | 필수 인자 누락, 400 |
| `not_found` | 4 | 존·프로젝트 없음 |
| `quota` | 5 | 요청 한도(429) |
| `timeout` / `network` | 6 | 시간 초과 / 연결 실패 |
| `conflict` | 7 | 같은 타입·이름의 DNS 레코드가 이미 있음 |
| `error` | 1 | 그 밖 |
