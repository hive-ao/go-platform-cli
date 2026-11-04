# go-ga4-cli

`go-integrations-sdk/pkg/ga4`(조회 전용 클라이언트) 위에 얹은 CLI다. Google Analytics(GA4)의 계정·속성·차원/측정항목·보고서·실시간 보고서를 터미널에서 조회한다. 사람이 쓰는 모드와, n8n·Claude Code·MCP 서버가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**조회 전용이다.** 속성·전환 이벤트 생성/삭제 같은 쓰기 기능은 없다 — 스코프도 `analytics.readonly` 하나다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 `dist/`에 빌드하고, 현재 아키텍처의 것을 `~/.local/bin/ga4-cli`로 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 있어야 한다. 설치 후 `~/.ga4-cli/config.yaml`이 없고 대화형 터미널이면 `config init`을 이어서 실행한다.

### 로컬 개발

`go.mod`는 SDK를 `pkg/ga4/v0.1.0` 태그로 고정하므로 `go.work` 없이 빌드된다. 비공개 모듈이라 `GOPRIVATE=github.com/hive-ao/*`가 필요하다.

```bash
go build ./... && go vet ./... && gofmt -l . && go test ./...
```

SDK를 함께 고칠 때만 저장소 루트에 `go.work`를 둔다(`.gitignore`에 있어 커밋되지 않는다).

```text
go 1.25.0

use .

replace github.com/hive-ao/go-integrations-sdk/pkg/ga4 v0.1.0 => ../go-integrations-sdk/pkg/ga4
```

## 서비스 계정 준비

CLI는 서비스 계정 키(JSON)로 인증한다. Google Cloud와 GA에서 한 번 준비한다.

1. Google Cloud 프로젝트에서 **Google Analytics Data API**와 **Google Analytics Admin API**를 켠다.
2. 서비스 계정을 만들고 JSON 키를 내려받는다. 키는 `~/.ga4-cli/` 아래(권한 `600`)에 둔다. 저장소·문서·로그에 넣지 않는다.
3. GA 관리 화면 → **속성 액세스 관리**(또는 계정 액세스 관리)에서 서비스 계정 이메일(`...@...iam.gserviceaccount.com`)을 **뷰어**로 추가한다. 이 단계가 빠지면 `account summaries`가 빈 목록이거나 `auth`(403)가 난다.
4. `ga4-cli config init`으로 키 경로와 기본 속성을 저장한다.

`credentials_file`을 비우면 Application Default Credentials(`GOOGLE_APPLICATION_CREDENTIALS` 환경변수 등)를 쓴다. 속성 ID를 모르면 `ga4-cli account summaries`로 찾는다.

## 설정

설정 파일 기본 경로는 `~/.ga4-cli/config.yaml`(`--config`로 변경)이고 전체 항목은 [`config.yaml.example`](config.yaml.example)에 있다.

```bash
ga4-cli config init      # 키 경로·기본 속성을 프롬프트로 입력
ga4-cli config init --credentials-file ~/.ga4-cli/key.json --property 123456789
ga4-cli --profile work config init --credentials-file ~/.ga4-cli/work-key.json --property 987654321
```

| config.yaml | 환경변수 | 플래그 |
|---|---|---|
| `default.profile` | `GA4_CLI_PROFILE` | `--profile` |
| `default.credentials_file` | `GA4_CLI_CREDENTIALS_FILE` | `--credentials-file` |
| `default.default_property` | `GA4_CLI_PROPERTY` | `--property` |
| `output.format` | `GA4_CLI_OUTPUT` | `--json` · `--yaml` |
| `agent.enabled` | `GA4_CLI_AGENT_MODE` | `--agent` |

우선순위: `CLI 플래그 > GA4_CLI_* 환경변수 > config.yaml`. 속성은 `123456789`와 `properties/123456789` 둘 다 받는다.

### 연결 프로필

서비스 계정·속성이 여럿이면 `profiles.<이름>.{credentials_file,default_property}`로 나누고 `--profile`로 고른다.

- 선택 순서: `--profile` → `GA4_CLI_PROFILE` → `default.profile` → `default`.
- `profiles`가 없는 파일은 `default.*`가 프로필 `default`다 — 기존 파일은 그대로 동작한다.
- 프로필에 없는 필드는 `default.*`로 채우지 않는다(다른 계정 값과 섞이지 않게). `--credentials-file`·`--property`와 같은 이름의 환경변수는 고른 프로필 값을 덮는다. `timeout`·`output`·`agent`는 프로필과 무관하다.
- 없는 프로필을 고르면 `invalid_argument`(종료 코드 3)다.
- `ga4-cli config profile list`는 이름과 기본 여부만 출력한다 — 키 경로·속성은 없다.

## 명령

| 명령 | 설명 |
|---|---|
| `config init [--credentials-file] [--property]` | 키 경로·기본 속성 저장(`--profile`이면 `profiles.<이름>`에) |
| `config profile list` | 프로필 이름·기본 여부 |
| `account summaries` | 접근 가능한 계정·속성 ID·이름 |
| `property view [property]` | 속성의 시간대·통화·생성일 |
| `metadata [--query] [--kind dimension\|metric]` | 쓸 수 있는 차원·측정항목. 필터 없이 부르면 API 이름만 |
| `report run --metrics … [--dimensions …] [--start] [--end] [--filter] [--order-by] [--limit]` | 코어 보고서 |
| `report realtime --metrics … [--dimensions …] [--minutes] [--limit]` | 실시간 보고서 |
| `report compatibility --metrics … --dimensions …` | 조합 가능 여부 확인 |

- `--metrics`·`--dimensions`·`--order-by`는 쉼표 구분, `--filter`는 반복(AND).
- 날짜는 GA 문법 그대로(`today`·`yesterday`·`7daysAgo`·`2026-10-01`), 기본 `--start 7daysAgo --end today`.
- `--filter`: `<차원>==<값>`(일치) · `<차원>=~<부분문자열>` · `<차원>=^<접두>`. OR·NOT·숫자 필터는 없다.
- `--order-by`: `<측정항목|차원>[:desc]`.
- `--limit` 기본 100, 최대 1000. 결과의 `row_count`는 전체 행 수, `truncated`는 잘렸는지다.
- `--minutes` 기본 30(실시간).

```bash
ga4-cli account summaries
ga4-cli metadata --query session --kind metric
ga4-cli report compatibility --metrics sessions --dimensions country,eventName
ga4-cli report run --metrics sessions,activeUsers --dimensions country \
  --filter 'country==South Korea' --order-by sessions:desc --limit 20
ga4-cli report realtime --metrics activeUsers --dimensions country --minutes 5
```

## AI 에이전트 모드

`--agent`(또는 `GA4_CLI_AGENT_MODE=true`)면 항상 JSON이다.

```json
{"status": "success", "data": {"rows": [{"country": "South Korea", "sessions": "120"}], "row_count": 1, "truncated": false, "metadata": {"currencyCode": "KRW", "timeZone": "Asia/Seoul"}}}
```

오류는 stderr에 `{"status":"error","error":{"code":"…","message":"…"}}`로 나온다.

| code | 원인 | 종료 코드 |
|---|---|---|
| `auth` | 키 파일 없음·형식 오류·ADC 없음, 토큰 거절, HTTP 401/403 | 2 |
| `invalid_argument` | 없는 프로필, 속성 미지정, 잘못된 `--filter`/`--order-by`/`--kind`, HTTP 400 | 3 |
| `not_found` | HTTP 404 | 4 |
| `quota` | HTTP 429 | 5 |
| `timeout` · `network` | 요청 시간 초과 · 연결 실패 | 6 |
| `error` | 그 밖 | 1 |

## 릴리스

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux 각각 arm64/amd64 바이너리(`ga4-cli-<os>-<arch>`)를 빌드해 Release에 올린다. linux는 `CGO_ENABLED=0` 정적 빌드다. 비공개 SDK는 시크릿 `SDK_GITHUB_TOKEN`으로 받는다.
