# go-platform-cli

사내 플랫폼 CLI 모노레포. CLI 하나가 `cli/<이름>/`의 Go 모듈 하나다. 구조와 규칙은 [docs/design.md](docs/design.md).

## CLI

| CLI | 바이너리 | 하는 일 |
|---|---|---|
| [cli/mariadb](cli/mariadb) | `mariadb-cli` | MariaDB에 SQL 한 문장 — DELETE·DROP·TRUNCATE 차단 |

## 개발

- 형제 디렉터리에 `go-integrations-sdk`가 있어야 한다(`../go-integrations-sdk`).
- 루트에서 `make build vet test`. CLI 설치는 `cd cli/<이름> && ./build.sh`.
