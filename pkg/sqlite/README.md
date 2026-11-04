# pkg/sqlite

SQLite 파일 DB 클라이언트. **선두 키워드 허용 목록 밖의 문장, 지우는 키워드(`DELETE`·`DROP`·`REPLACE`·`VACUUM` — 열지 않았으면), 늘 막는 키워드(`ATTACH`·`DETACH`·`load_extension`·`fts3_tokenizer`), 여러 문장을 프로그램에서 차단**한다. 순수 Go 드라이버 [`modernc.org/sqlite`](https://gitlab.com/cznic/sqlite) 기반이라 CGO가 필요 없다(릴리스 빌드는 `CGO_ENABLED=0`). 이 의존성 때문에 `go.mod`는 `go 1.26.0`이다.

```go
import "github.com/hive-ao/go-platform-cli/pkg/sqlite"

st, err := sqlite.Inspect("SELECT id FROM users") // st.ReadOnly·st.ReturnsRows
client, err := sqlite.Open(ctx, sqlite.Config{Path: "app.db", ReadOnly: st.ReadOnly})
defer client.Close()

res, err := client.Query(ctx, "SELECT id, name FROM users WHERE id = ?", 1)
_, err = client.Exec(ctx, "DELETE FROM users") // *sqlite.BlockedError (Config.Open에 DELETE가 없으면)
```

| 심볼 | 설명 |
|---|---|
| `Open(ctx, cfg Config) (*Client, error)` | 파일을 열고 DB인지 확인. 없는 파일은 `*NotFoundError`(만들지 않는다), `Create`면 빈 DB 파일을 만든다. `ReadOnly`면 SQLite `mode=ro`(엔진이 쓰기를 거절), 아니면 `mode=rw` — `rwc`로는 열지 않는다. `_defensive=1`, `busy_timeout`=`Timeout`(0이면 30초) |
| `Close() error` | 정리 |
| `Query(ctx, query, args...) (*QueryResult, error)` | 가드 통과 후 조회. UTF-8 BLOB은 `string`, 그 밖 BLOB은 `X'…'`, `NULL`은 `nil` |
| `Exec(ctx, stmt, args...) (*ExecResult, error)` | 가드 통과 후 실행 (`RowsAffected`·`LastInsertID`) |
| `Inspect(stmt, open...) (*Statement, error)` | 가드 검사 + 문장 분류(`Lead`·`Main`·`ReadOnly`·`ReturnsRows`) |
| `CheckStatement(stmt)` · `CheckStatementOpen(stmt, open...)` | 가드 단독 검사 |
| `Openable` | 열 수 있는 키워드 `DELETE`·`DROP`·`REPLACE`·`VACUUM` |
| `BlockedError{Keyword, Reason}` · `NotFoundError{Path}` · `APIError{Op, Err}` | 가드 거절 · DB 파일 없음 · SQLite 오류 — `errors.As`로 구분 |

`Client`의 `Query`·`Exec`는 `Config.Open`으로 연 키워드만 열고 가드를 늘 다시 부른다 — 가드를 거치지 않는 길은 없다. `Delete*` 메서드는 없다.

## 가드 규칙

- 선두 키워드 허용 목록: 여는 괄호를 건너뛴 첫 단어가 `SELECT`·`VALUES`·`WITH`·`EXPLAIN`·`PRAGMA`·`INSERT`·`UPDATE`·`CREATE`·`ALTER`(또는 연 키워드)가 아니면 거절(`Keyword`에 그 단어). 빈 문장·주석뿐·문자열로 시작도 거절. `BEGIN`·`REINDEX`·`ANALYZE`·`SAVEPOINT` 등은 여기서 걸린다.
- `WITH`: CTE 목록(`[RECURSIVE] 이름 [(열…)] AS [[NOT] MATERIALIZED] (본문) [, …]`) 뒤 본 문장이 `SELECT`·`VALUES`·`INSERT`·`UPDATE`(또는 연 `DELETE`·`REPLACE`)일 때만.
- `EXPLAIN [QUERY PLAN]`: 안의 문장이 같은 규칙을 통과해야 한다(겹친 EXPLAIN은 거절). 실행하지 않으므로 읽기 문장으로 친다.
- `PRAGMA`: 값 설정(`= …`)은 늘 거절. `PRAGMA [스키마.]이름`은 읽기 전용 목록(`user_version`·`journal_mode`·`table_list`·`integrity_check`·`foreign_keys` 등)만, `PRAGMA 이름(인자)`는 `table_info`·`table_xinfo`·`index_list`·`index_info`·`index_xinfo`·`foreign_key_list`·`foreign_key_check`·`integrity_check`·`quick_check`·`table_list`만 — 대부분의 PRAGMA에서 `이름(값)`은 `이름 = 값`과 같은 설정이다. `optimize`·`wal_checkpoint`·`writable_schema` 등은 목록 밖.
- `CREATE`: `[TEMP] TABLE`·`[UNIQUE] INDEX`·`[TEMP] VIEW`만. `CREATE TRIGGER`(나중에 실행될 문장을 숨긴다)·`CREATE VIRTUAL TABLE`은 늘 거절. `ALTER`는 `ALTER TABLE`만(`DROP COLUMN`은 `DROP` 규칙).
- 지우는 키워드(열 수 있다): 단어 `DELETE`·`DROP`·`VACUUM`, 그리고 뒤에 `(`가 오지 않는 `REPLACE`(`REPLACE INTO`·`INSERT/UPDATE OR REPLACE`·`ON CONFLICT REPLACE` — 충돌 행을 지운다). `replace(x, y, z)` 함수는 통과. 위치와 무관(`ON DELETE CASCADE`도 걸린다).
- 늘 막는 단어: `ATTACH`·`DETACH`(다른 DB 파일을 열거나 만든다)·`LOAD_EXTENSION`(네이티브 코드)·`FTS3_TOKENIZER`.
- `'…'` 문자열, `"…"`·`` `…` ``·`[…]` 식별자, `--` 줄 주석(뒤에 공백이 없어도), `/* … */` 주석 안의 단어는 건너뛴다. `deleted_at`·`drop_count`는 통과. SQLite에는 백슬래시 이스케이프가 없다 — `'it\'s'`는 두 번째 따옴표에서 끝난다.
- 끝의 `;` 하나만 허용하고 그 외 다중 문장은 거절한다(트리거 본문의 `;`도 여기서 걸린다). 닫히지 않은 문자열·식별자·주석도 거절.
