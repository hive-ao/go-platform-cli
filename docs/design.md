# go-platform-cli 설계 문서

## 개요

사내 플랫폼 CLI(`mariadb-cli` 등)를 한 저장소에서 Go 멀티 모듈로 만든다. CLI 하나가 모듈 하나이고 바이너리 하나다.

요구(사람 결정 2026-10-22, 그대로): "사내 플랫폼 CLI는 앞으로 이 저장소에서 모노레포(Go 멀티 모듈)로 개발한다. 새 CLI부터 여기서 만든다. 개발 기준 참고: go-*-cli 전부(go-aws-cli … go-youtube-cli)와 go-integrations-sdk."

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 저장소 모듈 경로 | `github.com/hive-ao/go-platform-cli` — 기존 CLI·SDK가 모두 `github.com/hive-ao/<저장소>`다 |
| CLI 모듈 경로 | `github.com/hive-ao/go-platform-cli/cli/<이름>` |
| 언어 | Go 1.25(`go.work`·각 모듈), Cobra + pflag |
| API 클라이언트 | 저장소 밖 `go-integrations-sdk`(`/Volumes/Develop/workspace/devtools/go-integrations-sdk`)의 `pkg/<이름>` |
| 브랜치 | `develop`에서 개발, `main`은 병합 전용. 원격 저장소는 아직 없다 |

## 구조

```
go-platform-cli/
├── cli/
│   └── <이름>/                 CLI 하나 = 모듈 하나 = 바이너리 하나
│       ├── go.mod             module github.com/hive-ao/go-platform-cli/cli/<이름>
│       ├── cmd/main.go        os.Exit(cli.Execute())만
│       ├── internal/cli/      root.go · <도메인>/ · cliutil/
│       ├── internal/output/   (필요할 때) 표·JSON 출력
│       ├── internal/config/   (필요할 때) 설정·환경변수 해석
│       ├── build.sh           ./dist 빌드 + ~/.local/bin 설치 — cli/<이름>에서 실행
│       ├── README.md          그 CLI의 사용법
│       └── docs/design.md     그 CLI의 명령·출력 계약·결정
├── docs/                      저장소 전체 설계·작업 계획
├── go.work / go.work.sum      모든 cli/* 를 use, SDK는 replace
├── Makefile                   모듈 순회 build·vet·test·tidy
├── CHANGELOG.md · changelog/  저장소 하나의 변경 로그(항목 앞에 CLI 이름)
└── README.md                  CLI 목록과 개발 방법
```

## 결정

| 결정 | 이유 |
|---|---|
| CLI는 `cli/<이름>/`에 둔다(`go-monorepo.md`의 `services/` 대신) | 배포 단위가 서버 프로세스가 아니라 CLI 바이너리다. `cmd/<이름>`은 각 모듈 안의 `cmd/`와 겹쳐 쓰지 않는다 |
| 디렉터리 이름은 대상 이름(`mariadb`), 바이너리 이름은 기존대로 `<이름>-cli`(`mariadb-cli`) | 하이브 노드·스킬이 바이너리 이름으로 부른다. 저장소를 옮겨도 소비자는 바뀌지 않는다 |
| API 클라이언트는 `go-integrations-sdk`에 남기고 이 저장소로 옮기지 않는다 | SDK는 태그(`pkg/<이름>/vX.Y.Z`)로 다른 CLI·서버가 이미 소비한다. 여기서는 소비만 한다 |
| SDK는 태그가 있으면 `require <태그>`, 없으면 `require … v0.0.0` + `replace`(`go.work`와 그 CLI `go.mod` 둘 다) | `go-monorepo.md` 「로컬 모듈 참조」 — `GOWORK=off`·저장소 밖 `go install`에서도 빌드되게. 상대 경로는 `go.work` 기준 `../go-integrations-sdk/pkg/<이름>`, `cli/<이름>/go.mod` 기준 `../../../go-integrations-sdk/pkg/<이름>` |
| CLI 공통 헬퍼(`cliutil`·`output`)를 아직 `pkg/`로 빼지 않는다. 두 번째 CLI가 이 저장소에 들어올 때 두 CLI를 대조해 `pkg/cliutil`·`pkg/output`(독립 모듈)으로 뺀다 | CLI가 하나일 때 뽑은 공통 부품은 그 CLI 모양에 맞춰진다. 기존 go-*-cli에도 같은 헬퍼가 저장소마다 조금씩 다르다 |
| 변경 로그는 저장소 루트 하나 | `hivectl commit --changelog`가 루트 `changelog/`에 쓴다. 항목 제목에 CLI 이름을 붙여 가른다 |
| 릴리스 태그는 `cli/<이름>/vX.Y.Z` | 모듈 경로가 `<저장소>/cli/<이름>`이라 Go가 그 접두로 태그를 찾는다. 태그는 사람이 정한다 |
| CI·배포는 원격 저장소가 생긴 뒤 하이브 DevOps 흐름으로 구성한다 | 지금은 원격이 없어 돌릴 것이 없다 |

## 새 CLI를 더할 때

1. `cli/<이름>/`에 모듈을 만든다 — 구조는 위 표, 참고는 기존 `go-<이름>-cli`·`cli/mariadb`.
2. `go.work`의 `use`와 `Makefile`의 `CLIS`에 같이 등록한다.
3. SDK 패키지를 쓰면 위 「SDK」 결정대로 물린다.
4. `cli/<이름>/docs/design.md`(계획자)·`cli/<이름>/README.md`를 둔다. 루트 `README.md` 목록에 한 줄.

## CLI 목록

| CLI | 바이너리 | 설계 | 출처 |
|---|---|---|---|
| `cli/mariadb` | `mariadb-cli` | [cli/mariadb/docs/design.md](../cli/mariadb/docs/design.md) | `go-mariadb-cli` `a62c2c6`에서 옮김 |
