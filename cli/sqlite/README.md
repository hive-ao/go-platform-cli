# sqlite-cli

[`pkg/sqlite`](../../pkg/sqlite) 위에 얹은 CLI다. SQLite DB 파일에 SQL 한 문장을 보내 결과를 돌려주고, 표 목록·CREATE 문을 본다. 주 소비자는 AI 에이전트(`sqlite3` 직접 호출 525회를 대신한다)와 MCP(`--agent --json`을 붙여 부른다)이고, 사람이 터미널에서 직접 써도 된다.

**`SELECT`·`VALUES`·`WITH`·`EXPLAIN`·읽기 전용 `PRAGMA`·`INSERT`·`UPDATE`·`CREATE TABLE/INDEX/VIEW`·`ALTER TABLE`로 시작하는 문장만 받는다. `DELETE`·`DROP`·`REPLACE`·`VACUUM`은 허용 목록으로만 열리고, `ATTACH`·`DETACH`·`load_extension`·`CREATE TRIGGER`·`PRAGMA` 값 설정·여러 문장은 늘 거절한다.** 거절은 DB 파일을 열기 전에 한다. 순수 Go 드라이버(`modernc.org/sqlite`)라 CGO·`sqlite3` 설치가 필요 없다. 배경은 [`docs/design.md`](docs/design.md).

## 설치

이 저장소는 비공개다. 바이너리는 다른 CLI처럼 공개 저장소 [`hive-ao/hive-releases`](https://github.com/hive-ao/hive-releases)의 Release `sqlite-cli/vX.Y.Z`에서 받는다(garble 난독화 빌드, 자산 `sqlite-cli-{darwin,linux}-{arm64,amd64}`). `main`에 병합되면 `.github/workflows/release.yml`이 올린다.

```bash
v=0.1.0; os=$(uname -s | tr A-Z a-z); arch=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
curl -fL -o ~/.local/bin/sqlite-cli "https://github.com/hive-ao/hive-releases/releases/download/sqlite-cli/v$v/sqlite-cli-$os-$arch"
chmod +x ~/.local/bin/sqlite-cli
```

## 빌드 (개발)

저장소 루트 `go.work`가 `pkg/sqlite` 등을 함께 쓴다(`go.mod`의 `replace … => ../../pkg/<이름>`으로 `GOWORK=off`에서도 빌드된다).

```bash
cd cli/sqlite && ./build.sh
```

arm64/amd64 바이너리를 `dist/`에 빌드하고 현재 아키텍처의 것을 `~/.local/bin/sqlite-cli`로 설치한다.

## 사용

```bash
sqlite-cli query  --db <파일> --sql "<SQL 한 문장>" [--create] [--timeout 30s] [--agent] [--json]
sqlite-cli tables --db <파일> [--timeout 30s] [--agent] [--json]
sqlite-cli schema --db <파일> [--table T] [--timeout 30s] [--agent] [--json]
```

| 명령 | 하는 일 | 여는 방식 |
|---|---|---|
| `query` | SQL 한 문장. 읽기 문장은 `columns`·`rows`, 쓰기 문장은 `rows_affected`(`RETURNING`이 있으면 반환 행) | 읽기 문장은 읽기 전용(`mode=ro`), 쓰기 문장은 `mode=rw` |
| `tables` | 테이블·뷰 이름과 종류(`sqlite_` 내부 테이블 제외) | 읽기 전용 |
| `schema` | 저장된 CREATE 문(테이블·뷰·인덱스·트리거). `--table`이면 그 테이블·뷰와 딸린 것만(대소문자 무관), 없으면 `not_found` | 읽기 전용 |

- **없는 DB 파일은 만들지 않는다** — `not_found`(exit 4). 새 빈 DB를 만들려면 `query --create`. 거절된 문장은 `--create`여도 파일을 만들지 않는다.
- `--timeout`은 열기·실행 제한 시간이고, 다른 프로세스가 DB를 잠근 동안 기다리는 시간(busy timeout)이기도 하다.
- 사람용 출력: 결과 집합은 표(`NULL`은 `NULL`), 쓰기는 `N rows affected`, `schema`는 `sqlite3 .schema`처럼 문장마다 `;`. `--json`은 봉투 없이 data만 들여 쓴 JSON.

```bash
sqlite-cli query --db app.db --create --sql "CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT)"
sqlite-cli query --db app.db --sql "INSERT INTO notes (body) VALUES ('a') RETURNING id"
sqlite-cli query --db app.db --sql "SELECT * FROM notes" --agent
sqlite-cli query --db app.db --sql "PRAGMA table_info(notes)"
```

### 지우는 문장 — 허용 목록

`DELETE`·`DROP`·`REPLACE`(`REPLACE INTO`·`INSERT/UPDATE OR REPLACE`·`ON CONFLICT REPLACE`)·`VACUUM`(`VACUUM INTO` 포함)은 기본으로 막힌다(`code: "blocked"`, exit 2). 사람이 `~/.config/hive-cli/allow.yaml`(`HIVE_CLI_ALLOW_FILE`로 경로만 바꿈)에 넣은 키워드만 열린다:

```yaml
sqlite-cli:
  - query DELETE
```

열려도 다른 규칙(여러 문장, `ATTACH`·`DETACH`·`load_extension`, `CREATE TRIGGER`, `PRAGMA` 값 설정)은 그대로 막힌다. 에이전트는 이 파일을 고치지 않는다.

## AI 에이전트 모드 (`--agent`)

결과와 오류를 항상 JSON 한 줄로 **stdout**에 쓴다(mariadb-cli와 같은 모양).

```json
{"status":"success","data":{"columns":["id","body"],"rows":[[1,"a"]],"rows_affected":0}}
{"status":"success","data":[{"name":"notes","type":"table"}]}
{"status":"error","error":{"code":"blocked","message":"sqlite: 차단된 문장: ATTACH는 다른 DB 파일을 열거나 만들어 허용되지 않습니다"}}
```

| `error.code` | 뜻 | exit |
|---|---|---|
| `blocked` | 가드가 거절(허용 목록 밖 선두 키워드·늘 막는 키워드·여러 문장 등), 또는 지우는 키워드가 허용 목록에 없다(메시지에 여는 방법) — 파일을 열지 않는다 | 2 |
| `not_found` | DB 파일이 없다(만들지 않았다), `schema --table`의 테이블이 없다 | 4 |
| `query` | SQLite가 거절(문법 오류·없는 테이블·제약 위반·DB가 아닌 파일·잠금 시간 초과 등) | 1 |
| `usage` | 명령행 오류(`--db`·`--sql` 누락·빈 값, 모르는 플래그, `--timeout` 0 이하), 깨진 허용 목록 파일 | 1 |

`--agent`가 없으면 결과는 stdout, 오류는 stderr에 한 줄로 쓴다(exit 코드는 같다).

## 개발

```bash
go build ./... && go vet ./... && gofmt -l . && go test ./...
```
