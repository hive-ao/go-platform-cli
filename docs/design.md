# go-kafka-cli 설계 문서

## 개요

`go-kafka-cli`는 `go-integrations-sdk/pkg/kafka`(조회 전용 클라이언트) 위에 얹은 CLI로, Kafka 클러스터·토픽·컨슈머 그룹을 터미널에서 조회한다. 사람이 직접 사용하는 대화형 모드와 AI 에이전트(n8n, Claude Code 등)가 자동화 워크플로우에서 호출하는 비대화형 모드를 모두 지원한다.

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈명(레포) | `go-kafka-cli` |
| 설치 바이너리명 | `kafka-cli` |
| 언어 | Go |
| 내부 API 클라이언트 | `github.com/hive-ao/go-integrations-sdk/pkg/kafka`(조회 전용) |
| 설정 파일 | `~/.kafka-cli/config.yaml` |
| 출력 형식 | human-readable(기본), JSON(`--json`), YAML(`--yaml`) |

## 운영 환경·제약

- `go-integrations-sdk/pkg/kafka`는 조회 전용이다 — produce·토픽 생성/삭제/설정 변경·오프셋 커밋 함수 자체가 없어, 이 CLI에는 그런 커맨드가 원천적으로 없다. `go-grafana-cli`와 같은 이유로, "커맨드는 있지만 항상 거부"하는 스텁조차 만들 근거가 없다.
- **터널·프록시를 다루지 않는다.** `--bootstrap-servers`/`config.yaml`의 `default.bootstrap_servers`는 이미 접속 가능한 주소여야 한다. bastion 경유 접속이 필요하면 사용자가 미리 터널을 열어두고 그 로컬 주소를 넘긴다(2026-08-23 사용자 지시 — 터널링은 이 기능의 범위가 아니다).
- 전역 설치형 CLI 도구다. `build.sh`가 arm64/amd64를 모두 빌드해 `dist/`에 저장하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/kafka-cli`로 자동 복사한다. 서버에 배포되지 않는다.
- CI는 GitHub Actions(`.github/workflows/ci.yml`)다. `push`/`pull_request`마다 `go vet`·`go test`·`go build`를 돌고, 태그(`v*`) push 시에는 darwin arm64/amd64 바이너리를 GitHub Release로 발행한다(`kafka-cli-darwin-arm64`·`kafka-cli-darwin-amd64`). 비공개 SDK는 `GOPRIVATE=github.com/hive-ao/*`와 `SDK_GITHUB_TOKEN`(hive-ao 저장소 read 권한 토큰, Actions 시크릿)으로 받는다. 로컬은 `gh auth login` 자격증명으로 충분하다.
- 설정 파일 경로는 Go 공통 지침의 기본값이 아닌 `~/.kafka-cli/config.yaml`을 명시적으로 사용한다 — `go-grafana-cli`와 동일한 관례.

## 컴포넌트 역할과 현재 상태

| 컴포넌트 | 역할 | 상태 |
|---|---|---|
| `cmd/main` | 진입점. `internal/cli.Execute()` 호출만 담당 | 완료 |
| `internal/cli/root` | 루트 커맨드, 글로벌 플래그 파싱 | 완료 |
| `internal/cli/config` | `config init` — bootstrap 서버 주소 입력받아 설정 파일 저장 | 완료 |
| `internal/cli/cluster` | 클러스터 정보(브로커·컨트롤러·토픽 수) 조회 커맨드 | 완료 |
| `internal/cli/topic` | 토픽 목록/상세/설정/오프셋 조회 커맨드 | 완료 |
| `internal/cli/group` | 컨슈머 그룹 목록/상세(lag) 조회 커맨드 | 완료 |
| `internal/cli/message` | 컨슈머 그룹 미가입 메시지 조회(peek) 커맨드 | 완료 |
| `internal/cli/cliutil` | 에이전트 모드 JSON 래핑·exit code, SDK 클라이언트 연결, 에이전트 모드 사전 판별 | 완료 |
| `internal/config` | config.yaml 로드 + 우선순위 병합(Flag > Env > config.yaml) | 완료 |
| `internal/output` | human/json/yaml 출력 포매터 | 완료 |

## 디렉토리 구조

```
go-kafka-cli/
├── cmd/
│   └── main.go               진입점. internal/cli.Execute() 호출만
├── internal/
│   ├── cli/
│   │   ├── root.go           루트 커맨드, 글로벌 플래그
│   │   ├── cliutil/
│   │   │   ├── agent.go      WriteResult() — 에이전트 모드 JSON 성공 래핑, Meta(페이지네이션, 현재 미사용)
│   │   │   ├── error.go      PrintAgentError()/ExitCode() — JSON 오류 래핑 + exit code 분류
│   │   │   ├── detect.go     ResolveAgentMode() — RunE 진입 전 에이전트 모드 사전 판별
│   │   │   └── client.go     Connect() — config 로드 + SDK 클라이언트 생성을 한 번에
│   │   ├── config/
│   │   │   ├── config.go     config 서브커맨드 진입점
│   │   │   └── init.go       config init — bootstrap 서버 주소 프롬프트 또는 플래그로 입력받아 저장
│   │   ├── cluster/
│   │   │   ├── cluster.go    cluster 서브커맨드 진입점
│   │   │   └── info.go       cluster info
│   │   ├── topic/
│   │   │   ├── topic.go      topic 서브커맨드 진입점, 공유 결과 타입
│   │   │   ├── list.go       topic list
│   │   │   ├── view.go       topic view
│   │   │   ├── config.go     topic config
│   │   │   └── offsets.go    topic offsets
│   │   ├── group/
│   │   │   ├── group.go      group 서브커맨드 진입점, 공유 결과 타입
│   │   │   ├── list.go       group list
│   │   │   └── view.go       group view
│   │   └── message/
│   │       ├── message.go    message 서브커맨드 진입점, 결과 타입(base64 인코딩 포함)
│   │       └── peek.go        message peek
│   ├── config/
│   │   ├── config.go         config 구조체, 코드 기본값(defaultConfig)
│   │   ├── resolve.go        우선순위 병합 로직 + ResolvePath()
│   │   └── save.go           SaveDefault() — default.bootstrap_servers/client_id만 갱신, 나머지 섹션 보존
│   └── output/
│       ├── formatter.go      human / json / yaml 출력
│       └── table.go          테이블 렌더러
├── docs/
│   └── design.md
├── changelog/
├── dist/                     빌드 산출물 (커밋 금지)
├── go.mod
├── go.sum
├── build.sh
├── README.md
└── CHANGELOG.md
```

## 설정 (`~/.kafka-cli/config.yaml`)

3단계 우선순위로 병합한다.

```
CLI 플래그 옵션 > 환경변수 > config.yaml
```

`go-grafana-cli`의 `default.token`에 대응하는 필드가 없다 — Kafka bootstrap 접속에는 (현재 범위에서) 자격증명이 없다.

### config.yaml 전체 스키마

```yaml
# ~/.kafka-cli/config.yaml

default:
  profile: ""                       # 기본 프로필 이름 (비면 "default")
  bootstrap_servers:                # 프로필 "default"의 연결 값
    - "localhost:9092"
  client_id: ""
  timeout: 30                       # 전역 — 모든 프로필에 적용

profiles:                           # 선택. 없으면 위 default.*가 프로필 "default"
  prod:
    bootstrap_servers: ["prod-kafka-1:9092"]
    client_id: ""

output:
  format: "human"
  color: true
  pager: true
  date_format: "2006-01-02 15:04"   # message peek의 레코드 타임스탬프에는 적용되지 않음(항상 나노초 정밀도)

agent:
  enabled: false
```

### 연결 프로필

- 프로필 선택 순서: `--profile` → `KAFKA_CLI_PROFILE` → `default.profile` → `default`. 프로필 `default`는 `profiles.default`가 있으면 그것, 없으면 `default.bootstrap_servers`/`default.client_id`다 — `profiles`가 없는 기존 파일은 그대로 동작한다.
- 프로필이 담는 필드는 `bootstrap_servers`·`client_id`뿐이다. 프로필에 없는 필드는 `default.*`로 채우지 않는다 — 다른 클러스터의 값과 섞이지 않게. `timeout`·`output`·`agent`는 클러스터와 무관해 전역이다.
- 선택된 프로필 값 위에 환경변수(`KAFKA_CLI_BOOTSTRAP_SERVERS`·`KAFKA_CLI_CLIENT_ID`), 그 위에 플래그(`--bootstrap-servers`·`--client-id`)가 덮인다.
- 없는 프로필을 고르면 `config.ProfileError` → 에이전트 모드 code `"profile"`, exit 5. 에러 출력 형식을 정하는 에이전트 모드 판별(`cliutil.ResolveAgentMode`)은 프로필과 무관한 `config.LoadSettings`를 써서, `agent.enabled`가 파일·환경변수에서 왔어도 이 오류를 JSON으로 낸다.
- 이 CLI는 프로필별로 나눌 로컬 상태(캐시·등록부)가 없다.

### 환경변수 매핑

| 환경변수 | 설명 | config.yaml 대응 |
|---|---|---|
| `KAFKA_CLI_PROFILE` | 연결 프로필 이름 | `default.profile` |
| `KAFKA_CLI_BOOTSTRAP_SERVERS` | bootstrap 서버 주소, 쉼표 구분 | 선택된 프로필의 `bootstrap_servers`를 덮음 |
| `KAFKA_CLI_CLIENT_ID` | 클라이언트 ID | 선택된 프로필의 `client_id`를 덮음 |
| `KAFKA_CLI_OUTPUT` | 출력 형식 | `output.format` |
| `KAFKA_CLI_AGENT_MODE` | AI 에이전트 모드 활성화 | `agent.enabled` |

`default.bootstrap_servers`는 YAML에서는 리스트, 환경변수에서는 쉼표로 구분된 문자열이다 — `internal/config/resolve.go`가 `mapstructure.StringToSliceHookFunc(",")`로 두 형태를 모두 같은 필드로 디코딩한다. `--bootstrap-servers` 플래그는 `viper.BindPFlag`로 묶지 않는다 — `pflag.StringSlice`의 `String()`이 `"[a,b]"`(대괄호 포함)를 반환해 그 훅과 충돌하므로, `Load()`가 언마샬 이후 직접 오버라이드한다.

## 컴포넌트 간 데이터 흐름

```
[CLI Layer]  internal/cli/cluster, internal/cli/topic, internal/cli/group, internal/cli/message
      │  (파싱된 플래그)
      ▼
[Config Resolver]  internal/config/resolve.go
  우선순위: Flag > Env(KAFKA_CLI_*) > config.yaml
      │
      ▼
[cliutil.Connect]  internal/cli/cliutil/client.go
  config 로드 + api.NewClient(bootstrap_servers, client_id, timeout) 한 번에
      │
      ▼
[SDK Client]  github.com/hive-ao/go-integrations-sdk/pkg/kafka (외부 SDK, `api` 별칭)
  - franz-go/kadm 기반, 브로커에 직접 dial (터널/프록시 없음)
  - 조회 전용 — produce/설정 변경/오프셋 커밋 엔드포인트는 SDK에 없음
  - FetchRecords는 컨슈머 그룹에 절대 join하지 않는다
      │
      ▼
[Output Formatter]  internal/output/formatter.go
  human / json / yaml 분기 출력
```

매 커맨드가 `api.NewClient`로 연결을 새로 열고 `defer client.Close()`로 정리한다 — CLI 프로세스가 커맨드 하나만 실행하고 종료되는 단발성 특성상 연결 재사용의 이득이 없다.

## 커맨드 개요 (외부 인터페이스)

### 글로벌 플래그

```
--config string             설정 파일 경로 (기본값: ~/.kafka-cli/config.yaml)
--profile string            연결 프로필 이름 (기본값: KAFKA_CLI_PROFILE → default.profile → default)
--bootstrap-servers strings Kafka bootstrap 서버 주소, 쉼표 구분 (config 오버라이드)
--client-id string          클라이언트 ID (config 오버라이드)
--json / --yaml              출력 형식 지정
--no-color                   컬러 출력 비활성화
--agent                      AI 에이전트 모드 (항상 JSON 출력)
```

`go-grafana-cli`의 `--token`/`--debug`에 대응하는 플래그는 없다 — 현재 범위에 자격증명·HTTP 디버그 로그가 없다.

### config

- `config init [--bootstrap-servers] [--client-id]` — bootstrap 서버 주소를 저장한다. 플래그로 주어지지 않으면 대화형 프롬프트로 물어본다. 비대화형 실행인데 값이 없으면 에러. 토큰이 없어 `term.ReadPassword` 마스킹은 쓰지 않는다.
- `config profile list` — 설정 파일의 프로필 이름·`bootstrap_servers`·기본 여부를 이름순으로 출력한다. `client_id`는 내지 않는다. 없는 `--profile`을 줘도 실패하지 않는다(기본 표시가 없을 뿐).
- `config init`의 저장 대상은 `default.bootstrap_servers`/`default.client_id`뿐이다 — `default.timeout`은 파일에 아직 없을 때만 30으로 채우고, `output.*`/`agent.*`는 파일이 이미 있으면 그대로 둔다.

### cluster

- `cluster info` — 브로커 목록(NodeID/Host/Port/Rack)·컨트롤러·토픽 수를 조회한다. human 모드 표는 브로커별 한 행이고, 컨트롤러 노드에는 `*`를 표시한다.

### topic

- `topic list` — 토픽 목록(파티션 수·복제 계수·internal 여부)을 조회한다.
- `topic view <name>` — 파티션별 리더·복제본·ISR을 조회한다.
- `topic config <name>` — 토픽 설정값을 조회한다. sensitive 값은 human 모드에서 `(sensitive)`로 표시한다(브로커가 실제 값 자체를 응답에서 제외).
- `topic offsets <name>` — 파티션별 start(로그 시작)/end(최신) 오프셋을 조회한다.

### group

- `group list` — 컨슈머 그룹 목록(이름·상태·프로토콜 타입)을 조회한다.
- `group view <id>` — 멤버와 파티션별 lag를 조회한다. 존재하지 않는 그룹은 에러가 아니라 `state: Dead`, 빈 멤버로 나온다(Kafka 프로토콜 자체의 동작).

### message

- `message peek <topic> [--partition] [--mode earliest|latest|offset] [--offset] [--limit]` — 컨슈머 그룹에 **절대 join하지 않고** 메시지를 읽는다. `--partition` 생략 시 전체 파티션, `--mode`는 기본 `latest`(새 메시지만), `offset` 모드일 때 `--offset`이 시작 위치다. `--limit`(기본 10) 도달 또는 클라이언트 타임아웃 중 먼저 오는 쪽에서 멈춘다 — 타임아웃으로 멈추는 것은 정상이며 에러가 아니다.
- 레코드 값이 유효한 UTF-8이 아니면 key/value를 base64로 인코딩하고 `encoding: "base64"`를 함께 낸다 — Kafka 페이로드는 임의 바이트라, 그대로 문자열에 넣으면 JSON/YAML 인코딩이 깨지거나 값이 손상된다.

## AI 에이전트 모드

### 활성화 우선순위

1. `--agent` 플래그
2. `KAFKA_CLI_AGENT_MODE=true` 환경변수
3. `config.yaml`의 `agent.enabled: true`

### 성공/오류 JSON 구조

성공 시:

```json
{
  "status": "success",
  "data": { ... }
}
```

오류 시:

```json
{
  "status": "error",
  "error": { "code": "timeout", "message": "..." }
}
```

`code`는 HTTP 상태 코드가 아니라 의미 기반 문자열이다(`go-grafana-cli`와의 차이) — Kafka 에러에는 HTTP 상태가 없고, `pkg/climcp`의 `AgentError.Code`도 원래 문자열 필드다. 현재 네 값을 쓴다: `"timeout"`(`context.DeadlineExceeded` 또는 `net.Error.Timeout() == true`), `"network"`(연결 거부·리셋 등 그 외 `net.Error` — 즉시 실패라 타임아웃이 아니다), `"profile"`(설정 파일에 없는 연결 프로필), `"error"`(그 외 전부). 종료 코드 매핑: `5`=profile(입력 오류, 다른 CLI의 400과 같은 번호), `6`=timeout/network, `1`=그 외 전부.

## 비자명한 설계 결정

- **`config init`이 bootstrap 서버 주소만 입력받는 이유**: `go-grafana-cli`의 "필요한 값만 입력받는 `config init`" 관례(`~/.claude/guidelines/go-cli.md`)를 그대로 따른다. Kafka 접속에 자격증명이 없어 물어볼 값이 이것뿐이다.
- **에러 코드가 문자열인 이유**: `go-grafana-cli`는 Grafana API가 실제로 HTTP 상태 코드를 반환해 그 값을 그대로 실어 날랐다. Kafka는 와이어 프로토콜이라 HTTP 상태가 없고, 억지로 정수 코드를 흉내 내면 근거 없는 매핑이 된다 — 있는 그대로(`timeout`/`error`) 표현한다.
- **매 커맨드가 새 연결을 열고 닫는 이유**: CLI 프로세스는 커맨드 하나만 실행하고 즉시 종료된다. 연결 풀을 오래 유지할 이유가 없고, franz-go의 백그라운드 메타데이터 갱신 고루틴을 프로세스 종료까지 살려둘 필요도 없다 — `Close()`로 바로 정리한다.
- **`message peek`이 그룹 join을 절대 하지 않는 이유**: `pkg/kafka.FetchRecords`가 이미 그룹리스(group-less)로만 동작하게 설계됐다(`go-integrations-sdk`의 `docs/design.md` 참고). 이 CLI가 그 위에 오프셋 커밋 경로를 새로 만들지 않는 한, 운영 컨슈머의 위치를 건드릴 방법이 구조적으로 없다.
- **base64 인코딩 여부를 `encoding` 필드로 알려주는 이유**: 값이 항상 base64인지, 항상 평문인지 호출자가 미리 알 방법이 없다(Kafka 페이로드는 스키마가 없다). 매 레코드마다 명시해 파싱 쪽 추측을 없앤다.
