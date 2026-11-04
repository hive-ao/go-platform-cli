# 되돌릴 수 없는 명령의 허용 목록, 공통 부품, 새 CLI·MCP

요구(사람 결정 2026-11-04, 그대로):
> 나중에 하지말고 지금해라.
> 그외 추가로 필요한 도구이다. 명령에서 되돌릴수 없는 기능을 제공해서는 안된다. 특히 삭제 기능은 제공하지 않는 다. 이해하나?
> 다만 삭제나 특정 기능을 화이트 리스트로 설정으로 제한하거나 허가하던가 할수있게 제공하면 어떨까한다. 기본은 삭제는 제공하지 않지만 설정으로 허가한다면 열어주는 거다. 이해하나?
> 이건 이미 개발된 것들도 포함되는 거다. 아래는 추가했으면하는 능력이다.
> 1. terraform-cli·MCP (새로) — `terraform`
> 2. docker-cli·MCP (새로) — `docker` 97회.
> 3. sqlite-cli·MCP (새로) — `sqlite3` 525회.
> 4. client-cli·MCP (새로) — `curl` 234회. 이건 http 소켓 등등 네트워크 통신을 모두 지원하는 기능이다.
> 5. mariadb-mcp (새로) — `mysql` 37회.
> 6. github-cli·MCP (확장) — `gh` 162회. 릴리스 만들기·자산 올리기·조회, 시크릿 목록, 읽기 전용 `api`를 더합니다. (github 도 확인할것)

사람 답(2026-11-04):
- MCP도 CLI 허용 목록을 따른다(MCP의 항상-거부 툴을 CLI 호출로 바꾸고, 열지 말지는 CLI가 정한다).
- 기본으로 막는 범위: 삭제·파괴 + 병합·되돌릴 수 없는 아카이브·초기화(reset)·강제 push. terraform apply/destroy, docker rm·prune, HTTP DELETE도. 메시지 보내기·업로드·생성·수정은 그대로 허용.
- terraform·docker는 설치된 바이너리를 감싼다(git-cli처럼 하위 명령 허용 목록 + `--agent` JSON 봉투).
- 순서: 기반 → 확장 → 새 CLI. 단계마다 커밋·보고.

## 결정

### 허용 목록(`pkg/guard`)

- 파일 하나를 모든 CLI·MCP가 함께 읽는다: `~/.config/hive-cli/allow.yaml`(환경변수 `HIVE_CLI_ALLOW_FILE`로 경로만 바꿀 수 있다). 없거나 비면 전부 막힘.
  ```yaml
  # 되돌릴 수 없는 명령 허용 목록. 바이너리 이름 → 명령 경로(루트 제외, 공백으로 이은 cobra 경로).
  github-cli:
    - repo delete
    - pr merge
  ```
- 왜 CLI별 config.yaml이 아닌가: CLI마다 설정 위치·형식이 다르고 mariadb·quality는 설정 파일이 없다. MCP는 CLI를 서브프로세스로 부르므로 같은 파일을 읽으면 저절로 같은 규칙을 따른다.
- 환경변수로 허용 목록 자체를 주지 않는다 — 명령 한 줄 앞에 붙여 우회하기 쉽다.
- 정확히 같은 명령 경로만 허용한다(와일드카드 없음). 플래그 하나만 막을 때는 `<명령 경로> --<플래그>`(예: `pipeline schedule update --unset-var`).
- 막히면 `guard.NotAllowedError` — 메시지에 「무엇이 왜 막혔고, 허용하려면 어느 파일 어느 키에 무엇을 넣는지」를 적는다. 문자열 오류 코드를 쓰는 CLI는 `not_allowed`, 숫자 코드(github·gitlab·dooray)는 기존 거부와 같은 일반 오류(코드 1)로 둔다 — 기존 출력 계약을 바꾸지 않는다.

### 기존 CLI에 적용할 명령(기본 막힘)

| CLI | 명령 | 지금 | 바뀜 |
|---|---|---|---|
| github | `repo delete`·`label delete` | 항상 거부 | 허용 목록에 있으면 실제 삭제(go-github 직접 호출 — SDK는 Delete를 두지 않는다) |
| github | `variable delete` | 확인 프롬프트 뒤 삭제 | 허용 목록에 있어야 함(확인 프롬프트는 그대로) |
| github | `pr merge` | 확인 뒤 병합 | 허용 목록 |
| github | `repo archive` | 아카이브(API로 해제 불가) | 허용 목록 |
| gitlab | `project delete`·`group delete`·`label delete`·`mr delete` | 항상 거부 | 허용 목록에 있으면 실제 삭제(go-gitlab 직접 호출) |
| gitlab | `mr merge`·`time reset-estimate`·`time reset-spend` | 실행 | 허용 목록 |
| gitlab | `project archive` | 실행(unarchive로 되돌림) | 그대로 — 되돌릴 수 있다 |
| dooray | `post delete`·`tag delete` | API에 기능이 없어 거부 | 그대로 |
| gitlab | `pipeline schedule update --unset-var`(스케줄 변수 값까지 지움) | 실행 | 허용 목록(`pipeline schedule update --unset-var`) |
| git | 보호 브랜치 강제 push·`reset --hard`·`clean -f`·`branch -D` | 보호 브랜치에서 거부 | 허용 목록에 있으면 허용 |
| close·cancel·reopen | 되돌릴 수 있음 | 그대로 |

### 공통 부품

- `pkg/output`(독립 모듈): `Tabler`·`Format`·`Write` — 14개 CLI의 `internal/output`이 같은 코드였다. aws만 YAML을 JSON 태그 이름으로 내므로 `output.YAMLViaJSON()` 옵션, mariadb는 `output.WriteHuman`.
- `pkg/agent`(독립 모듈): 성공 봉투 `{status,data,meta}`·`Meta`·JSON 인코딩(`SetEscapeHTML(false)`, 들여쓰기 2칸). 오류 분류·종료 코드는 CLI마다 계약이 달라 CLI에 남긴다.
- `pkg/guard`(독립 모듈): 위 허용 목록.
- 확인: 바꾸기 전 바이너리와 바꾼 뒤 바이너리의 `--help` 전 명령과 출력 대조 스크립트가 같다.

### Dependabot

- 각 모듈에서 `govulncheck`로 실제로 닿는 취약점을 찾고, 고친 버전으로 의존성을 올린다. 올린 뒤 빌드·테스트·출력 대조.

### 새 CLI·MCP

| 이름 | CLI | 하는 일 | 기본 막힘 |
|---|---|---|---|
| terraform | `terraform-cli`(설치된 `terraform` 감쌈) | `version`·`init`·`validate`·`fmt -check`·`plan`·`show`·`state list/show`·`output`·`providers` | `apply`·`destroy`·`import`·`state rm/mv`·`taint`·`force-unlock` |
| docker | `docker-cli`(설치된 `docker` 감쌈) | `ps`·`images`·`inspect`·`logs`·`stats`·`version`·`info`·`network ls`·`volume ls`·`compose ps` | `rm`·`rmi`·`prune`류·`volume rm`·`network rm`·`kill`·`compose down -v` |
| sqlite | `sqlite-cli`(순수 Go 드라이버) | 파일 DB에 SQL 한 문장, 표 목록·스키마 | `DROP`·`DELETE`·`TRUNCATE`류·`VACUUM INTO` 덮어쓰기 — mariadb 가드처럼 선두 키워드 허용 목록 |
| client | `client-cli` | HTTP(S) 요청(GET·HEAD·POST·PUT·PATCH), TCP·UDP·TLS 연결 확인·주고받기, DNS 조회, WebSocket | HTTP `DELETE` |
| mariadb MCP | (기존 `mariadb-cli`) | `query` 툴 | 기존 가드 그대로 |
| github 확장 | `release create/upload/list/view`·`secret list`·`api`(GET만) | | 릴리스 삭제는 넣지 않는다 |

MCP는 `hive-ao/go-mcp-server`의 `services/<이름>-mcp`(별도 저장소·별도 PR).

## 순서

1. 기반: `pkg/output`·`pkg/agent`·`pkg/guard` + 14개 CLI 적용 + 기존 되돌릴 수 없는 명령에 허용 목록 + Dependabot.
2. 확장: github-cli 확장, mariadb-mcp·github-mcp(go-mcp-server), MCP 항상-거부 툴을 CLI 호출로.
3. 새 CLI: sqlite·client.
4. 새 CLI: docker·terraform.
5. 새 MCP: sqlite·client·docker·terraform(go-mcp-server).

## 진행 상태

- [x] 1. 기반 — pkg/output·pkg/agent·pkg/guard, 14개 CLI 적용(출력 불변 확인), github·gitlab·git 되돌릴 수 없는 명령에 허용 목록(github·gitlab 삭제는 허용 시 실제 삭제), 취약 의존성 올림·CI govulncheck(남은 것: x/crypto v0.58.0 모듈 수준 1건 — 정식 수정판 없음). Actions에서만 취약점 DB에 닿는다(이 세션 환경은 vuln.go.dev·OSV 막힘)
- [x] 2. 확장 — github-cli release(list·view·create·upload, --clobber는 허용 목록)·secret list·api(GET만). mariadb-cli: DELETE·DROP·TRUNCATE를 허용 목록(query DELETE 등)으로, --json. go-mcp-server PR #31: CLI에 명령이 있는 항상-거부 툴 11개를 CLI 호출로, github 툴 6개, mariadb-mcp, git-mcp --baseDir 결함 수정, CLI 고정 버전(다음 CLI 릴리스 뒤 병합). CLI에 명령이 없는 MCP 거부 툴 21개는 그대로
- [x] 3. sqlite·client — sqlite-cli(pkg/sqlite 가드: DELETE·DROP·REPLACE·VACUUM은 허용 목록, ATTACH·트리거·PRAGMA 설정은 늘 거절, 없는 DB는 만들지 않음), client-cli(HTTP·TCP·UDP·TLS·DNS·WebSocket, HTTP DELETE는 허용 목록, 인증 헤더 가림)
- [x] 4. docker·terraform — docker-cli(rm·rmi·kill·push·prune류·volume/network rm·compose rm·compose down --volumes는 허용 목록), terraform-cli(apply·destroy·import·state rm/mv/push/replace-provider·taint·force-unlock·workspace delete는 허용 목록, -auto-approve 없음, 민감 값 가림). mariadb 클라이언트 가드가 연 키워드를 다시 막던 결함 수정
- [x] 5. 새 MCP — go-mcp-server PR #31에 sqlite-mcp·client-mcp·docker-mcp(41툴)·terraform-mcp(26툴). docker·terraform은 `--` 뒤 인자 때문에 서비스 안 실행기로 `--agent --json`을 `--` 앞에 둔다. 남은 것: go-platform-cli 다음 릴리스(새 CLI 넷 v0.1.0 포함) 뒤 PR #31 병합, hive-node-packages에 새 MCP 명세(mariadb·sqlite·client·docker·terraform), CLI에 명령이 없는 MCP 거부 툴 21개
