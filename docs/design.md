# go-platform-cli 설계 문서

## 개요

CLI(`mariadb-cli` 등)를 한 저장소에서 Go 멀티 모듈로 만든다. CLI 하나가 모듈 하나이고 바이너리 하나다.

목적: 파편화된 CLI를 한곳에 모아 관리한다. 옮긴 저장소는 보관한다.

요구(사람 결정 2026-10-22, 그대로): "새로운 cli 부터 만들어보자. 개발시 기준 참고 프로젝트는 go-*-cli 와 go-integrations-sdk 이다."

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 저장소 모듈 경로 | `github.com/hive-ao/go-platform-cli` — 기존 CLI·SDK가 모두 `github.com/hive-ao/<저장소>`다 |
| CLI 모듈 경로 | `github.com/hive-ao/go-platform-cli/cli/<이름>` |
| 언어 | Go 1.25(`go.work`·각 모듈), Cobra + pflag |
| API 클라이언트 | 이 저장소 `pkg/<이름>`, 또는 이미 태그가 있는 `go-integrations-sdk`의 `pkg/<이름>` |
| 브랜치·원격 | `develop`에서 개발, `main`은 병합 전용. origin `https://github.com/hive-ao/go-platform-cli` (비공개) |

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
├── pkg/
│   └── <이름>/                 새 CLI가 쓰는 API 클라이언트(독립 모듈)
├── docs/                      저장소 전체 설계·작업 계획
├── go.work / go.work.sum      모든 cli/*·pkg/* 를 use
├── Makefile                   모듈 순회 build·vet·test·tidy
├── CHANGELOG.md · changelog/  저장소 하나의 변경 로그(항목 앞에 CLI 이름)
└── README.md                  CLI 목록과 개발 방법
```

## 결정

| 결정 | 이유 |
|---|---|
| CLI는 `cli/<이름>/`에 둔다(`go-monorepo.md`의 `services/` 대신) | 배포 단위가 서버 프로세스가 아니라 CLI 바이너리다. `cmd/<이름>`은 각 모듈 안의 `cmd/`와 겹쳐 쓰지 않는다 |
| 디렉터리 이름은 대상 이름(`mariadb`), 바이너리 이름은 기존대로 `<이름>-cli`(`mariadb-cli`) | 하이브 노드·스킬이 바이너리 이름으로 부른다. 저장소를 옮겨도 소비자는 바뀌지 않는다 |
| 이미 태그가 있는 `go-integrations-sdk` 패키지는 그 태그로 `require`해 쓴다 | 다른 CLI·서버가 이미 그 태그를 소비한다. 같은 클라이언트를 두 벌 두지 않는다 |
| 새 CLI가 쓰는 새 클라이언트는 이 저장소 `pkg/<이름>/`(독립 모듈 `github.com/hive-ao/go-platform-cli/pkg/<이름>`)에 둔다 | 사람 답(결정 #45a12f7f): "go-integrations-sdk 가 아닌 …go-platform-cli 여기다", SDK 태그는 만들지 않는다. 태그 없는 SDK 패키지는 저장소 밖 `replace`로만 물려 공개 저장소에서 `go install`이 안 된다 |
| `cli/<이름>`이 `pkg/<이름>`을 쓸 때는 `require … v0.0.0` + `replace … => ../../pkg/<이름>`(`go.mod`), `go.work`에 둘 다 `use` | `go-monorepo.md` 「로컬 모듈 참조」 — `GOWORK=off`에서도 빌드되게 |
| CLI 공통 헬퍼(`cliutil`·`output`)를 아직 `pkg/`로 빼지 않는다. 두 번째 CLI가 이 저장소에 들어올 때 두 CLI를 대조해 `pkg/cliutil`·`pkg/output`(독립 모듈)으로 뺀다 | CLI가 하나일 때 뽑은 공통 부품은 그 CLI 모양에 맞춰진다. 기존 go-*-cli에도 같은 헬퍼가 저장소마다 조금씩 다르다 |
| 변경 로그는 저장소 루트 하나 | `hivectl commit --changelog`가 루트 `changelog/`에 쓴다. 항목 제목에 CLI 이름을 붙여 가른다 |
| 릴리스 태그는 `cli/<이름>/vX.Y.Z` | 모듈 경로가 `<저장소>/cli/<이름>`이라 Go가 그 접두로 태그를 찾는다. 태그는 사람이 정한다 |
| CI·배포는 하이브 DevOps 흐름으로 구성한다 | 첫 CLI가 develop에 들어온 뒤 구성한다 |

## 새 CLI를 더할 때

1. `cli/<이름>/`에 모듈을 만든다 — 구조는 위 표, 참고는 기존 `go-<이름>-cli`·`cli/mariadb`.
2. `go.work`의 `use`와 `Makefile`의 `CLIS`(클라이언트는 `PKGS`)에 같이 등록한다.
3. 클라이언트는 위 결정대로 — 태그 있는 SDK면 `require`, 없으면 `pkg/<이름>`을 만든다.
4. `cli/<이름>/docs/design.md`(계획자)·`cli/<이름>/README.md`를 둔다. 루트 `README.md` 목록에 한 줄.

## CLI 목록

| CLI | 바이너리 | 설계 | 출처 |
|---|---|---|---|
| `cli/aws` | `aws-ro-cli` | [cli/aws/README.md](../cli/aws/README.md) | `go-aws-cli` main `0669e72`에서 subtree로 옮김(이력 보존) |
| `cli/cloudflare` | `cloudflare-cli` | [cli/cloudflare/README.md](../cli/cloudflare/README.md) | `go-cloudflare-cli` main `d71d081`에서 subtree로 옮김(이력 보존) |
| `cli/dooray` | `dooray-cli` | [cli/dooray/docs/design.md](../cli/dooray/docs/design.md) | `go-dooray-cli` main `d007f96`에서 subtree로 옮김(이력 보존) |
| `cli/ga4` | `ga4-cli` | [cli/ga4/README.md](../cli/ga4/README.md) | `go-ga4-cli` main `7d2f6bb`에서 subtree로 옮김(이력 보존) |
| `cli/git` | `git-cli` | [cli/git/docs/design.md](../cli/git/docs/design.md) | `go-git-cli` main `d79367d`에서 subtree로 옮김(이력 보존) |
| `cli/github` | `github-cli` | [cli/github/docs/design.md](../cli/github/docs/design.md) | `go-github-cli` main `7b3a0c4`에서 subtree로 옮김(이력 보존) |
| `cli/gitlab` | `gitlab-cli` | [cli/gitlab/docs/design.md](../cli/gitlab/docs/design.md) | `go-gitlab-cli` main `f3e09eb`에서 subtree로 옮김(이력 보존) |
| `cli/grafana` | `grafana-cli` | [cli/grafana/docs/design.md](../cli/grafana/docs/design.md) | `go-grafana-cli` main `a7c5566`에서 subtree로 옮김(이력 보존) |
| `cli/kafka` | `kafka-cli` | [cli/kafka/docs/design.md](../cli/kafka/docs/design.md) | `go-kafka-cli` main `2bec785`에서 subtree로 옮김(이력 보존) |
| `cli/mariadb` | `mariadb-cli` | [cli/mariadb/docs/design.md](../cli/mariadb/docs/design.md) | `go-mariadb-cli` `a62c2c6`에서 옮김. 클라이언트·가드 `pkg/mariadb`는 `go-integrations-sdk` `4b7ffb0`(태그 없음, 로컬 브랜치 `feat/mariadb-sdk`는 지웠다)에서 옮김 |
| `cli/quality` | `quality-cli` | [cli/quality/README.md](../cli/quality/README.md) | `go-quality-cli` main `090e8b7`에서 subtree로 옮김(이력 보존) |
| `cli/slack` | `slack-cli` | [cli/slack/docs/design.md](../cli/slack/docs/design.md) | `go-slack-cli` main `f2360b4`에서 subtree로 옮김(이력 보존) |
| `cli/sonar` | `sonar-cli` | [cli/sonar/README.md](../cli/sonar/README.md) | `go-sonar-cli` main `edfb63b`에서 subtree로 옮김(이력 보존) |
| `cli/youtube` | `youtube-cli` | [cli/youtube/README.md](../cli/youtube/README.md) | `go-youtube-cli` main `49c0b13`에서 subtree로 옮김(이력 보존) |
