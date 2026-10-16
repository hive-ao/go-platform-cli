# go-grafana-cli 설계 문서

## 개요

`go-grafana-cli`는 `go-integrations-sdk/pkg/grafana`(조회 전용 클라이언트) 위에 얹은 CLI로, Grafana 대시보드·폴더·데이터소스, Loki 로그, Prometheus 메트릭, 알림 규칙·컨택트 포인트·라우팅·발화 상태, annotation, Tempo 트레이스를 터미널에서 조회한다(2026-08-23 Prometheus/Alerting/Annotations/Tempo 확장). 사람이 직접 사용하는 대화형 모드와 AI 에이전트(n8n, Claude Code 등)가 자동화 워크플로우에서 호출하는 비대화형 모드를 모두 지원한다.

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈명(레포) | `go-grafana-cli` |
| 설치 바이너리명 | `grafana-cli` |
| 언어 | Go |
| 내부 API 클라이언트 | `github.com/hive-ao/go-integrations-sdk/pkg/grafana`(조회 전용) |
| 설정 파일 | `~/.grafana-cli/config.yaml` |
| 출력 형식 | human-readable(기본), JSON(`--json`), YAML(`--yaml`) |

## 운영 환경·제약

- Grafana CLI/MCP를 그대로 붙여 쓸 때의 위험성(쓰기·삭제·alerting 관리·범용 API 패스스루가 조회 도구와 한 서버에 묶여 있는 문제)을 피하기 위해 `go-integrations-sdk/pkg/grafana`를 조회 전용으로 신설했고(`go-integrations-sdk`의 `docs/design.md` 참고), 이 CLI는 그 SDK만 소비한다. **SDK 자체가 조회 전용이라 이 CLI에는 생성·수정·삭제 커맨드가 원천적으로 없다** — `go-gitlab-cli`의 `mr delete`처럼 "커맨드는 있지만 항상 거부"하는 스텁조차 만들 근거가 없다(애초에 그런 함수가 SDK에 없다). Prometheus/Alerting/Annotations/Tempo도 동일하게 조회 전용이다 — 알림 규칙·컨택트 포인트·라우팅의 생성·수정·삭제 커맨드는 없다.
- 전역 설치형 CLI 도구다. `build.sh`가 arm64/amd64를 모두 빌드해 `dist/`에 저장하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/grafana-cli`로 자동 복사한다. 서버에 배포되지 않는다.
- `build.sh`는 설치 직후 `~/.grafana-cli/config.yaml`이 없고 대화형 터미널(`[ -t 0 ]`)이면 방금 설치한 바이너리로 `grafana-cli config init`을 호출해 최소 설정 파일을 생성한다. 비대화형(CI 등)이면 건너뛴다. 프롬프트 로직 자체는 셸이 아니라 `internal/cli/config`에만 있다 — 언제든 재실행해서 설정을 다시 입력·갱신할 수 있게, 그리고 바이너리만 받아 설치하는 소비자(소스를 clone하지 않아 `build.sh`를 실행할 일이 없는 경우)도 같은 입력 경로를 쓸 수 있게 하기 위해서다(`~/.claude/guidelines/go-cli.md`의 "초기 설정 입력" 절에 이 CLI를 계기로 일반 규칙을 추가했다, 사용자 확인 2026-07-19).
- CI는 GitHub Actions(`.github/workflows/ci.yml`)다. `push`/`pull_request`마다 `go vet`·`go test`·`go build`를 돌고, 태그(`v*`) push 시에는 darwin arm64/amd64 바이너리를 GitHub Release로 발행한다(`grafana-cli-darwin-arm64`·`grafana-cli-darwin-amd64`). 기존 `.gitlab-ci.yml`은 GitLab 시절 설정이라 남아 있을 뿐 현재 CI는 아니다.
- **비공개 SDK 인증은 `SDK_GITHUB_TOKEN`으로 한다**: SDK(`github.com/hive-ao/go-integrations-sdk`)가 hive-ao 비공개 저장소라 CI의 `go` 명령 전에 `GOPRIVATE=github.com/hive-ao/*`와 `git config --global url."https://x-access-token:${SDK_GITHUB_TOKEN}@github.com/hive-ao/".insteadOf "https://github.com/hive-ao/"`를 설정한다. `SDK_GITHUB_TOKEN`은 이 저장소의 Actions 시크릿(또는 조직 시크릿)이며, GitHub Actions 기본 `GITHUB_TOKEN`은 다른 private 저장소를 읽지 못해 별도 토큰이 필요하다. 로컬은 `gh auth login` 자격증명으로 충분하다.
- 설정 파일 경로는 Go 공통 지침의 기본값(`~/.config/<앱명>/config.yaml`)이 아닌 `~/.grafana-cli/config.yaml`을 명시적으로 사용한다 — `go-gitlab-cli`와 동일한 예외(사용자 요청에 따른 전역 설치형 CLI 관례).
- 원격 저장소는 GitHub `hive-ao/go-grafana-cli`다(원래 사내 GitLab `frefins` 그룹에서 이관). `go-gitlab-cli`/`go-github-cli`/`go-dooray-cli`도 같은 `hive-ao` 조직에 있다.

## 컴포넌트 역할과 현재 상태

| 컴포넌트 | 역할 | 상태 |
|---|---|---|
| `cmd/main` | 진입점. `internal/cli.Execute()` 호출만 담당 | 완료 |
| `internal/cli/root` | 루트 커맨드, 글로벌 플래그 파싱 | 완료 |
| `internal/cli/config` | `config init` — 호스트/토큰 입력받아 설정 파일(선택 프로필) 저장, `config profile list` — 프로필 이름·호스트·기본 여부 | 완료 |
| `internal/cli/dashboard` | 대시보드 검색/상세 조회 커맨드 | 완료 |
| `internal/cli/folder` | 폴더 목록/상세 조회 커맨드 | 완료 |
| `internal/cli/datasource` | 데이터소스 목록/상세 조회 커맨드 | 완료 |
| `internal/cli/loki` | Loki 로그 range/instant 쿼리, 라벨/라벨값 조회 커맨드 | 완료 |
| `internal/cli/prometheus` | PromQL 순간/range 쿼리, 메트릭·라벨·메타데이터·시리즈 조회 커맨드 | 완료 |
| `internal/cli/alert` | 알림 규칙·컨택트 포인트·라우팅 정책·발화 알림 조회 커맨드 | 완료 |
| `internal/cli/annotation` | 주석 조회·태그 목록 커맨드 | 완료 |
| `internal/cli/tempo` | TraceQL 트레이스 검색·단건 조회·태그 조회 커맨드 | 완료 |
| `internal/cli/cliutil` | 에이전트 모드 JSON 래핑·exit code, 에이전트 모드 사전 판별, `ResolveTimeRange`(loki/prometheus/annotation/tempo 공유) | 완료 |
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
│   │   │   ├── detect.go     ResolveAgentMode() — RunE 진입 전 에이전트 모드 사전 판별
│   │   │   └── timerange.go  ResolveTimeRange() — --since/--start/--end 공유 파싱 (loki/prometheus/annotation/tempo)
│   │   ├── config/
│   │   │   ├── config.go     config 서브커맨드 진입점
│   │   │   ├── config.go     config 그룹 + config profile list (토큰 제외)
│   │   │   └── init.go       config init — 호스트/토큰 프롬프트 또는 플래그로 입력받아 선택 프로필에 저장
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
│   │   ├── loki/
│   │   │   ├── loki.go           loki 서브커맨드 진입점, 공유 결과 타입(logEntry/stringListResult)
│   │   │   ├── query_range.go    loki query-range — LogQL range 쿼리
│   │   │   ├── query.go          loki query — LogQL 순간 쿼리
│   │   │   ├── labels.go         loki labels
│   │   │   └── label_values.go   loki label-values
│   │   ├── prometheus/
│   │   │   ├── prometheus.go     prometheus 서브커맨드 진입점, 공유 결과 타입(queryResult/stringListResult), formatMetric
│   │   │   ├── query.go          prometheus query — PromQL 순간 쿼리
│   │   │   ├── query_range.go    prometheus query-range — PromQL range 쿼리
│   │   │   ├── metrics.go        prometheus metrics
│   │   │   ├── labels.go         prometheus labels
│   │   │   ├── label_values.go   prometheus label-values
│   │   │   ├── metadata.go       prometheus metadata
│   │   │   └── series.go         prometheus series
│   │   ├── alert/
│   │   │   ├── alert.go          alert 서브커맨드 진입점
│   │   │   ├── rule.go           alert rule list/view
│   │   │   ├── contact_point.go  alert contact-point list
│   │   │   ├── policy.go         alert policy view
│   │   │   └── firing.go         alert firing
│   │   ├── annotation/
│   │   │   ├── annotation.go     annotation 서브커맨드 진입점, 공유 결과 타입
│   │   │   ├── list.go           annotation list
│   │   │   └── tags.go           annotation tags
│   │   └── tempo/
│   │       ├── tempo.go          tempo 서브커맨드 진입점, stringListResult
│   │       ├── search.go         tempo search
│   │       ├── trace.go          tempo trace view
│   │       ├── tags.go           tempo tags
│   │       └── tag_values.go     tempo tag-values
│   ├── config/
│   │   ├── config.go         config 구조체, 코드 기본값(defaultConfig)
│   │   ├── resolve.go        우선순위 병합·프로필 선택 + ResolvePath()·Profiles()·LoadGlobal()
│   │   └── save.go           SaveProfile() — 선택 프로필의 host/token만 갱신, 나머지 섹션 보존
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
├── .github/workflows/ci.yml  GitHub Actions CI (vet·test·build, 태그 시 Release)
├── .gitlab-ci.yml            GitLab 시절 CI 설정 (현재 CI 아님)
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
  # profile: ops                    # 선택, 기본 프로필 이름
  host: "https://grafana.example.com"
  token: "glsa_xxxxxxxxxxxx"
  timeout: 30                       # 모든 프로필 공통

# profiles:                         # 선택, Grafana 인스턴스·조직 여럿. 각 프로필은 default.*를 물려받지 않는다
#   ops:
#     host: "https://ops-grafana.example.com"
#     token: "glsa_yyyyyyyyyyyy"

output:
  format: "human"
  color: true
  pager: true
  date_format: "2006-01-02 15:04"   # loki 커맨드의 로그 타임스탬프에는 적용되지 않음(아래 "loki" 절 참고)

agent:
  enabled: false
```

### 연결 프로필

`profiles.<이름>.{host,token}` + `default.profile`(기본 프로필 이름). 선택 순서 `--profile` → `GRAFANA_CLI_PROFILE` → `default.profile` → `default`. `Load`가 선택된 프로필 값을 `cfg.Default.Host/Token`에 채우므로 명령 코드는 그대로 `cfg.Default.*`를 읽는다(`cfg.Active`가 선택된 이름).

- `profiles`가 없거나 `profiles.default`가 없으면 `default.host/token` 자체가 프로필 `default`다 — 기존 파일 동작 불변.
- 프로필에 없는 필드는 `default.*`로 채우지 않는다(다른 인스턴스 토큰과 섞이지 않게). `default.timeout`·`output`·`agent`는 전역이다. `--host`·`--token`·`GRAFANA_CLI_HOST/TOKEN`은 선택된 프로필 값을 덮는다.
- 없는 프로필은 `config.ProfileError` → 종료 코드 `1`, `--agent` `code` 400(`MissingError`와 같은 「설정 오류」 분류 — 이 CLI에는 400 전용 종료 코드가 없다).
- 에이전트 모드 판별(`cliutil.ResolveAgentMode`)은 프로필을 고르지 않는 `config.LoadGlobal`을 쓴다 — 없는 프로필 오류 자체도 `agent.enabled`·`GRAFANA_CLI_AGENT_MODE`면 JSON으로 나간다.
- 계정에 묶인 로컬 상태(캐시·등록부)가 없어 프로필별로 나눌 파일이 없다.
- `config profile list`는 이름·host·기본 여부만 출력한다(토큰 제외). 없는 `--profile`을 줘도 실패하지 않는다.

### 환경변수 매핑

| 환경변수 | 설명 | config.yaml 대응 |
|---|---|---|
| `GRAFANA_CLI_PROFILE` | 연결 프로필 이름 | `default.profile` |
| `GRAFANA_CLI_HOST` | Grafana 호스트 URL | 선택된 프로필의 `host`를 덮음 |
| `GRAFANA_CLI_TOKEN` | 서비스 계정 토큰 | 선택된 프로필의 `token`을 덮음 |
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
[API Client]  github.com/hive-ao/go-integrations-sdk/pkg/grafana (외부 SDK, `api` 별칭)
  - HTTP 클라이언트(타임아웃)
  - Bearer 토큰 헤더 자동 주입
  - 조회 전용 — 쓰기/삭제/alerting 규칙·라우팅 관리 엔드포인트는 SDK에 없음
      │
      ├── pkg/grafana/dashboard.go    대시보드 검색/조회
      ├── pkg/grafana/folder.go       폴더 목록/조회
      ├── pkg/grafana/datasource.go   데이터소스 목록/조회
      ├── pkg/grafana/query.go        Loki 전용 프록시 경로(range/instant/labels/label-values)
      ├── pkg/grafana/prometheus.go   Prometheus 전용 프록시 경로(query/query_range/metrics/labels/label_values/metadata/series)
      ├── pkg/grafana/alerting.go     알림 규칙/컨택트 포인트/라우팅/발화 알림 조회 (코어 API, 프록시 아님)
      ├── pkg/grafana/annotation.go   주석/주석 태그 조회 (코어 API)
      └── pkg/grafana/tempo.go        Tempo 전용 프록시 경로(search/traces/tags/tag values)
      │
      ▼
[Output Formatter]  internal/output/formatter.go
  human / json / yaml 분기 출력
```

## 커맨드 개요 (외부 인터페이스)

### 글로벌 플래그

```
--config string   설정 파일 경로 (기본값: ~/.grafana-cli/config.yaml)
--profile string  연결 프로필 이름 (기본값: GRAFANA_CLI_PROFILE → default.profile → default)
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
- 저장 대상은 선택된 프로필(`--profile` → `GRAFANA_CLI_PROFILE` → `default.profile` → `default`)의 host/token뿐이다. 프로필 `default`(그리고 `profiles.default`가 없을 때)는 `default.host`/`default.token`에, 그 외는 `profiles.<이름>.host/token`에 쓴다. `default.timeout`은 파일에 아직 없을 때만 30으로 채우고, `output.*`/`agent.*` 등 다른 섹션은 파일이 이미 있으면 그대로 둔다(`config.SaveProfile`이 기존 파일을 맵으로 읽어 그 키만 갱신 후 재저장).
- `config profile list` — 프로필 이름·host·기본 여부(`*`). 토큰은 출력하지 않는다.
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
- `pkg/grafana`가 Loki 전용 프록시 경로만 쓰기 때문에, 이 커맨드로는 Loki에 로그를 쓰거나 지울 방법이 없다(`go-integrations-sdk`의 `docs/design.md` 참고).

### prometheus

- `prometheus query --datasource <uid> --query <promql> [--time]` — PromQL 순간 쿼리.
- `prometheus query-range --datasource <uid> --query <promql> [--since|--start/--end] [--step]` — PromQL range 쿼리. `--step`(기본 15s)을 구간에 맞게 조정해야 한다 — 구간이 길고 step이 작으면 포인트 수가 과도해진다.
- `prometheus metrics/labels/label-values/metadata/series` — 메트릭 이름·라벨·메타데이터·시리즈 열거.
- **`query`/`query-range` 결과는 human 모드에서 `resultType`과 "전체 결과는 --json/--yaml 참고"만 보여준다** — Result의 실제 모양이 `resultType`(vector/matrix/scalar/string)에 따라 달라 고정된 표로 만들 수 없다(`dashboard view`가 전체 모델을 human 모드에 안 보여주는 것과 같은 이유).
- `--since`/`--start`/`--end`는 `loki`와 동일한 의미로 `cliutil.ResolveTimeRange`를 공유한다.
- Prometheus 전용 프록시 경로만 쓴다 — 이 커맨드로 다른 데이터소스 타입(SQL 등)에 닿을 방법은 없다.

### alert

- `alert rule list` / `alert rule view <uid>` — 알림 규칙 목록/상세.
- `alert contact-point list` — 컨택트 포인트 목록. **`Settings`의 url·token류 키는 SDK 단계에서 이미 마스킹(`***`)돼 있다.**
- `alert policy view` — 알림 라우팅 정책 트리. human 모드도 JSON을 그대로 pretty-print한다 — 트리가 대개 작아 대시보드 모델과 달리 요약 없이도 읽을 만하다.
- `alert firing` — 현재 발화 중인 알림 목록.
- 알림 규칙·컨택트 포인트·라우팅의 생성·수정·삭제 커맨드는 없다 — SDK가 조회 전용이다.

### annotation

- `annotation list [--since|--start/--end] [--tag (반복)] [--limit]` — 주석 조회.
- `annotation tags` — 주석 태그 목록.
- 주석 생성 커맨드는 없다.

### tempo

- `tempo search --datasource <uid> --query <traceql> [--since] [--limit]` — TraceQL 트레이스 검색.
- `tempo trace view --datasource <uid> <trace-id>` — 트레이스 상세(스팬 트리, OpenTelemetry JSON). human 모드는 트레이스 ID만 보여주고 전체 스팬 트리는 `--json`/`--yaml`로만 확인한다 — 대시보드 모델과 같은 이유(크고 중첩이 깊음).
- `tempo tags --datasource <uid>` — 태그 이름 목록. Tempo가 스코프(resource/span/intrinsic 등)별로 나눠 반환하는 것을 평탄화·중복 제거해 하나의 목록으로 보여준다.
- `tempo tag-values --datasource <uid> <tag>` — 특정 태그의 값 목록. Tempo가 값마다 함께 반환하는 타입 정보는 버리고 값만 남긴다.
- Tempo 전용 프록시 경로만 쓴다. Tempo의 검색 시간 범위는 Unix epoch 초 단위다(RFC3339가 아님) — `SearchTraces`가 이 변환을 담당한다.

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

`code`는 Grafana API가 반환한 HTTP 상태 코드(응답에서 유래하지 않았으면 0). 종료 코드 매핑: `2`=401, `3`=403, `4`=404, `6`=네트워크/타임아웃, `1`=그 외 전부. Grafana 주소·토큰이 설정되지 않았으면 API를 부르기 전에 「설정 필요」 오류(종료 코드 `1`, `code` 400, `config.LoadRequired`)로 끝난다 — 네트워크 오류(`6`)가 아니다. `go-gitlab-cli`의 `5`(422) 매핑은 없다 — 이 CLI는 쓰기 요청이 없어 422(Unprocessable Entity)가 발생할 경로 자체가 없다.

## 비자명한 설계 결정

- **`config init`이 host/token 두 값만 입력받는 이유**: 코드 기본값이 있는 값(timeout=30, output.format=human 등)까지 프롬프트에 넣으면 사용자가 매번 Enter만 누르는 무의미한 단계가 늘어난다. Grafana 접속에 실제로 필요한(코드로 대신할 수 없는) 값은 호스트 URL과 토큰뿐이라 이 둘로 한정했다(사용자 확인, 2026-07-19). 이 결정을 계기로 `~/.claude/guidelines/go-cli.md`에 "필요한 값만 입력받는 `config init` 서브커맨드" 관례를 일반 규칙으로 추가했다.
- **기본값을 `config.yaml`로 컴파일해(embed) 갖고 있지 않은 이유**: 논의 중 "기본 설정을 YAML로 컴파일해 내장하는 게 낫지 않냐"는 질문이 나왔으나, `internal/config/config.go`의 `defaultConfig()`(Go 코드)가 이미 기본값의 단일 진실 공급원이다. YAML을 추가로 embed하면 같은 값(timeout=30 등)을 두 곳(Go 구조체 + 임베드된 YAML)에서 관리하게 되어 드리프트 위험만 생기고 실질적 이득이 없다(사용자 확인, 2026-07-19). `config.yaml.example`은 런타임 기본값이 아니라 사람이 읽는 문서 목적이라 이 논의와 성격이 다르다 — 소스를 clone하지 않고 바이너리만 받아 쓰는 소비자를 지원하게 되면 그때 `go:embed`로 `config.yaml.example`을 내장해 `config example` 같은 커맨드로 노출하는 방안을 검토할 수 있다(현재는 필요 없어 보류).
- **`config init`이 기존 파일을 덮어쓰지 않고 병합하는 이유**: 처음엔 `build.sh`처럼 파일 전체를 heredoc으로 새로 쓰는 방식도 고려했으나, `config init`은 최초 설치 때뿐 아니라 토큰 로테이션 등으로 재실행될 수 있다. 그때마다 사용자가 `config.yaml.example`을 참고해 직접 추가해둔 `output.*`/`agent.*` 설정이 사라지면 놀라운 데이터 손실이 된다. `SaveProfile`은 기존 파일을 맵으로 읽어 `default` 섹션만 갱신하는 방식으로 이를 피한다 — 대신 YAML 주석은 라운드트립 과정에서 사라진다(`gopkg.in/yaml.v3`가 일반 맵을 통한 재직렬화에서 주석을 보존하지 않음, 사소한 트레이드오프로 감수).
- **생성·수정·삭제 커맨드를 아예 두지 않은 이유**: `go-gitlab-cli`는 GitLab API에 있는 삭제를 정책적으로 감싸지 않거나(`comment delete` 등, SDK가 삭제를 지원하지 않음) 되돌릴 수 없는 작업이라 항상 거부하는 스텁(`project delete` 등)을 둔다. 이 CLI는 그 두 경우 어느 쪽도 아니다 — 내부 SDK(`pkg/grafana`)가 조회 함수만 제공해서, 쓰기 계열 함수 자체가 호출할 대상이 없다. 스텁을 만들 이유가 없어 만들지 않았다(사용자 확인, 2026-07-19).
- **`loki` 커맨드만 `cfg.Output.DateFormat`을 따르지 않는 이유**: 다른 모든 도메인(dashboard/folder/datasource)은 분 단위 타임스탬프로도 충분하지만, 로그는 같은 초 안에서도 여러 줄이 기록되는 경우가 흔해 분 단위로는 순서를 구분할 수 없다. Loki 자체가 나노초 정밀도로 타임스탬프를 반환하는 것과도 일관된다.
- **Loki range/instant 쿼리 결과를 스트림별 그룹에서 평탄화·시간순 정렬하는 이유**: Grafana/Loki API가 반환하는 원본 구조(`{stream: {...labels}, values: [[ts, line], ...]}[]`)를 그대로 노출하면, 여러 라벨 조합에 걸친 로그를 시간순으로 훑어보려는 사람이 직접 병합해야 한다. CLI가 미리 병합해 `TIME | LABELS | LINE` 표 하나로 보여준다.
- **`--since` 기본값을 1시간으로 둔 이유**: Loki API 자체는 `start`/`end`를 요구하지만(생략 불가), 실사용에서 매번 절대 시각을 계산해 넘기는 것은 번거롭다. `go-integrations-sdk`의 `QueryLokiRange`는 이 편의 기능을 SDK 레벨에 두지 않았으므로(그 SDK는 얇은 HTTP 래퍼로 남기는 것이 목적), CLI 레벨에서 `--since` 상대 시간 플래그로 흡수했다.
- **`dashboard view`가 human 모드에서 전체 JSON 모델을 보여주지 않는 이유**: 대시보드 모델은 패널·타겟·템플릿 변수까지 포함해 수백 줄에 달할 수 있어, `text/tabwriter` 기반 표나 한 줄 요약으로 인간이 읽기 좋게 렌더링할 방법이 없다. 요약 필드만 사람이 읽는 기본 출력으로 두고, 전체 모델이 필요한 경우(자동화, `jq` 파이프라인 등)는 `--json`/`--agent`를 쓰도록 안내한다.
- **`--since`/`--start`/`--end`를 `cliutil.ResolveTimeRange`로 공유하게 만든 이유(2026-08-23)**: 원래 `loki` 패키지에만 있던 비공개 `resolveTimeRange`를 `prometheus query-range`/`prometheus series`/`annotation list`/`tempo search` 4곳이 필요로 하게 되면서, 그대로 두면 같은 로직이 4곳에 복제되거나 서로 미묘하게 달라질 위험이 생겼다. 형제 서브커맨드 패키지가 서로를 직접 참조하면 패키지 경계 원칙에 어긋나므로(`go-slack-cli`의 `cliutil.MessageListResult`와 같은 이유), 이미 모든 커맨드가 의존하는 `cliutil`로 옮겼다.
- **Prometheus `query`/`query-range` 결과를 human 모드에서 테이블로 만들지 않은 이유**: `resultType`(vector/matrix/scalar/string)에 따라 `result`의 JSON 구조 자체가 달라, 고정된 컬럼으로 표를 만들려면 4가지 분기를 다 구현하고 유지보수해야 한다. `dashboard view`가 이미 "크고 가변적인 구조는 --json으로 미룬다" 선례를 세워뒀으므로 그대로 따랐다 — 최소한의 위험으로 4개 커맨드(query, query-range 공용)를 완성하는 쪽을 택했다.
- **Tempo `tags`/`tag-values`가 원본 응답 구조를 그대로 넘기지 않는 이유**: Tempo API는 태그를 스코프별로 묶어 반환하고(`tags`), 태그 값에는 타입 정보를 함께 반환한다(`tag-values`). 이 CLI의 용도(검색 쿼리를 만들기 위해 "어떤 태그/값이 있는지" 훑어보기)에는 스코프·타입 구분이 필요 없어, SDK 단계에서 평탄화한 값만 노출한다 — 필요해지면 원본 구조를 살리는 별도 커맨드를 추가할 수 있다.
- **알림 라우팅 정책(`alert policy view`)만 human 모드에서 원본 JSON을 그대로 pretty-print하는 이유**: 대시보드 모델·트레이스 스팬 트리와 달리 라우팅 정책 트리는 보통 수십 줄 이내라 요약 없이 바로 읽을 만하다. 다만 여전히 재귀 구조라 고정된 Go 타입으로 만들지 않고 `any`로 디코딩한다(대시보드의 `Model` 필드와 같은 이유) — `json.RawMessage`를 직접 쓰면 yaml.v3가 base64로 인코딩해버린다.
