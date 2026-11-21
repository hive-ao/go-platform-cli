# go-grafana-cli

`go-integrations-sdk/pkg/grafana`(조회 전용 클라이언트) 위에 얹은 CLI다. Grafana 대시보드·폴더·데이터소스, Loki 로그, Prometheus 메트릭, 알림 규칙·컨택트 포인트·라우팅·발화 상태, annotation, Tempo 트레이스를 터미널에서 조회한다. 사람이 직접 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화 도구가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**쓰기·삭제, 알림 규칙/컨택트 포인트/라우팅 변경 등 운영에 영향을 주는 기능은 제공하지 않는다** — 내부적으로 쓰는 SDK 자체가 조회 전용이기 때문이다. 자세한 배경은 [`docs/design.md`](docs/design.md)를 참고한다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 모두 `dist/`에 빌드하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/grafana-cli`로 자동 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 없다면 셸 설정에 추가해야 한다.

설치 후 `~/.grafana-cli/config.yaml`이 없으면(대화형 터미널에서 실행한 경우) Grafana 호스트 URL과 서비스 계정 토큰만 물어본 뒤 최소 설정 파일을 생성한다. 나머지 옵션(`output.*`, `agent.*`)은 [`config.yaml.example`](config.yaml.example)을 참고해 필요할 때 직접 추가한다. 파이프/CI처럼 비대화형으로 실행되면 생성을 건너뛰고 안내 메시지만 출력한다.

## 릴리스 (GitHub Release)

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리를 빌드해 이 저장소의 GitHub Release에 `grafana-cli-<os>-<arch>`(`darwin`·`linux`)로 올린다. linux 바이너리는 `CGO_ENABLED=0`으로 빌드한 정적 바이너리다. 비공개 SDK는 저장소 시크릿 `SDK_GITHUB_TOKEN`으로 받는다.

## 설정

설정 파일 기본 경로는 `~/.grafana-cli/config.yaml`이며, `--config` 플래그로 다른 경로를 지정할 수 있다.

```bash
grafana-cli config init
```

Grafana 호스트 URL과 서비스 계정 토큰만 입력받아(토큰은 화면에 표시되지 않음) 저장한다. `--host`/`--token` 플래그로 미리 값을 줄 수도 있다. 이미 설정 파일이 있으면 `default.host`/`default.token`만 갱신하고 `output.*`/`agent.*` 등 나머지 설정은 그대로 둔다. `./build.sh`도 최초 설치 시 대화형 터미널이면 이 커맨드를 자동으로 호출한다. `output.*`/`agent.*` 등 그 외 옵션은 [`config.yaml.example`](config.yaml.example)을 참고해 파일을 직접 편집해서 추가한다.

우선순위: `CLI 플래그 > GRAFANA_CLI_* 환경변수 > config.yaml`

`GRAFANA_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다. 이 값이 있으면 설정을 파일에 저장하는 명령은 종료 코드 2로 거절한다.

### 연결 프로필 (Grafana 인스턴스·조직 여럿)

인스턴스·조직이 여럿이면 최상위 `profiles.<이름>`에 `host`·`token`을 적는다. **`profiles`가 없는 기존 파일은 프로필 `default`로 읽어 동작이 그대로다.**

```yaml
default:
  profile: ops             # 기본 프로필 (생략하면 default = 아래 default.host/token)
  host: https://grafana.example.com
  token: glsa_xxxx
profiles:
  ops:
    host: https://ops-grafana.example.com
    token: glsa_yyyy
```

- 선택 순서: `--profile` → `GRAFANA_CLI_PROFILE` → `default.profile` → `default`. 없는 프로필은 오류(종료 코드 1, `--agent`에서는 code 400).
- `--host`·`--token`·`GRAFANA_CLI_HOST`·`GRAFANA_CLI_TOKEN`은 선택된 프로필 값을 덮는다.
- 프로필에 없는 필드는 `default.*`로 채우지 않는다(다른 인스턴스 토큰과 섞이지 않게). `default.timeout`·`output`·`agent`는 전역이다.
- `grafana-cli config init --profile ops` — 그 프로필에 호스트·토큰을 저장한다.
- `grafana-cli config profile list` — 프로필 이름·host·기본 여부(토큰은 출력하지 않는다).

## 사용법

```bash
grafana-cli --help
```

### 전체 커맨드

| 커맨드 | 설명 |
|---|---|
| `config init [--host] [--token]` | Grafana 호스트·토큰을 입력받아(생략 시 프롬프트) 설정 파일(선택 프로필)에 저장 |
| `config profile list` | 연결 프로필 이름·호스트·기본 여부 (토큰 제외) |
| `dashboard list [--query]` | 대시보드 검색(제목/태그). 생략 시 전체 |
| `dashboard view <uid>` | 대시보드 상세(요약). 전체 JSON 모델은 `--json` |
| `folder list` | 폴더 목록 조회 |
| `folder view <uid>` | 폴더 상세 조회 |
| `datasource list` | 데이터소스 목록 조회 |
| `datasource view <uid>` | 데이터소스 상세 조회 (자격증명 미포함) |
| `loki query-range --datasource <uid> --query <logql>` | 로그 range 조회. `--since`(기본 1h) 또는 `--start`/`--end`, `--limit`(기본 100) |
| `loki query --datasource <uid> --query <logql>` | 로그 순간 조회. `--time`, `--limit` |
| `loki labels --datasource <uid>` | Loki 라벨 이름 목록 |
| `loki label-values --datasource <uid> <label>` | 특정 라벨의 값 목록 |
| `prometheus query --datasource <uid> --query <promql>` | PromQL 순간 쿼리. `--time` |
| `prometheus query-range --datasource <uid> --query <promql>` | PromQL range 쿼리. `--since`(기본 1h) 또는 `--start`/`--end`, `--step`(기본 15s) |
| `prometheus metrics --datasource <uid>` | 메트릭 이름 목록 |
| `prometheus labels --datasource <uid>` | 라벨 이름 목록 |
| `prometheus label-values --datasource <uid> <label>` | 특정 라벨의 값 목록 |
| `prometheus metadata --datasource <uid> [--metric]` | 메트릭 타입·설명·단위 |
| `prometheus series --datasource <uid> --match <셀렉터>` | 시리즈 라벨셋 열거. `--match` 반복 가능(필수), `--since` 또는 `--start`/`--end` |
| `alert rule list` | 알림 규칙 목록 |
| `alert rule view <uid>` | 알림 규칙 상세 |
| `alert contact-point list` | 컨택트 포인트 목록 (민감한 설정값은 마스킹됨) |
| `alert policy view` | 알림 라우팅 정책 트리 |
| `alert firing` | 현재 발화 중인 알림 목록 |
| `annotation list` | 주석 조회. `--since` 또는 `--start`/`--end`, `--tag`(반복), `--limit`(기본 100) |
| `annotation tags` | 주석 태그 목록 |
| `tempo search --datasource <uid> --query <traceql>` | TraceQL 트레이스 검색. `--since`(기본 1h), `--limit`(기본 20) |
| `tempo trace view --datasource <uid> <trace-id>` | 트레이스 상세(스팬 트리). 전체는 `--json` |
| `tempo tags --datasource <uid>` | 태그 이름 목록 |
| `tempo tag-values --datasource <uid> <tag>` | 특정 태그의 값 목록 |
| `api <경로> [-X 메서드] [-f k=v] [--input 파일]` | HTTP API를 직접 부른다. GET·HEAD 그대로, POST·PUT·PATCH는 **허용 목록 `api POST` 등**, DELETE는 늘 막힘 — 아래 「api」 |

각 커맨드의 전체 플래그는 `grafana-cli <커맨드> --help`로 확인한다.

### api — 범용 호출

타입 명령에 없는 조회·변경은 `grafana-cli api`로 한다(새 조회마다 SDK·명령을 더하지 않는다). 위험한 것만 CLI가 거른다.

```bash
grafana-cli api api/search -f query=cpu
grafana-cli api api/dashboards/uid/<uid>
```

| 호출 | 판정 |
|---|---|
| GET·HEAD | 그대로 보낸다 |
| POST·PUT·PATCH | 기본으로 막힌다(`not_allowed`). 사람이 `~/.config/hive-cli/allow.yaml`의 `grafana-cli:` 아래에 `- api POST`처럼 메서드를 적으면 열린다 — 경로 단위로는 열지 않는다 |
| DELETE | 늘 막힌다 — allow.yaml로도 열리지 않는다 |

- `-X`(기본 GET) · `-f key=value`(쿼리, 반복) · `--input <파일|->`(본문, POST·PUT·PATCH만).
- 경로는 호스트 뒤 부분만 받는다 — `://`·맨 앞 `//`·`\`가 있으면 요청 없이 거부한다. 앞 `/`는 있어도 없어도 된다.
- 응답이 JSON이면 JSON을, 아니면 문자열을 돌려준다(`--agent`는 `data`에).
- 값이 노출되는 GET 경로는 알려진 것이 없어 막는 경로가 없다. 찾으면 `cli/grafana/internal/cli/apicmd/api.go`의 `policy`에 이유와 함께 더한다.

### 예시

```bash
# 대시보드 조회
grafana-cli dashboard list
grafana-cli dashboard list --query production
grafana-cli dashboard view cIBgcSjkk

# 폴더 조회
grafana-cli folder list
grafana-cli folder view l3KqBxCMz

# 데이터소스 조회
grafana-cli datasource list

# 로그 조회 (최근 1시간)
grafana-cli loki query-range --datasource <uid> --query '{app="api"} |= "error"'

# 로그 조회 (특정 구간)
grafana-cli loki query-range --datasource <uid> --query '{app="api"}' \
  --start 2026-07-19T00:00:00Z --end 2026-07-19T01:00:00Z

# 로그 순간 조회
grafana-cli loki query --datasource <uid> --query '{app="api"} |= "error"'

# 라벨/라벨 값 조회
grafana-cli loki labels --datasource <uid>
grafana-cli loki label-values --datasource <uid> app
```

## 출력 형식

일반 모드에서는 사람이 읽기 좋은 human(텍스트/테이블) 형식이 기본이다. `config.yaml`의 `output.format`(`human` | `json` | `yaml`) 또는 매 실행 시 `--json`/`--yaml` 플래그로 바꿀 수 있다.

```bash
grafana-cli dashboard list            # human (테이블)
grafana-cli dashboard list --json     # JSON
grafana-cli dashboard list --yaml     # YAML
```

**`--agent`가 켜지면 이 설정과 무관하게 항상 JSON으로 고정된다.**

## AI 에이전트 모드

`--agent` 플래그(또는 `GRAFANA_CLI_AGENT_MODE=true`, `config.yaml`의 `agent.enabled: true`)를 주면 항상 JSON으로만 결과를 출력해 n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.

```bash
grafana-cli loki query-range --datasource <uid> --query '{app="api"} |= "error"' --agent
echo $?   # 0=성공, 1=그 외(호스트·토큰 미설정 포함, code 400), 2=인증 오류, 3=권한 없음, 4=리소스 없음, 6=네트워크 오류
```

성공/오류 JSON 구조는 [`docs/design.md`](docs/design.md#ai-에이전트-모드)를 참고한다.

## Agent Skill

`skills/grafana-cli/SKILL.md`로 [Agent Skills](https://agentskills.io) 오픈 스펙을 따르는 Skill을 제공한다(Claude Code 등에서 사용). grafana-cli는 전역 설치형이라, 다른 프로젝트에서 작업할 때도 자동 인식되게 하려면 Claude Code의 개인 스킬 디렉터리에 연결한다.

```bash
ln -s "$(pwd)/skills/grafana-cli" ~/.claude/skills/grafana-cli
```
