# sqlite-cli 설계 문서

## 개요

`cli/sqlite`(바이너리 `sqlite-cli`)는 `pkg/sqlite` 위에 얹은 CLI로, SQLite DB 파일에 SQL 한 문장을 보내 결과를 돌려준다. 표 목록(`tables`)·CREATE 문(`schema`)도 본다. 에이전트가 `sqlite3`를 직접 부르던 것(525회)을 대신하고, MCP(`go-mcp-server`의 `services/sqlite-mcp`, 별도 작업)가 감싼다.

요구(사람 결정 2026-11-04, [docs/tasks/20261104-guard-and-new-clis.md](../../../docs/tasks/20261104-guard-and-new-clis.md)): "3. sqlite-cli·MCP (새로) — `sqlite3` 525회." 기본 막힘: `DROP`·`DELETE`·`TRUNCATE`류·`VACUUM INTO` 덮어쓰기 — mariadb 가드처럼 선두 키워드 허용 목록.

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈 | `github.com/hive-ao/go-platform-cli/cli/sqlite` |
| 설치 바이너리 | `sqlite-cli` — hive-releases Release `sqlite-cli/vX.Y.Z`(공개 garble 빌드, 첫 버전 0.1.0). 개발 중에는 `cli/sqlite/build.sh` → `~/.local/bin/sqlite-cli` |
| 언어 | Go(`go.mod` `go 1.26.0` — `modernc.org/sqlite` v1.60.1이 요구), Cobra |
| 내부 클라이언트 | `github.com/hive-ao/go-platform-cli/pkg/sqlite` — 문장 가드 + `modernc.org/sqlite` v1.60.1(2026-09-29, 순수 Go) |
| 구조 참고 | `cli/mariadb` (`cmd/` · `internal/cli/` · `internal/cli/cliutil` · `internal/cli/query`) |
| 설정 파일 | 없음 — 플래그만. 허용 목록은 공용 `~/.config/hive-cli/allow.yaml` |

## 결정

| 결정 | 이유 |
|---|---|
| 순수 Go 드라이버 `modernc.org/sqlite`(v1.60.1) | 릴리스 빌드가 `CGO_ENABLED=0`·garble이다. `mattn/go-sqlite3`는 CGO가 필요하다. 버전은 2주 넘게 지난 패치 릴리스(2026-09-29). 그 의존성 때문에 `go.mod`는 `go 1.26.0`(다른 CLI는 1.25.0, CI는 1.26.x) |
| 차단은 `pkg/sqlite` 가드가 한다. 클라이언트 `Query`·`Exec`도 같은 가드를 늘 부르고, CLI가 연 키워드는 `Config.Open`으로 넘긴다 | 규칙이 한 곳에 있어야 CLI·MCP·다른 소비자가 같은 규칙을 쓴다. 클라이언트가 연 키워드를 모르면 허용 목록으로 연 `DELETE`를 클라이언트가 다시 막는다 |
| 선두 키워드 허용 목록: `SELECT`·`VALUES`·`WITH`·`EXPLAIN`·`PRAGMA`·`INSERT`·`UPDATE`·`CREATE`·`ALTER` | mariadb 가드와 같은 방식(거부 목록은 우회된다). `BEGIN`·`COMMIT`·`SAVEPOINT`(한 문장 실행이라 의미 없음)·`REINDEX`·`ANALYZE`는 쓸 일이 없어 뺐다 |
| **`CREATE TABLE`·`CREATE INDEX`·`CREATE VIEW`·`ALTER TABLE`은 허용**(mariadb는 막음) | 에이전트가 로컬 파일 DB를 만들어 쓰는 것이 주 용도다(`--create`). 만들기·이름 바꾸기·열 더하기는 데이터를 지우지 않는다. 계정 권한으로 나눌 수 없는 파일 DB라 가드가 유일한 선이다 — 그래서 지우는 쪽만 막는다. `ALTER TABLE … DROP COLUMN`은 `DROP` 규칙에 걸린다 |
| `CREATE TRIGGER`·`CREATE VIRTUAL TABLE`은 늘 거절(허용 목록으로도 못 연다) | 트리거는 나중의 `INSERT`·`UPDATE`에 숨은 `DELETE` 등을 실행해 가드를 우회한다(본문의 `;` 때문에 여러 문장 규칙에도 걸린다). 가상 테이블은 모듈 코드를 실행한다 — 필요하면 더한다 |
| **`REPLACE`는 지우는 키워드**(열 수 있음) — `REPLACE INTO`, `INSERT OR REPLACE`, `UPDATE OR REPLACE`, `ON CONFLICT REPLACE`. 바로 뒤에 `(`가 오는 `replace()` 문자열 함수는 통과 | SQLite의 REPLACE 충돌 해결은 충돌하는 행을 **지우고** 넣는다(삭제 트리거도 돈다). `INSERT … ON CONFLICT DO UPDATE`(upsert)는 지우지 않아 허용 |
| 지우는 키워드(열 수 있음): `DELETE`·`DROP`·`REPLACE`·`VACUUM`. 허용 목록 경로는 `query <키워드>`(mariadb-cli와 같다). `TRUNCATE`는 SQLite에 없다(선두 허용 목록에서 걸린다) | `VACUUM INTO`는 다른 파일을 쓰고, 그냥 `VACUUM`도 지운 데이터가 남은 빈 페이지를 없애 복구를 막는다 — 둘을 나누지 않고 `VACUUM` 하나로 연다 |
| 늘 거절: `ATTACH`·`DETACH`·`load_extension`·`fts3_tokenizer`(단어로 어디서든), 여러 문장, `PRAGMA` 값 설정 | `ATTACH`는 다른 파일을 열거나 **만든다** — `--db` 밖으로 나간다. `load_extension`은 네이티브 코드를 불러온다(드라이버도 확장 로딩을 켜지 않는다) |
| `PRAGMA`는 읽기 전용 목록만 — 맨 이름(`PRAGMA user_version`)과 인자 한 개(`PRAGMA table_info(t)`)를 따로 둔 이름 목록. `=`는 늘 거절 | 대부분의 PRAGMA에서 `이름(값)`은 `이름 = 값`과 같은 설정이라 「괄호면 읽기」로 가를 수 없다(`journal_mode(WAL)`은 파일을 바꾼다). `optimize`·`wal_checkpoint`·`incremental_vacuum`·`shrink_memory`는 맨 이름도 부작용이 있어 뺐다. `SELECT * FROM pragma_table_info('t')`처럼 표 함수로 부르는 PRAGMA는 SQLite가 부작용 없는 것만 허용한다 |
| 읽기 문장(`SELECT`·`VALUES`·`WITH … SELECT/VALUES`·`EXPLAIN`·읽기 PRAGMA)과 `tables`·`schema`는 `mode=ro`로 연다 | 가드가 놓친 쓰기도 엔진이 `SQLITE_READONLY`로 거절한다(이중 방어). 쓰기 문장은 `mode=rw` |
| 없는 DB 파일은 만들지 않는다 — 열기 전에 존재를 확인하고(`not_found`), 열 때도 `mode=rw`/`ro`(`rwc` 아님). `--create`면 빈 파일을 `O_EXCL`로 만든 뒤 같은 방식으로 연다 | 경로 오타로 빈 DB가 생기고 「테이블 없음」으로 헷갈리는 일을 막는다. 거절된 문장은 파일을 만들기 전에 끝난다 |
| `_defensive=1`(SQLITE_DBCONFIG_DEFENSIVE)로 연다 | `writable_schema` 등 스키마를 직접 고쳐 DB를 깨뜨리는 길을 엔진에서 막는다 |
| 결과 집합인지는 가드가 가른다(`Statement.ReturnsRows` — 읽기 문장이거나 `RETURNING` 단어가 있으면) | mariadb-cli의 「`INSERT … RETURNING`은 반환 행이 나오지 않는다」 한계를 없앴다 |
| 오류 코드는 문자열(`blocked`·`not_found`·`query`·`usage`). 허용 목록에 없는 지우는 문장도 `blocked`(exit 2) — `not_allowed`가 아니다 | mariadb-cli와 같은 계약 — MCP·노드가 두 SQL CLI를 같은 방식으로 읽는다. 메시지에 여는 방법(파일·키·값)을 적는다 |
| `--agent` 봉투는 한 줄(`agent.Compact()`), `--json`은 봉투 없이 data만 들여 쓴 JSON | mariadb-cli와 같다. MCP 공통 실행기는 `--agent --json`을 붙인다 |

## 명령

```bash
sqlite-cli query  --db <파일> --sql "<SQL 한 문장>" [--create] [--timeout 30s] [--agent] [--json]
sqlite-cli tables --db <파일> [--timeout 30s] [--agent] [--json]
sqlite-cli schema --db <파일> [--table T] [--timeout 30s] [--agent] [--json]
```

`query` 처리 순서: 플래그 검사 → **`pkg/sqlite` 가드(거절이면 끝 — 파일을 열지도 만들지도 않는다)** → 지우는 키워드면 허용 목록 확인 → 파일 존재 확인(`--create`면 빈 파일 생성) → `mode=ro`(읽기)/`rw`(쓰기)로 열기 → 실행 → 출력.

`tables`·`schema`는 고정된 `SELECT … FROM sqlite_schema`를 읽기 전용으로 실행한다(이것도 가드를 거친다).

## 출력 계약 (`--agent`)

성공:

```json
{"status":"success","data":{"columns":["id","name"],"rows":[[1,"a"]],"rows_affected":0}}
```

- `query`: 결과 집합이 있는 문장은 `columns`·`rows`, 없는 문장은 `columns`·`rows`가 빈 배열이고 `rows_affected`. 값: 정수·실수는 숫자, 텍스트는 문자열, `NULL`은 `null`, UTF-8 BLOB은 문자열, 그 밖 BLOB은 `"X'…'"`(대문자 16진).
- `tables`: `[{"name":…,"type":"table"|"view"}]`(이름순).
- `schema`: `[{"type":…,"name":…,"table":…,"sql":"CREATE …"}]`(테이블 → 뷰 → 인덱스 → 트리거, 같은 종류는 만든 순서).

실패:

```json
{"status":"error","error":{"code":"blocked","message":"..."}}
```

| `error.code` | 뜻 | exit |
|---|---|---|
| `blocked` | 가드가 거절, 또는 지우는 키워드가 허용 목록에 없다 | 2 |
| `not_found` | DB 파일이 없다(만들지 않았다), `schema --table`의 테이블·뷰가 없다 | 4 |
| `query` | SQLite가 거절(문법·없는 테이블·제약·DB가 아닌 파일·읽기 전용에 쓰기·잠금 시간 초과) | 1 |
| `usage` | 명령행 오류(`--db`·`--sql` 누락·빈 값, 모르는 플래그, `--timeout` 0 이하), 깨진 허용 목록 파일 | 1 |

`--agent`면 오류 봉투도 stdout에 쓴다. `--agent`가 없으면 결과는 stdout(표·`N rows affected`·`schema`는 문장마다 `;`), 오류는 stderr 한 줄(exit 코드는 같다).

## 알려진 한계

- 단어 단위로 막으므로 `ON DELETE CASCADE`가 있는 `CREATE TABLE`, 이름이 `replace`·`delete`인 열(따옴표 없이)도 걸린다 — 열 이름은 `"…"`로 감싸고, 외래 키 동작은 `DELETE`를 연 뒤에 만든다.
- `SELECT`가 사용자 함수·가상 테이블로 부작용을 내는 경우는 없다고 본다(확장 로딩 꺼짐, `CREATE VIRTUAL TABLE` 거절). 이미 파일에 있는 트리거는 그대로 돈다 — 트리거가 있는 DB에 쓰기 전에는 `schema`로 확인한다.
- 파라미터 바인딩(`?`)은 CLI에서 받지 않는다 — 값은 SQL 리터럴로 쓴다.

## 범위 밖

- MCP(`go-mcp-server`의 `services/sqlite-mcp`) — 별도 저장소·PR.
- 트랜잭션·여러 문장 실행·파일에서 SQL 읽기·`:memory:` DB·`.dump` 같은 sqlite3 셸 점(dot) 명령.
