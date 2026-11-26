# mariadb-cli

[`pkg/mariadb`](../../pkg/mariadb) 위에 얹은 CLI다. MariaDB에 SQL 한 문장을 보내 결과를 돌려준다. 주 소비자는 하이브 devops 파이프라인의 `mariadb-sql` 노드이고(`--agent` JSON을 읽는다), 사람이 터미널에서 직접 써도 된다.

**`SELECT`·`SHOW`·`DESC`·`DESCRIBE`·`EXPLAIN`·`WITH … SELECT`·`VALUES`·`HELP`·`INSERT`·`UPDATE`로 시작하는 문장만 받고, `DELETE`·`DROP`·`TRUNCATE`·`EXECUTE`·`PREPARE`·`CALL`·`OUTFILE`·`DUMPFILE`이 들어 있거나 여러 문장이면 DB에 접속하기 전에 거절한다.** 차단 규칙은 `pkg/mariadb` 가드(`mariadb.CheckStatement`)가 정하고, 이 CLI는 가드를 접속보다 먼저 부른다. 배경은 [`docs/design.md`](docs/design.md).

## 설치

이 저장소는 비공개다. 바이너리는 다른 CLI처럼 공개 저장소 [`hive-ao/hive-releases`](https://github.com/hive-ao/hive-releases)의 Release `mariadb-cli/vX.Y.Z`에서 받는다(garble 난독화 빌드, 자산 `mariadb-cli-{darwin,linux}-{arm64,amd64}`). `main`에 병합되면 `.github/workflows/release.yml`이 올린다.

```bash
v=0.1.0; os=$(uname -s | tr A-Z a-z); arch=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
curl -fL -o ~/.local/bin/mariadb-cli "https://github.com/hive-ao/hive-releases/releases/download/mariadb-cli/v$v/mariadb-cli-$os-$arch"
chmod +x ~/.local/bin/mariadb-cli
```

## 빌드 (개발)

저장소 루트 `go.work`가 `pkg/mariadb`를 함께 쓴다(`go.mod`의 `replace … => ../../pkg/mariadb`로 `GOWORK=off`에서도 빌드된다).

```bash
cd cli/mariadb && ./build.sh
```

arm64/amd64 바이너리를 `dist/`에 빌드하고 현재 아키텍처의 것을 `~/.local/bin/mariadb-cli`로 설치한다. `~/.local/bin`이 `PATH`에 없으면 셸 설정에 추가한다.

## 사용

```bash
mariadb-cli query --sql "<SQL 한 문장>" [--config F] [--profile P] [--host H] [--port P] [--user U] [--database D] [--timeout 30s] [--agent] [--json]
```

접속 값 우선순위는 `플래그 > 환경변수 > 설정 파일 > 기본값`이다. 환경변수만 쓰던 사용자는 그대로 동작한다.

`MARIADB_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다. 이 값이 있으면 설정을 파일에 저장하는 명령은 종료 코드 2로 거절한다.

| 값 | 환경변수 | 플래그 | 기본 |
|---|---|---|---|
| 호스트 | `MARIADB_HOST` | `--host` | 없음(필수) |
| 포트 | `MARIADB_PORT` | `--port` | `3306` |
| 사용자 | `MARIADB_USER` | `--user` | 없음(필수) |
| 비밀번호 | `MARIADB_PASSWORD` | — | 빈 값 허용 |
| 데이터베이스 | `MARIADB_DATABASE` | `--database` | 없음(선택) |
| 제한 시간 | — | `--timeout` | `30s` |

설정 파일(`~/.mariadb-cli/config.yaml`, `--config`로 변경)은 읽기만 한다. 키는 `host`·`port`·`user`·`password`·`database`·`timeout`(초)이고 `default`와 `profiles.<이름>`으로 둔다. 프로필은 `--profile` > `MARIADB_CLI_PROFILE` > `default` 순으로 고르며 `default`와 섞지 않는다. 기본 경로에 파일이 없으면 오류가 아니다. `--config`로 준 파일이 없거나 YAML이 깨졌거나 없는 프로필이면 오류다. 파일 권한이 그룹·기타에 열려 있으면 stderr에 경고한다(`chmod 600`). `--timeout`은 명시했을 때만 파일의 `timeout`보다 앞선다.

```yaml
default:
  host: db.example.internal
  user: reader
  password: "..."
  database: app
  timeout: 30
profiles:
  stage:
    host: stage-db.example.internal
    user: reader
```

비밀번호 플래그는 없다 — 플래그는 `ps`·셸 이력에 남는다.

`SELECT`·`SHOW`·`DESC`·`EXPLAIN`·`WITH` 등으로 시작하는 문장은 결과 집합(`columns`·`rows`)을, 그 밖의 문장(`INSERT`·`UPDATE`·`SET` 등)은 `rows_affected`를 돌려준다.

```bash
export MARIADB_HOST=127.0.0.1 MARIADB_USER=app MARIADB_PASSWORD=...
mariadb-cli query --sql "SELECT id, name FROM users LIMIT 2"
mariadb-cli query --sql "UPDATE users SET name = 'b' WHERE id = 1" --agent
```

### 지우는 문장·스키마 변경 — 허용 목록

`DELETE`·`DROP`·`TRUNCATE`·`ALTER`는 기본으로 막힌다(`code: "blocked"`, exit 2). 사람이 `~/.config/hive-cli/allow.yaml`에 넣은 키워드만 열린다:

```yaml
mariadb-cli:
  - query DELETE
  - query ALTER
```

`ALTER`는 선두 키워드만 연다 — `ALTER TABLE t DROP INDEX u`처럼 안에 `DROP`이 있으면 `query DROP`도 열어야 한다. 열려도 다른 규칙(여러 문장, `EXECUTE`·`PREPARE`·`CALL`·`OUTFILE`·`DUMPFILE`)은 그대로 막힌다. ALTER를 여러 개 적용할 때는 한 문장씩 나눠 보낸다. 에이전트는 이 파일을 고치지 않는다.

## AI 에이전트 모드 (`--agent`)

결과와 오류를 항상 JSON 한 줄로 **stdout**에 쓴다.

```json
{"status":"success","data":{"columns":["id","name"],"rows":[[1,"a"]],"rows_affected":0}}
{"status":"error","error":{"code":"blocked","message":"mariadb: 차단된 문장: DELETE 문장은 허용되지 않습니다"}}
```

| `error.code` | 뜻 | exit |
|---|---|---|
| `blocked` | 가드가 거절(허용 목록 밖 선두 키워드·금지 토큰·여러 문장 등) — 접속하지 않는다 | 2 |
| `config` | 필수 접속 값(호스트·사용자)이 비었거나 포트·timeout이 잘못됐다 | 1 |
| `network` | 접속 실패(인증 실패 포함)·타임아웃 | 6 |
| `query` | DB가 문장 실행을 거절(문법 오류·권한 등) | 1 |
| `usage` | 명령행 오류(`--sql` 누락·빈 값, 모르는 플래그) | 1 |

`--agent`가 없으면 결과는 표로, 오류는 stderr에 한 줄로 쓴다(exit 코드는 같다).

## 개발

```bash
go build ./... && go vet ./... && gofmt -l . && go test ./...
```
