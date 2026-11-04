# go-platform-cli 프로젝트 지침

공통 지침은 `~/.claude/CLAUDE.md`·`~/.claude/guidelines/`(Go: `go.md`·`go-cli.md`·`go-monorepo.md`)를 따른다. 여기는 이 저장소에서만 참인 것만 적는다.

- CLI는 `cli/<이름>/`의 독립 모듈이다. 새 CLI·모듈은 `go.work`의 `use`와 `Makefile`의 `CLIS`에 같이 등록한다 — [docs/design.md](docs/design.md) 「새 CLI를 더할 때」.
- 빌드·검사는 저장소 루트에서 `make build vet test`. 루트에서 `go build ./...`는 통하지 않는다.
- 새 CLI의 API 클라이언트는 이 저장소 `pkg/<이름>`(독립 모듈)에 둔다. 이미 태그가 있는 `go-integrations-sdk` 패키지는 그 태그로 쓴다. 클라이언트에 `Delete*` 메서드를 만들지 않는다(SDK와 같은 규칙).
- 다른 CLI의 `internal/`을 import하지 않는다.
- 되돌릴 수 없는 명령(삭제·병합·초기화·강제 push·destroy·HTTP DELETE 등)은 기본으로 막는다 — `RunE` 맨 앞에서 `pkg/guard`. 여는 것은 사람이 `~/.config/hive-cli/allow.yaml`에 명령 경로를 넣는 것뿐이다. 에이전트는 그 파일을 고치지 않는다.
- 출력·`--agent` 봉투는 `pkg/output`·`pkg/agent`를 쓴다(새로 복사하지 않는다).
