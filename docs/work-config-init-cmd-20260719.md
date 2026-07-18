# 작업 계획 — `config init` 커맨드 추가 (2026-07-19)

## 배경

`build.sh`만 설치 시점에 대화형으로 host/token을 물어봤는데, 이 로직이 셸 스크립트 안에만 있어서 (1) 나중에 토큰을 바꾸고 싶어도 재실행할 방법이 없고 (2) 소스를 clone하지 않고 컴파일된 바이너리만 받아 쓰는 소비자는 이 입력 과정 자체를 가질 수 없다는 문제가 있었다. 언제든 실행할 수 있는 전용 서브커맨드로 옮기기로 했다(사용자 확인, 2026-07-19). 이 패턴을 `~/.claude/guidelines/go-cli.md`에도 일반 규칙으로 추가했다.

## 범위 (신규 공개 심볼)

| 추가할 함수/커맨드 | 시그니처 | 대응 API/근거 | 용도 |
|---|---|---|---|
| `config init` | `[--host string] [--token string]` | `config.SaveDefault` | Grafana 호스트·토큰 입력(플래그 또는 프롬프트) 후 설정 파일에 저장 |
| `config.SaveDefault` | `(path, host, token string) error` | `gopkg.in/yaml.v3` | `default.host`/`default.token`만 갱신, 나머지 섹션 보존 |
| `config.ResolvePath` | `(flags *pflag.FlagSet) (string, error)` | 기존 비공개 `configPath`를 export | `Load`와 `config init`이 동일한 설정 파일 경로 해석 로직을 공유 |

## 결정 사항

- **호스트·토큰 두 값만 입력받는다** — 코드 기본값이 있는 값(timeout, output.format 등)은 프롬프트 대상에서 제외(사용자 확인).
- **`config.yaml`을 컴파일해(embed) 기본값으로 갖고 있지 않는다** — `defaultConfig()`(Go 코드)가 이미 단일 진실 공급원이라 embed는 중복만 늘린다(사용자 확인). 상세 근거는 `docs/design.md` "비자명한 설계 결정" 참고.
- **기존 설정 파일이 있으면 덮어쓰지 않고 병합한다** — `default` 섹션만 갱신, `output.*`/`agent.*`는 보존. YAML 주석은 라운드트립 과정에서 사라짐(감수).
- 토큰 입력은 `golang.org/x/term`의 `term.ReadPassword`로 에코 없이 받는다(신규 의존성).
- `build.sh`는 자체 heredoc 로직을 제거하고 설치 직후 `grafana-cli config init`을 호출하도록 위임한다.

## 진행 상태

- [x] 작업 계획 수립 (이 문서)
- [x] `internal/config/save.go`(`SaveDefault`), `internal/config/resolve.go`(`ResolvePath` export) 작성
- [x] `internal/cli/config/config.go`, `init.go` 작성, `root.go`에 연결
- [x] `golang.org/x/term` 의존성 추가, `go mod tidy`
- [x] `build.sh`를 `config init` 호출로 단순화
- [x] `go build`/`go vet`/`gofmt` 통과, 수동 스모크 테스트(플래그로 신규 생성 + 기존 파일 병합 보존 확인)
- [x] `README.md`, `docs/design.md` 갱신
- [x] `~/.claude/guidelines/go-cli.md`에 "초기 설정 입력(`config init`)" 절 추가
