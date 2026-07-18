# go-grafana-cli 설계 문서

## 개요

`go-grafana-cli`는 `go-integrations-sdk/pkg/grafana`(조회 전용 클라이언트) 위에 얹은 CLI로, Grafana 대시보드·폴더·데이터소스와 Loki 로그를 터미널에서 조회한다. 사람이 직접 사용하는 대화형 모드와 AI 에이전트(n8n, Claude Code 등)가 자동화 워크플로우에서 호출하는 비대화형 모드를 모두 지원한다.

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈명(레포) | `go-grafana-cli` |
| 설치 바이너리명 | `grafana-cli` |
| 언어 | Go |
| 내부 API 클라이언트 | `gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana`(조회 전용) |
| 설정 파일 | `~/.grafana-cli/config.yaml` |
| 출력 형식 | human-readable(기본), JSON(`--json`), YAML(`--yaml`) |

## 운영 환경·제약

- Grafana CLI/MCP를 그대로 붙여 쓸 때의 위험성(쓰기·삭제·alerting 관리·범용 API 패스스루가 조회 도구와 한 서버에 묶여 있는 문제)을 피하기 위해 `go-integrations-sdk/pkg/grafana`를 조회 전용으로 신설했고(`go-integrations-sdk`의 `docs/design.md` 참고), 이 CLI는 그 SDK만 소비한다. **SDK 자체가 조회 전용이라 이 CLI에는 생성·수정·삭제 커맨드가 원천적으로 없다** — `go-gitlab-cli`의 `mr delete`처럼 "커맨드는 있지만 항상 거부"하는 스텁조차 만들 근거가 없다(애초에 그런 함수가 SDK에 없다).
- 전역 설치형 CLI 도구다. `build.sh`가 arm64/amd64를 모두 빌드해 `dist/`에 저장하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/grafana-cli`로 자동 복사한다. 서버에 배포되지 않는다.
- `build.sh`는 설치 직후 `~/.grafana-cli/config.yaml`이 없고 대화형 터미널(`[ -t 0 ]`)이면 방금 설치한 바이너리로 `grafana-cli config init`을 호출해 최소 설정 파일을 생성한다. 비대화형(CI 등)이면 건너뛴다. 프롬프트 로직 자체는 셸이 아니라 `internal/cli/config`에만 있다 — 언제든 재실행해서 설정을 다시 입력·갱신할 수 있게, 그리고 바이너리만 받아 설치하는 소비자(소스를 clone하지 않아 `build.sh`를 실행할 일이 없는 경우)도 같은 입력 경로를 쓸 수 있게 하기 위해서다(`~/.claude/guidelines/go-cli.md`의 "초기 설정 입력" 절에 이 CLI를 계기로 일반 규칙을 추가했다, 사용자 확인 2026-07-19).
- GitLab CI는 `go-gitlab-cli`/`go-github-cli`와 동일한 2-스테이지 패턴(`build`/`publish`)이다. `publish`는 태그(`v*`) push 시에만 GitLab Package Registry(Generic package `grafana-cli`)에 darwin arm64/amd64 바이너리를 올린다 — `go-mcp-server`처럼 이 CLI 소스를 체크아웃하지 않고 컴파일된 바이너리만 받아 쓰려는 소비자를 위해서다.
- `pkg/grafana`가 private 모듈(`gitlab.frefins.link/sk.choi/go-integrations-sdk`)이라 CI의 `before_script`에 `GOPRIVATE`+`SDK_DEPLOY_TOKEN_*` 설정이 필요하다 — `go-gitlab-cli`/`go-github-cli`와 동일한 이유·동일한 그룹 레벨 CI/CD 변수를 그대로 재사용한다.
- 설정 파일 경로는 Go 공통 지침의 기본값(`~/.config/<앱명>/config.yaml`)이 아닌 `~/.grafana-cli/config.yaml`을 명시적으로 사용한다 — `go-gitlab-cli`와 동일한 예외(사용자 요청에 따른 전역 설치형 CLI 관례).
- GitLab 원격 저장소는 `gitlab.frefins.link/frefins/go-grafana-cli`(frefins 그룹)에 생성했다 — `go-gitlab-cli`/`go-dooray-cli`와 같은 네임스페이스다(사용자 확인, 2026-07-19). `go-github-cli`처럼 GitHub 미러는 두지 않았다. `SDK_DEPLOY_TOKEN_*`은 frefins 그룹 레벨 CI/CD 변수라 이 프로젝트에도 별도 설정 없이 그대로 적용된다.

## 컴포넌트 역할과 현재 상태

| 컴포넌트 | 역할 | 상태 |
|---|---|---|
| `cmd/main` | 진입점. `internal/cli.Execute()` 호출만 담당 | 완료 |
| `internal/cli/root` | 루트 커맨드, 글로벌 플래그 파싱 | 완료 |
| `internal/cli/config` | `config init` — 호스트/토큰 입력받아 설정 파일 저장 | 완료 |
| `internal/cli/dashboard` | 대시보드 검색/상세 조회 커맨드 | 완료 |
| `internal/cli/folder` | 폴더 목록/상세 조회 커맨드 | 완료 |
| `internal/cli/datasource` | 데이터소스 목록/상세 조회 커맨드 | 완료 |
| `internal/cli/loki` | Loki 로그 range/instant 쿼리, 라벨/라벨값 조회 커맨드 | 완료 |
| `internal/cli/cliutil` | 에이전트 모드 JSON 래핑·exit code, 에이전트 모드 사전 판별 | 완료 |
| `internal/config` | config.yaml 로드 + 우선순위 병합(Flag > Env > config.yaml) | 완료 |
| `internal/output` | human/json/yaml 출력 포매터 | 완료 |

## 디렉토리 구조

Go 공통 지침의 "전역 설치형" 패턴을 따른다. `cmd/`는 진입점만 두고, Cobra 커맨드 트리(플래그 파싱 + Grafana API 호출·`internal/output` 위임)는 `internal/cli/`에 둔다.

`go-gitlab-cli`를 구조 참고 프로젝트로 삼되, 이 CLI에는 대응하는 것이 없어 가져오지 않은 것들이 있다: `--project` 플래그/`cliutil.ProjectPath`(Grafana는 프로젝트 스코프 개념이 없다), `cliutil.OverrideString` 등 create/update용 플래그 헬퍼(생성/수정 커맨드 자체가 없다), `cliutil.Confirm`(파괴적 커맨드가 없어 확인 프롬프트가 필요 없다).

```
go-grafana-cli/
├── cmd/
│   └── main.go               진입점. internal/cli.Execute() 호출만
├── internal/
│   ├── cli/
│   │   ├── root.go           루트 커맨드, 글로벌 플래그
│   │   ├── cliutil/
│   │   │   ├── agent.go      WriteResult() — 에이전트 모드 JSON 성공 래핑, Meta(페이지네이션, 현재 미사용)
│   │   │   ├── error.go      PrintAgentError()/ExitCode() — JSON 오류 래핑 + exit code 분류 (grafana.APIError 기반)
│   │   │   └── detect.go     ResolveAgentMode() — RunE 진입 전 에이전트 모드 사전 판별
│   │   ├── config/
│   │   │   ├── config.go     config 서브커맨드 진입점
│   │   │   └── init.go       config init — 호스트/토큰 프롬프트 또는 플래그로 입력받아 저장
│   │   ├── dashboard/
│   │   │   ├── dashboard.go  dashboard 서브커맨드 진입점, 결과 타입
│   │   │   ├── list.go       dashboard list
│   │   │   └── view.go       dashboard view
│   │   ├── folder/
│   │   │   ├── folder.go     folder 서브커맨드 진입점, 결과 타입
│   │   │   ├── list.go       folder list
│   │   │   └── view.go       folder view
│   │   ├── datasource/
│   │   │   ├── datasource.go datasource 서브커맨드 진입점, 결과 타입
│   │   │   ├── list.go       datasource list
│   │   │   └── view.go       datasource view
│   │   └── loki/
│   │       ├── loki.go           loki 서브커맨드 진입점, 공유 결과 타입(logEntry/stringListResult)
│   │       ├── query_range.go    loki query-range — LogQL range 쿼리
│   │       ├── query.go          loki query — LogQL 순간 쿼리
│   │       ├── labels.go         loki labels
│   │       └── label_values.go   loki label-values
│   ├── config/
│   │   ├── config.go         config 구조체, 코드 기본값(defaultConfig)
│   │   ├── resolve.go        우선순위 병합 로직 + ResolvePath()
│   │   └── save.go           SaveDefault() — default.host/token만 갱신, 나머지 섹션 보존
│   └── output/
│       ├── formatter.go      human / json / yaml 출력
│       └── table.go          테이블 렌더러
├── docs/
│   └── design.md
├── changelog/
├── dist/                     빌드 산출물 (커밋 금지)
├── config.yaml.example
├── go.mod
├── go.sum
├── build.sh
├── .gitlab-ci.yml
├── .gitmessage.txt
├── README.md
└── CHANGELOG.md
```

## 설정 (`~/.grafana-cli/config.yaml`)

3단계 우선순위로 병합한다.

```
CLI 플래그 옵션 > 환경변수 > config.yaml
```

`go-gitlab-cli`의 `project.*`(생성/수정 시 사용할 기본값) 같은 섹션이 없다 — 이 CLI에 생성/수정 커맨드 자체가 없기 때문이다.

### config.yaml 전체 스키마

```yaml
# ~/.grafana-cli/config.yaml

default:
  host: "https://grafana.example.com"
  token: "glsa_xxxxxxxxxxxx"
  timeout: 30

output:
  format: "human"
  color: true
  pager: true
  date_format: "2006-01-02 15:04"   # loki 커맨드의 로그 타임스탬프에는 적용되지 않음(아래 "loki" 절 참고)

agent:
  enabled: false
```

### 환경변수 매핑

| 환경변수 | 설명 | config.yaml 대응 |
|---|---|---|
| `GRAFANA_CLI_HOST` | Grafana 호스트 URL | `default.host` |
| `GRAFANA_CLI_TOKEN` | 서비스 계정 토큰 | `default.token` |
| `GRAFANA_CLI_OUTPUT` | 출력 형식 | `output.format` |
| `GRAFANA_CLI_AGENT_MODE` | AI 에이전트 모드 활성화 | `agent.enabled` |

## 컴포넌트 간 데이터 흐름

```
[CLI Layer]  internal/cli/dashboard, internal/cli/folder, internal/cli/datasource, internal/cli/loki
      │  (파싱된 플래그)
      ▼
[Config Resolver]  internal/config/resolve.go
  우선순위: Flag > Env(GRAFANA_CLI_*) > config.yaml
      │
      ▼
[API Client]  gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/grafana (외부 SDK, `api` 별칭)
  - HTTP 클라이언트(타임아웃)
  - Bearer 토큰 헤더 자동 주입
  - 조회 전용 — 쓰기/삭제/alerting 관리 엔드포인트는 SDK에 없음
      │
      ├── pkg/grafana/dashboard.go   대시보드 검색/조회
      ├── pkg/grafana/folder.go      폴더 목록/조회
      ├── pkg/grafana/datasource.go  데이터소스 목록/조회
      └── pkg/grafana/query.go       Loki 전용 프록시 경로(range/instant/labels/label-values)
      │
      ▼
[Output Formatter]  internal/output/formatter.go
  human / json / yaml 분기 출력
```

## 커맨드 개요 (외부 인터페이스)

### 글로벌 플래그

```
--config string   설정 파일 경로 (기본값: ~/.grafana-cli/config.yaml)
--host string     Grafana 호스트 URL (config 오버라이드)
--token string    서비스 계정 토큰 (config 오버라이드)
--json / --yaml    출력 형식 지정
--no-color         컬러 출력 비활성화
--agent            AI 에이전트 모드 (항상 JSON 출력)
--debug            HTTP 요청/응답 디버그 출력
```

`go-gitlab-cli`에 있는 `--project` 플래그는 없다 — Grafana API는 프로젝트 스코프 개념이 없다.

### config

- `config init [--host] [--token]` — Grafana 호스트 URL·서비스 계정 토큰을 저장한다. 플래그로 주어지지 않은 값은 대화형 프롬프트로 물어본다(토큰은 `term.ReadPassword`로 에코 없이 입력). 비대화형 실행인데 값이 없으면 에러.
- 저장 대상은 `default.host`/`default.token`뿐이다 — `default.timeout`은 파일에 아직 없을 때만 30으로 채우고, `output.*`/`agent.*` 등 다른 섹션은 파일이 이미 있으면 그대로 둔다(`config.SaveDefault`가 기존 파일을 맵으로 읽어 `default` 키만 갱신 후 재저장).
- `build.sh`가 최초 설치 시 이 커맨드를 호출한다(위 "운영 환경·제약" 참고).

### dashboard

- `dashboard list [--query]` — 제목/태그로 대시보드를 검색한다. `--query` 생략 시 토큰이 접근 가능한 전체 대시보드.
- `dashboard view <uid>` — 대시보드 상세를 조회한다. human 모드는 요약(UID/Title/Slug/Folder UID/Version/URL)만 보여주고, 전체 JSON 모델(패널 정의 등)은 `--json`/`--yaml`로만 확인할 수 있다 — 모델이 크고 중첩이 깊어 사람이 읽기 좋은 표 형태로 요약할 수 없기 때문이다.

### folder

- `folder list` — 폴더 목록을 조회한다.
- `folder view <uid>` — 폴더 상세(부모 폴더 UID 포함)를 조회한다.

### datasource

- `datasource list` — 데이터소스 목록을 조회한다.
- `datasource view <uid>` — 데이터소스 상세를 조회한다. 자격증명은 절대 포함되지 않는다 — Grafana API 자체가 `secureJsonData`를 응답에서 제외한다(`pkg/grafana` README 참고).

### loki

- `loki query-range --datasource <uid> --query <logql>` — LogQL range 쿼리. `--since`(기본 `1h`, Go duration 문자열)로 상대 시간을 지정하거나, `--start`/`--end`(RFC3339)로 절대 시간을 지정한다. `--start`가 있으면 `--since`는 무시되고, `--end` 생략 시 now. `--limit`(기본 100).
- `loki query --datasource <uid> --query <logql>` — LogQL 순간 쿼리. `--time`(RFC3339, 생략 시 now), `--limit`(기본 100).
- `loki labels --datasource <uid>` — 라벨 이름 목록.
- `loki label-values --datasource <uid> <label>` — 특정 라벨의 값 목록.
- **로그 타임스탬프는 항상 RFC3339Nano로 출력한다** — `cfg.Output.DateFormat`(기본 분 단위 `2006-01-02 15:04`)을 그대로 적용하면 로그 순서 판별에 필요한 초 이하 정밀도가 사라지기 때문에, `loki` 커맨드만 이 설정을 따르지 않는다(아래 "비자명한 설계 결정" 참고).
- 여러 스트림(서로 다른 라벨 조합)에 걸친 결과를 시간순으로 병합해 하나의 목록으로 평탄화한다(`internal/cli/loki/loki.go`의 `newLogEntryList`) — Grafana/Loki가 스트림별로 묶어 반환하는 원본 구조를 그대로 노출하면 시간 순으로 로그를 훑어보기 어렵기 때문이다.
- `pkg/grafana`가 Loki 전용 프록시 경로만 쓰기 때문에, 이 커맨드로는 Loki에 로그를 쓰거나 지울 방법이 없다 — Prometheus 등 다른 데이터소스 타입도 조회할 수 없다(`go-integrations-sdk`의 `docs/design.md` 참고).

## AI 에이전트 모드

### 활성화 우선순위

1. `--agent` 플래그
2. `GRAFANA_CLI_AGENT_MODE=true` 환경변수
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
  "error": { "code": 404, "message": "..." }
}
```

`code`는 Grafana API가 반환한 HTTP 상태 코드(응답에서 유래하지 않았으면 0). 종료 코드 매핑: `2`=401, `3`=403, `4`=404, `6`=네트워크/타임아웃, `1`=그 외 전부. `go-gitlab-cli`의 `5`(422) 매핑은 없다 — 이 CLI는 쓰기 요청이 없어 422(Unprocessable Entity)가 발생할 경로 자체가 없다.

## 비자명한 설계 결정

- **`config init`이 host/token 두 값만 입력받는 이유**: 코드 기본값이 있는 값(timeout=30, output.format=human 등)까지 프롬프트에 넣으면 사용자가 매번 Enter만 누르는 무의미한 단계가 늘어난다. Grafana 접속에 실제로 필요한(코드로 대신할 수 없는) 값은 호스트 URL과 토큰뿐이라 이 둘로 한정했다(사용자 확인, 2026-07-19). 이 결정을 계기로 `~/.claude/guidelines/go-cli.md`에 "필요한 값만 입력받는 `config init` 서브커맨드" 관례를 일반 규칙으로 추가했다.
- **기본값을 `config.yaml`로 컴파일해(embed) 갖고 있지 않은 이유**: 논의 중 "기본 설정을 YAML로 컴파일해 내장하는 게 낫지 않냐"는 질문이 나왔으나, `internal/config/config.go`의 `defaultConfig()`(Go 코드)가 이미 기본값의 단일 진실 공급원이다. YAML을 추가로 embed하면 같은 값(timeout=30 등)을 두 곳(Go 구조체 + 임베드된 YAML)에서 관리하게 되어 드리프트 위험만 생기고 실질적 이득이 없다(사용자 확인, 2026-07-19). `config.yaml.example`은 런타임 기본값이 아니라 사람이 읽는 문서 목적이라 이 논의와 성격이 다르다 — 소스를 clone하지 않고 바이너리만 받아 쓰는 소비자를 지원하게 되면 그때 `go:embed`로 `config.yaml.example`을 내장해 `config example` 같은 커맨드로 노출하는 방안을 검토할 수 있다(현재는 필요 없어 보류).
- **`config init`이 기존 파일을 덮어쓰지 않고 병합하는 이유**: 처음엔 `build.sh`처럼 파일 전체를 heredoc으로 새로 쓰는 방식도 고려했으나, `config init`은 최초 설치 때뿐 아니라 토큰 로테이션 등으로 재실행될 수 있다. 그때마다 사용자가 `config.yaml.example`을 참고해 직접 추가해둔 `output.*`/`agent.*` 설정이 사라지면 놀라운 데이터 손실이 된다. `SaveDefault`는 기존 파일을 맵으로 읽어 `default` 섹션만 갱신하는 방식으로 이를 피한다 — 대신 YAML 주석은 라운드트립 과정에서 사라진다(`gopkg.in/yaml.v3`가 일반 맵을 통한 재직렬화에서 주석을 보존하지 않음, 사소한 트레이드오프로 감수).
- **생성·수정·삭제 커맨드를 아예 두지 않은 이유**: `go-gitlab-cli`는 GitLab API에 있는 삭제를 정책적으로 감싸지 않거나(`comment delete` 등, SDK가 삭제를 지원하지 않음) 되돌릴 수 없는 작업이라 항상 거부하는 스텁(`project delete` 등)을 둔다. 이 CLI는 그 두 경우 어느 쪽도 아니다 — 내부 SDK(`pkg/grafana`)가 조회 함수만 제공해서, 쓰기 계열 함수 자체가 호출할 대상이 없다. 스텁을 만들 이유가 없어 만들지 않았다(사용자 확인, 2026-07-19).
- **`loki` 커맨드만 `cfg.Output.DateFormat`을 따르지 않는 이유**: 다른 모든 도메인(dashboard/folder/datasource)은 분 단위 타임스탬프로도 충분하지만, 로그는 같은 초 안에서도 여러 줄이 기록되는 경우가 흔해 분 단위로는 순서를 구분할 수 없다. Loki 자체가 나노초 정밀도로 타임스탬프를 반환하는 것과도 일관된다.
- **Loki range/instant 쿼리 결과를 스트림별 그룹에서 평탄화·시간순 정렬하는 이유**: Grafana/Loki API가 반환하는 원본 구조(`{stream: {...labels}, values: [[ts, line], ...]}[]`)를 그대로 노출하면, 여러 라벨 조합에 걸친 로그를 시간순으로 훑어보려는 사람이 직접 병합해야 한다. CLI가 미리 병합해 `TIME | LABELS | LINE` 표 하나로 보여준다.
- **`--since` 기본값을 1시간으로 둔 이유**: Loki API 자체는 `start`/`end`를 요구하지만(생략 불가), 실사용에서 매번 절대 시각을 계산해 넘기는 것은 번거롭다. `go-integrations-sdk`의 `QueryLokiRange`는 이 편의 기능을 SDK 레벨에 두지 않았으므로(그 SDK는 얇은 HTTP 래퍼로 남기는 것이 목적), CLI 레벨에서 `--since` 상대 시간 플래그로 흡수했다.
- **`dashboard view`가 human 모드에서 전체 JSON 모델을 보여주지 않는 이유**: 대시보드 모델은 패널·타겟·템플릿 변수까지 포함해 수백 줄에 달할 수 있어, `text/tabwriter` 기반 표나 한 줄 요약으로 인간이 읽기 좋게 렌더링할 방법이 없다. 요약 필드만 사람이 읽는 기본 출력으로 두고, 전체 모델이 필요한 경우(자동화, `jq` 파이프라인 등)는 `--json`/`--agent`를 쓰도록 안내한다.
