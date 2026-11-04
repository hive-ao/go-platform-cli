# grafana-cli 확장 — prometheus · alert · annotation · tempo 커맨드 추가

`go-mcp-server`의 `grafana-mcp 확장` 기능 2단계. SDK에 추가되는 조회 함수 18개를 CLI 커맨드로 노출한다.

전체 기능 진행 상태는 `go-mcp-server`의 `docs/features/grafana-mcp.md`가 소유한다.

## 전제

- **선행 조건:** `go-integrations-sdk/pkg/grafana`에 함수 18개가 먼저 추가돼야 한다.
- **조회 전용 방침을 유지한다.** SDK에 쓰기 함수가 없으므로 쓰기 커맨드를 만들 수 없다 — `README.md`·`docs/design.md`의 기존 선언을 그대로 유지한다.
- **전 커맨드 `--agent --json` 지원 필수.** `grafana-mcp`가 이 봉투를 파싱한다.
- 기존 커맨드(`dashboard`/`folder`/`datasource`/`loki`)는 건드리지 않는다.

## 범위 — 추가할 서브커맨드 18개

`--datasource <uid>`는 Prometheus·Tempo 커맨드의 필수 플래그다 (`loki` 커맨드와 동일한 관례).

| 커맨드 | SDK 함수 | 주요 플래그 |
|---|---|---|
| `prometheus query --datasource --query` | `QueryPrometheus` | `--time` |
| `prometheus query-range --datasource --query` | `QueryPrometheusRange` | `--since`(기본 1h) 또는 `--start`/`--end`, `--step` |
| `prometheus metrics --datasource` | `ListPrometheusMetrics` | |
| `prometheus labels --datasource` | `ListPrometheusLabels` | |
| `prometheus label-values --datasource <label>` | `ListPrometheusLabelValues` | |
| `prometheus metadata --datasource` | `ListPrometheusMetadata` | `--metric` |
| `prometheus series --datasource --match` | `ListPrometheusSeries` | `--since` 또는 `--start`/`--end` |
| `alert rule list` | `ListAlertRules` | |
| `alert rule view <uid>` | `GetAlertRule` | |
| `alert contact-point list` | `ListContactPoints` | |
| `alert policy view` | `GetNotificationPolicyTree` | |
| `alert firing` | `ListFiringAlerts` | |
| `annotation list` | `ListAnnotations` | `--since` 또는 `--start`/`--end`, `--tag`(반복), `--limit`(기본 100) |
| `annotation tags` | `ListAnnotationTags` | |
| `tempo search --datasource --query` | `SearchTraces` | `--since`, `--limit`(기본 20) |
| `tempo trace view --datasource <traceID>` | `GetTrace` | |
| `tempo tags --datasource` | `ListTempoTagNames` | |
| `tempo tag-values --datasource <tag>` | `ListTempoTagValues` | |

## 작업 순서

- [x] `prometheus` 커맨드 그룹 7개
- [x] `alert` 커맨드 그룹 5개
- [x] `annotation` 커맨드 그룹 2개
- [x] `tempo` 커맨드 그룹 4개
- [x] `README.md` 전체 커맨드 표 갱신
- [x] `docs/design.md` — 조회 전용 방침 유지 근거 그대로, 커버 영역만 갱신
- [x] `CHANGELOG.md` + `changelog/20260823.md`
- [x] 빌드 후 존재하지 않는 호스트 대상으로 18개 커맨드 전부 스모크 테스트 — 각 커맨드가 공식 문서로 확인한 정확한 엔드포인트 경로로 요청을 구성하는지까지 확인했다. 실제 Grafana 인스턴스 대상 조회는 미검증

## 주의

- `--since` 기본값·`--start`/`--end` 상호배타 처리는 기존 `loki query-range` 구현과 동일하게 맞춘다 — 두 그룹이 다르게 동작하면 AI가 헷갈린다.
- `alert contact-point list`는 웹훅 URL 등 민감값이 섞일 수 있다. SDK 단계에서 마스킹하지만, CLI 출력 포맷터가 원본 JSON을 그대로 흘리지 않는지 확인한다.
- `prometheus query`의 결과는 `resultType`에 따라 구조가 달라진다. 사람용 출력은 vector/matrix를 표로 정리하고, `--json`은 원형 그대로 낸다.
