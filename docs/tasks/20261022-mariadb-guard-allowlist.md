# mariadb 가드 — 거부 목록을 선두 키워드 허용 목록으로

할일: #8d0c0870 (선행 #92687deb 완료)
요구(사람 원문, 하이브 #2af69203): "mariadb sql 은 mcp나 cli 를 만들어야한다. delete drop 금지를 해야하므로 프로그램에서 명령을 차단해야한다."
문제(작업자 4ca87722 실측, #92687deb 스레드): `pkg/mariadb/guard.go`는 `DELETE`·`DROP`·`TRUNCATE` 거부 목록이라 아래가 가드를 지나 접속 단계(`network`)까지 간다.
- `EXECUTE IMMEDIATE CONCAT('DR','OP TABLE t')` — 문자열을 이어 붙여 DROP을 실행한다
- `CREATE OR REPLACE TABLE t (id INT)` — 기존 테이블을 지우고 다시 만든다
- `CALL purge_all()` — 프로시저 안의 DELETE·DROP은 보이지 않는다
- 같은 성격: `RENAME`·`ALTER`·`REPLACE`·`LOAD`·`HANDLER`

규칙의 정본은 [cli/mariadb/docs/design.md](../../cli/mariadb/docs/design.md) 「결정」이다 — 이 문서는 할 일만 적는다.

## 결정

- (하이브 계획자 판단, 작업자 추천 채택) 선두 키워드 **허용 목록**으로 바꾼다. 기존 `DELETE`·`DROP`·`TRUNCATE` 토큰 거절, 여러 문장 거절, 실행 주석·닫히지 않은 문자열·주석 거절은 그대로 둔다.
- (하이브 계획자 판단) `EXECUTE`·`PREPARE`·`CALL`은 문자열·주석 밖 토큰으로 나오면 위치와 무관하게 거절한다.
- (이 경로 계획자 판단) 허용 목록: `SELECT`·`SHOW`·`DESC`·`DESCRIBE`·`EXPLAIN`·`WITH`·`VALUES`·`HELP`·`INSERT`·`UPDATE`.
  - `SET`·`USE`는 넣지 않는다 — 실행마다 접속 하나·문장 하나라 세션 값을 바꿔도 남지 않고, `SET GLOBAL`·`SET PASSWORD`는 서버·계정을 바꾼다.
  - `ANALYZE`(뒤 문장을 실제로 실행한다)·`CHECK`·`CHECKSUM`·`TABLE`도 넣지 않는다 — 노드가 쓸 일이 없는 것은 막아 두는 쪽이 허용 목록의 뜻이다. 필요해지면 목록에 더한다.
- (이 경로 계획자 판단) 선두 키워드는 공백·주석·여는 괄호 `(`를 건너뛴 첫 단어다(`(SELECT …) UNION (SELECT …)`가 통과하게).
- (이 경로 계획자 판단) `WITH`는 CTE 목록 뒤 **괄호 깊이 0에서 처음 나오는 문장 키워드**가 `SELECT`일 때만 통과한다(`WITH … UPDATE`·`WITH … INSERT` 등은 거절). CTE 본문(괄호 안)은 기존 토큰 검사만 받는다.
- (이 경로 계획자 판단) `OUTFILE`·`DUMPFILE` 토큰도 위치와 무관하게 거절한다 — `SELECT … INTO OUTFILE`은 DB 서버에 파일을 쓴다.
- 거절은 지금처럼 `*BlockedError`(CLI `code=blocked`, exit 2). 목록 밖 선두 키워드면 `Keyword`에 그 단어(대문자)를 담는다. 선두 단어가 없으면(빈 문장·주석뿐) 거절한다.

## 소유 파일

- `pkg/mariadb/guard.go`, `pkg/mariadb/guard_test.go` — 규칙과 테스트
- `pkg/mariadb/README.md`, `pkg/mariadb/doc.go`·`error.go`의 주석 중 차단 규칙을 설명하는 줄 — 새 규칙에 맞춘다
- `cli/mariadb/` 안에서 차단 규칙을 문구로 적은 곳(`root.go` Long 등)이 있으면 같이 맞춘다
- 설계 문서(`cli/mariadb/docs/design.md`)는 계획자가 이미 고쳤다 — 건드리지 않는다

## 완료 기준

- 위 세 우회 문장과 `RENAME`·`ALTER`·`REPLACE`·`LOAD`·`HANDLER`로 시작하는 문장, `SET`·`USE`, `WITH … UPDATE`, `SELECT … INTO OUTFILE`이 `*BlockedError`로 거절되는 것이 `pkg/mariadb` 테스트로 보인다.
- 허용 목록의 각 키워드로 시작하는 문장, `WITH … SELECT`, 괄호로 시작하는 SELECT, 기존 통과 사례(`deleted_at` 같은 식별자, 문자열 안의 `DROP`)가 통과한다.
- CLI에서 거절 문장이 `code=blocked`·exit 2로 끝나고 접속하지 않는 것이 `cli/mariadb` 테스트로 보인다(기존 테스트가 있으면 사례만 더한다).
- 루트에서 `make build vet test` 통과.
