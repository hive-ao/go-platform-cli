# 모노레포 뼈대 + mariadb-cli 옮기기

요구(사람 결정 2026-10-22, 그대로): "사내 플랫폼 CLI는 앞으로 이 저장소(…go-platform-cli)에서 모노레포(Go 멀티 모듈)로 개발한다. 새 CLI부터 여기서 만든다."
구조·결정: [docs/design.md](../design.md) — 이 문서는 그 위에서 할 일만 적는다.

## 결정(계획자 판단)

- 첫 CLI는 `mariadb-cli`다. `go-mariadb-cli`(원격 없음, `develop` 커밋 2개, 오늘 만든 것)를 `cli/mariadb`로 옮긴다 — 새로 만든 CLI라 "새 CLI부터 여기서"에 든다. 바이너리 이름 `mariadb-cli`는 그대로라 하이브 `mariadb-sql` 노드는 바뀌지 않는다.
- 옮기는 방법은 파일 복사다(이력은 `go-mariadb-cli`에 남는다 — 커밋 본문에 출처 `a62c2c6`을 적는다). 옛 저장소는 지우지 않는다.
- SDK `pkg/mariadb`는 `go-integrations-sdk`에 그대로 둔다(브랜치 `feat/mariadb-sdk` `4b7ffb0`, 태그 없음).
- `docs/`(설계)는 계획자가 이미 옮겼다 — `cli/mariadb/docs/design.md`. 작업자는 코드·빌드 파일만 옮긴다.

## 작업

출처: `/Volumes/Develop/workspace/devtools/go-mariadb-cli` 커밋 `a62c2c6` — `git -C <출처> archive a62c2c6`로 꺼낸다(워킹트리가 아니라 커밋에서).

1. `cli/mariadb/` ← 출처의 `cmd/`·`internal/`·`go.mod`·`go.sum`·`build.sh`·`README.md`. 출처의 `go.work`·`.gitignore`·`CHANGELOG.md`·`changelog/`·`docs/`는 가져오지 않는다.
2. `cli/mariadb/go.mod` — module을 `github.com/hive-ao/go-platform-cli/cli/mariadb`로, `replace github.com/hive-ao/go-integrations-sdk/pkg/mariadb v0.0.0 => ../../../go-integrations-sdk/pkg/mariadb`를 더한다. Go 소스의 import 경로 `github.com/hive-ao/go-mariadb-cli/…`를 새 모듈 경로로 바꾼다(기계 치환).
3. 루트 `go.work` — `go 1.25.0`, `use ./cli/mariadb`, `replace github.com/hive-ao/go-integrations-sdk/pkg/mariadb v0.0.0 => ../go-integrations-sdk/pkg/mariadb`. `go.work.sum`이 생기면 함께 커밋.
4. 루트 `Makefile` — `CLIS := cli/mariadb`, `build`·`vet`·`test`·`tidy` 순회(`go-integrations-sdk/Makefile`과 같은 모양).
5. 루트 `.gitignore` — `dist/`, 빌드 바이너리.
6. `cli/mariadb/README.md` — 설치 경로를 `cd cli/mariadb && ./build.sh`로, 저장소 이름을 바꾼다.
7. 루트 `CHANGELOG.md`·`changelog/20261022.md` — `hivectl commit --summary`·`--changelog`로.

## 완료 기준

- 저장소 루트에서 `make build vet test` 통과, `gofmt -l cli` 빈 출력.
- `cd cli/mariadb && GOWORK=off go build ./...` 통과(`go.mod`의 replace만으로 빌드된다).
- `cd cli/mariadb && ./build.sh` 뒤 `mariadb-cli query --sql "DROP TABLE t" --agent`가 접속 없이 `{"status":"error","error":{"code":"blocked",…}}`를 내고 exit 2.
- 커밋 `feat: mariadb-cli를 cli/mariadb로 옮김`(develop).

## 남은 것(이 할일 밖)

- `go-mariadb-cli`에서 넘어온 것: INSERT·UPDATE `rows_affected` 실DB 미실측, SDK 태그 뒤 `replace` 정리.
- 사람: 원격 저장소 생성·push, SDK `pkg/mariadb` 태그 — 지금 할 일을 막지 않아 묻지 않는다.

## 진행 상태

- [x] 설계·작업 계획(계획자)
- [ ] 뼈대 + 옮기기 — 할일 #341d7e69 (후속: 하이브 #dcd2d18b·go-mariadb-cli #e740a662 문서 안내)
