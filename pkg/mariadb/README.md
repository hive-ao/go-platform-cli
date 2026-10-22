# pkg/mariadb

MariaDB 접속·질의 클라이언트. **선두 키워드 허용 목록 밖의 문장, `DELETE`·`DROP`·`TRUNCATE` 등 금지 토큰, 다중 문장을 프로그램에서 차단**한다. [`go-sql-driver/mysql`](https://github.com/go-sql-driver/mysql) 기반.

이 패키지는 `Host:Port`에 직접 접속한다 — 터널·bastion 코드는 없다. 접속 경로가 필요하면 호출자가 미리 뚫어 접속 가능한 주소를 넘긴다.

```go
import "github.com/hive-ao/go-platform-cli/pkg/mariadb"

client, err := mariadb.NewClient(mariadb.Config{
    Host: "localhost", User: "app", Password: pw, Database: "shop",
})
defer client.Close()

res, err := client.Query(ctx, "SELECT id, name FROM users WHERE id = ?", 1)
// res.Columns, res.Rows

_, err = client.Exec(ctx, "DELETE FROM users") // *mariadb.BlockedError
```

| 심볼 | 설명 |
|---|---|
| `NewClient(cfg Config) (*Client, error)` | 설정 검증 + 풀 생성(접속은 지연). `Port` 0이면 3306, `TimeoutSeconds` 0이면 30 |
| `Close() error` · `Ping(ctx) error` | 정리 · 접속 확인 |
| `Query(ctx, query, args...) (*QueryResult, error)` | 가드 통과 후 조회. `[]byte`는 `string`, `NULL`은 `nil` |
| `Exec(ctx, stmt, args...) (*ExecResult, error)` | 가드 통과 후 실행 (`RowsAffected`·`LastInsertID`) |
| `CheckStatement(stmt) error` | 가드 단독 검사 |
| `BlockedError{Keyword, Reason}` | 가드 거절 — `errors.As`로 구분 |
| `APIError{Op, Err}` | 서버·드라이버 오류 |

## 가드 규칙

- 선두 키워드 허용 목록: 공백·주석·여는 괄호 `(`를 건너뛴 첫 단어가 `SELECT`·`SHOW`·`DESC`·`DESCRIBE`·`EXPLAIN`·`WITH`·`VALUES`·`HELP`·`INSERT`·`UPDATE`가 아니면 거절한다(`Keyword`에 그 단어). 선두 단어가 없으면(빈 문장·주석뿐·문자열로 시작) 거절한다. `CREATE`·`ALTER`·`RENAME`·`REPLACE`·`LOAD`·`HANDLER`·`SET`·`USE` 등은 여기서 걸린다.
- `WITH`는 CTE 목록(`[RECURSIVE] 이름 [(열…)] AS (본문) [, …]`) 뒤, 같은 괄호 깊이에서 나오는 본 문장이 `SELECT`일 때만 통과한다. 형식을 해석할 수 없으면 `Keyword` `WITH`로 거절한다.
- 토큰 단위로 `DELETE`·`DROP`·`TRUNCATE`·`EXECUTE`·`PREPARE`·`CALL`·`OUTFILE`·`DUMPFILE`을 찾아 위치와 무관하게 거절한다(대소문자 무관) — 동적 SQL·프로시저는 무엇을 실행할지 보이지 않고, `INTO OUTFILE`은 서버에 파일을 쓴다. `deleted_at`·`drop_count`는 통과한다.
- `'…'`·`"…"` 문자열, `` `…` `` 식별자, `-- `·`#` 줄 주석, `/* … */` 주석 안의 단어는 건너뛴다. `DR/**/OP`는 토큰이 갈려 통과, `/*x*/DROP`은 거절.
- MariaDB 실행 주석 `/*! … */`·`/*M! … */`는 안을 서버가 실행하므로 문장째 거절한다.
- 끝의 `;` 하나만 허용하고 그 외 다중 문장은 거절한다. 닫히지 않은 문자열·주석도 거절한다. DSN `multiStatements`는 켜지 않는다.
