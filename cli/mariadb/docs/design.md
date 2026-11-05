# mariadb-cli 설계 문서

> **허용 목록(2026-11-04)**: `DELETE`·`DROP`·`TRUNCATE`는 사람이 `~/.config/hive-cli/allow.yaml`의 `mariadb-cli` 목록에 `query DELETE` 등을 넣었을 때만 열린다(`pkg/mariadb.CheckStatementOpen`). 막히면 지금과 같은 `code: "blocked"`(exit 2)에 여는 방법을 적은 메시지. 여러 문장·`EXECUTE`·`PREPARE`·`CALL`·`OUTFILE`·`DUMPFILE`은 열 수 없다. `--json`은 MCP 공통 실행기(`--agent --json`)와 맞추려고 더했다.

## 개요

`cli/mariadb`(바이너리 `mariadb-cli`)는 `pkg/mariadb` 위에 얹은 CLI로, MariaDB에 SQL 한 문장을 보내 결과를 JSON으로 돌려준다. 주 소비자는 하이브 devops 파이프라인의 `mariadb-sql` 노드다 — 노드가 `mariadb-cli`를 exec하고 `--agent` JSON을 읽는다. 사람이 터미널에서 직접 써도 된다.

요구(사람 원문, 하이브 #2af69203): "mariadb sql 은 mcp나 cli 를 만들어야한다. delete drop 금지를 해야하므로 프로그램에서 명령을 차단해야한다."

묶음 계획(하이브 저장소): `/Volumes/Develop/workspace/devtools/hive/docs/design-devops-packages.md` §3.3

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈 | `github.com/hive-ao/go-platform-cli/cli/mariadb` (2026-10-22 `go-mariadb-cli` `a62c2c6`에서 옮김) |
| 설치 바이너리 | `mariadb-cli` — hive-releases Release `mariadb-cli/vX.Y.Z`(공개 garble 빌드). 개발 중에는 `cli/mariadb/build.sh` → `~/.local/bin/mariadb-cli` |
| 언어 | Go 1.25, Cobra |
| 내부 클라이언트 | `github.com/hive-ao/go-platform-cli/pkg/mariadb` — 문장 가드 포함(`go-integrations-sdk` `4b7ffb0`에서 옮김) |
| 구조 참고 | `/Volumes/Develop/workspace/devtools/go-grafana-cli` (`cmd/` · `internal/cli/` · `internal/cli/cliutil` · `internal/config` · `internal/output`) |
| 설정 파일 | `~/.mariadb-cli/config.yaml`(또는 `--config`) — 연결 `default` + `profiles.<이름>`. 읽기만 한다. 파일이 없으면 환경변수·플래그만으로 동작한다 |

## 결정

| 결정 | 이유 |
|---|---|
| MCP가 아니라 CLI | 하이브 CLI 노드가 그대로 exec한다. MCP가 필요하면 `go-mcp-server`가 CLI를 감싸는 기존 길이 있다 |
| 차단은 `pkg/mariadb` 가드가 한다. CLI는 가드를 다시 구현하지 않는다 | 차단 규칙이 한 곳에 있어야 CLI·다른 소비자가 같은 규칙을 쓴다. CLI는 **접속 전에** 가드를 부르는 순서만 책임진다 |
| 차단은 **선두 키워드 허용 목록**이다 — 공백·주석·여는 괄호를 건너뛴 첫 단어가 `SELECT`·`SHOW`·`DESC`·`DESCRIBE`·`EXPLAIN`·`WITH`·`VALUES`·`HELP`·`INSERT`·`UPDATE`가 아니면 거절. `WITH`는 괄호 깊이 0에서 처음 나오는 문장 키워드가 `SELECT`일 때만 통과 | 거부 목록은 `EXECUTE IMMEDIATE CONCAT('DR','OP …')`·`CREATE OR REPLACE TABLE`·`CALL`·`RENAME`·`ALTER`·`REPLACE`·`LOAD`·`HANDLER`로 우회됐다(#8d0c0870). `SET`·`USE`는 실행마다 접속 하나라 남는 효과가 없고 `SET GLOBAL`·`SET PASSWORD`는 서버·계정을 바꿔 뺐다. `ANALYZE`(뒤 문장을 실행)·`CHECK`·`CHECKSUM`·`TABLE`은 노드가 쓸 일이 없어 뺐다 — 필요하면 더한다 |
| 위치와 무관하게 거절하는 토큰(문자열·주석 밖): `DELETE`·`DROP`·`TRUNCATE`·`EXECUTE`·`PREPARE`·`CALL`·`OUTFILE`·`DUMPFILE`. 여러 문장(`;`로 이은 것)·실행 주석(`/*! */`)·닫히지 않은 문자열·주석도 거절 | 요구 "delete drop 금지"에 `TRUNCATE`를 더한 것과 동적 SQL·프로시저·서버 파일 쓰기를 막은 것은 계획자 판단. 계정 권한에서 DROP·DELETE·ALTER·CREATE·EXECUTE를 빼는 이중 방어는 하이브 노드 DB 계정의 몫 |
| 접속 값은 자기 설정 파일(`~/.mariadb-cli/config.yaml`)에서도 읽는다. 모양은 sonar-cli와 같다 — `default` + `profiles.<이름>`, `--profile` > `MARIADB_CLI_PROFILE` > `default` | 원본 CLI는 하이브를 모르고 자기 설정 파일로만 능력을 낸다(하이브 `docs/design-mcp-cli-standard.md` 원칙 1). 래퍼(go-mcp-server mariadb-mcp)가 `config apply`로 이 파일을 쓴다 |
| mariadb-cli는 설정 파일을 쓰지 않는다(`config init`·저장 명령 없음) | 파일을 쓰는 것은 표준 접점(`config apply`)을 구현한 래퍼의 몫이다. 원본에 쓰기 명령을 두면 같은 일을 하는 길이 둘이 된다 |
| 비밀번호는 환경변수나 설정 파일로만 받는다(`--password` 플래그 없음) | 플래그는 `ps`·셸 이력에 남는다. 파일 권한이 그룹·기타에 열려 있으면(`0o077` 비트) 경고를 stderr에 낸다 — 거절하지 않는다 |
| `pkg/mariadb`는 `require … v0.0.0` + `replace … => ../../pkg/mariadb`로 물린다 | 같은 저장소 모듈이라 태그 없이 빌드된다. `use`만으로는 `v0.0.0` go.mod를 원격에서 찾아 실패해 `replace`가 필요하다 |
| 결과 집합을 돌려줄지 `rows_affected`를 돌려줄지는 문장 선두 키워드로 가른다 — `SELECT`·`SHOW`·`DESC`·`EXPLAIN`·`WITH`·`VALUES`·`TABLE`·`HELP`·`ANALYZE`·`CHECK`·`CHECKSUM`이면 결과 집합, 그 밖은 `rows_affected` | 드라이버가 문장 종류를 알려 주지 않는다. 한계는 「알려진 한계」 |

## 명령

```bash
mariadb-cli query --sql "<SQL 한 문장>" [--config F] [--profile P] [--host H] [--port P] [--user U] [--database D] [--timeout 30s] [--agent]
```

접속 값 우선순위: 플래그 > 환경변수 > 설정 파일(고른 프로필) > 기본값.

| 값 | 환경변수 | 플래그 | 설정 파일 키 | 기본 |
|---|---|---|---|---|
| 호스트 | `MARIADB_HOST` | `--host` | `host` | 없음(필수) |
| 포트 | `MARIADB_PORT` | `--port` | `port` | `3306` |
| 사용자 | `MARIADB_USER` | `--user` | `user` | 없음(필수) |
| 비밀번호 | `MARIADB_PASSWORD` | — | `password` | 빈 값 허용 |
| 데이터베이스 | `MARIADB_DATABASE` | `--database` | `database` | 없음(선택) |
| 제한 시간 | — | `--timeout` | `timeout`(초) | `30s` |

설정 파일:

```yaml
default:            # --profile을 안 주면 쓰는 연결
  host: db.example.internal
  port: 3306
  user: reader
  password: "..."   # 파일 권한 0600
  database: app
  timeout: 30
profiles:
  stage:
    host: stage-db.example.internal
    user: reader
```

- 파일이 없으면 오류가 아니다 — 설정 파일 칸은 비고 환경변수·플래그·기본값으로 간다. `--config`로 준 경로가 없으면 오류다.
- `--profile`(또는 `MARIADB_CLI_PROFILE`)로 준 이름이 파일에 없으면 오류다. 프로필 값은 `default`와 섞지 않는다 — 고른 프로필 하나만 쓴다.
- YAML이 깨졌으면 오류다. 모르는 키는 무시한다(다른 CLI들과 같다).

처리 순서: 플래그 파싱 → **`pkg/mariadb` 가드로 문장 검사(거절이면 여기서 끝, 접속하지 않는다)** → 설정 파일 읽기·접속 값 검사 → 접속·실행 → 출력.

## 출력 계약 (`--agent`)

`go-grafana-cli`의 봉투와 같은 모양이다. `--agent`면 항상 JSON이고 stdout에 쓴다.

성공:

```json
{"status":"success","data":{"columns":["id","name"],"rows":[[1,"a"]],"rows_affected":0}}
```

- 결과 집합이 있는 문장(SELECT·SHOW 등)은 `columns`·`rows`를 채운다. 없는 문장(INSERT·UPDATE 등)은 `columns`·`rows`가 빈 배열이고 `rows_affected`를 채운다.

실패:

```json
{"status":"error","error":{"code":"blocked","message":"..."}}
```

| `error.code` | 뜻 | exit |
|---|---|---|
| `blocked` | 가드가 거절(허용 목록 밖 선두 키워드·금지 토큰·여러 문장) | 2 |
| `usage` | 명령행 오류 — `--sql` 누락·빈 값, 모르는 플래그 | 1 |
| `config` | 필수 접속 값(호스트·사용자)이 비었다 | 1 |
| `network` | 접속 실패·타임아웃·인증 실패(접속 확인 단계에서 나므로 같은 코드) | 6 |
| `query` | DB가 문장 실행을 거절(문법 오류·권한 등) | 1 |

`--agent`면 오류 봉투도 stdout에 쓴다(`go-grafana-cli`는 stderr — 노드가 stdout 하나만 읽으면 되게 한 차이다). `--agent`가 없으면 결과를 표로 사람에게 보여 주고, 오류는 stderr에 한 줄로 쓴다(exit 코드는 같다).

## 알려진 한계

- `INSERT … RETURNING`처럼 `RETURNING` 절이 붙은 쓰기 문장은 선두 키워드가 결과 집합 목록에 없어 `rows_affected` 쪽으로 가서 반환 행이 나오지 않는다.
- 인증 실패와 네트워크 실패가 같은 `network` 코드다 — 노드에서 둘을 가르려면 `message`를 본다.
- `INSERT`·`UPDATE`의 `rows_affected`는 실DB에서 재지 않았다(`SET`으로만 확인). 실DB에서 쓰기 문장을 처음 돌릴 때 값을 확인한다.

## 범위 밖

- 하이브 `mariadb-sql` 패키지(노드 정의) — 하이브 저장소의 몫.
- 트랜잭션·여러 문장 실행·파일에서 SQL 읽기.
