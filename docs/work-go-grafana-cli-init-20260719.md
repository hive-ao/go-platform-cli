# 작업 계획 — go-grafana-cli 신설 (2026-07-19)

## 배경

Grafana CLI/MCP를 그대로 붙여 쓸 때의 위험성(쓰기·삭제·alerting 관리·범용 API 패스스루가 조회 도구와 한 서버에 묶여 있는 문제)을 사용자와 논의한 뒤, `go-integrations-sdk/pkg/grafana`에 조회 전용 API 클라이언트를 신설했다(`go-integrations-sdk`의 `docs/work-grafana-readonly-client-20260719.md` 참고, `pkg/grafana/v0.2.0` 발행 완료). 이 SDK를 사람이 터미널에서 바로 쓸 수 있도록 감싸는 CLI로 `go-grafana-cli`를 신설한다.

구조·배포 방식·개발 설정은 `go-gitlab-cli`를 참고 프로젝트로 삼았다(go.md "구현 시작 전 참고 프로젝트 확인" 절차에 따라 사용자 확인, 2026-07-19).

## 범위 (신규 공개 심볼)

| 추가할 커맨드 | 시그니처(플래그) | 대응 API/근거 | 용도 |
|---|---|---|---|
| `dashboard list` | `[--query string]` | `pkg/grafana.ListDashboards` | 대시보드 검색 |
| `dashboard view` | `<uid>` | `pkg/grafana.GetDashboard` | 대시보드 상세(요약 + `--json`으로 전체 모델) |
| `folder list` | (없음) | `pkg/grafana.ListFolders` | 폴더 목록 |
| `folder view` | `<uid>` | `pkg/grafana.GetFolder` | 폴더 상세 |
| `datasource list` | (없음) | `pkg/grafana.ListDatasources` | 데이터소스 목록 |
| `datasource view` | `<uid>` | `pkg/grafana.GetDatasource` | 데이터소스 상세 |
| `loki query-range` | `--datasource string --query string [--since duration] [--start string] [--end string] [--limit int]` | `pkg/grafana.QueryLokiRange` | 로그 range 조회 |
| `loki query` | `--datasource string --query string [--time string] [--limit int]` | `pkg/grafana.QueryLoki` | 로그 순간 조회 |
| `loki labels` | `--datasource string` | `pkg/grafana.ListLokiLabels` | 라벨 이름 목록 |
| `loki label-values` | `--datasource string <label>` | `pkg/grafana.ListLokiLabelValues` | 특정 라벨의 값 목록 |

생성·수정·삭제 커맨드는 없다 — `pkg/grafana` 자체가 조회 함수만 제공해서 감쌀 대상이 없다(스텁도 만들지 않음, 사용자 확인).

## 구조

`go-gitlab-cli`의 `cmd/`, `internal/cli/{root,cliutil}`, `internal/config`, `internal/output`, `build.sh`, `.gitlab-ci.yml`, `.gitmessage.txt`, `.gitignore` 패턴을 그대로 이식하되, 이 CLI에 대응이 없는 것(`--project` 플래그/`cliutil.ProjectPath`, create/update용 `cliutil.Override*`/`Optional*` 헬퍼, `cliutil.Confirm`)은 가져오지 않는다. 상세 구조는 `docs/design.md` "디렉토리 구조" 참고.

- 바이너리명 `grafana-cli`, 설정 파일 `~/.grafana-cli/config.yaml`, 환경변수 `GRAFANA_CLI_*`
- `internal/cli/cliutil/error.go`의 `classify()`는 `gitlab.ErrorResponse` 대신 `pkg/grafana.APIError`를 기준으로 HTTP 상태 코드를 추출하도록 새로 작성(422 매핑은 제외 — 쓰기 요청이 없어 발생 경로가 없음)
- `internal/cli/loki`는 다른 도메인과 달리 `cfg.Output.DateFormat`을 따르지 않고 항상 RFC3339Nano로 타임스탬프를 출력(로그 순서 판별에 필요한 정밀도 때문, `docs/design.md` "비자명한 설계 결정" 참고). 여러 스트림 결과를 시간순으로 평탄화해 `TIME | LABELS | LINE` 표로 렌더링

## 진행 상태

- [x] 참고 프로젝트 확인 (go-gitlab-cli, 사용자 확인)
- [x] 작업 계획 수립 (이 문서)
- [x] git init (원격은 아직 없음 — 로컬 커밋만 우선 진행, 사용자 확인)
- [x] `cmd/main.go`, `internal/cli/root.go` 작성
- [x] `internal/config`, `internal/output` 작성
- [x] `internal/cli/cliutil`(agent.go/error.go/detect.go) 작성
- [x] `internal/cli/dashboard`, `internal/cli/folder`, `internal/cli/datasource`, `internal/cli/loki` 작성
- [x] `go build`/`go vet`/`gofmt` 통과, `--help` 출력 스모크 테스트
- [x] `build.sh`, `.gitlab-ci.yml`, `.gitmessage.txt`, `.gitignore`, `config.yaml.example` 작성
- [x] `docs/design.md`, `README.md` 작성
- [x] 원격 저장소 생성 및 push — `gitlab.frefins.link/frefins/go-grafana-cli`(frefins 그룹), GitHub 미러 없음
- [ ] 실제 Grafana 인스턴스 대상 수동 검증 — 별도 진행
