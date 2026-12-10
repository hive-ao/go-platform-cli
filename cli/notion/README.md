# notion-cli

Notion 공개 API(`pkg/notion` 클라이언트) 위에 얹은 CLI다. 검색 · 페이지 · 블록 · 데이터베이스 · 댓글 · 사용자를 터미널에서 읽고 쓰고, 타입 명령에 없는 API는 범용 `api` 명령으로 부른다. 사람이 쓰는 모드와 자동화·MCP가 부르는 `--agent`(항상 JSON)를 함께 지원한다.

## 인증

노션에서 **내부 통합(integration)** 을 만들고 그 시크릿을 저장한다. 통합이 볼 페이지·데이터베이스는 노션에서 그 통합에 **공유(연결)** 해야 보인다.

```bash
echo "$TOKEN" | notion-cli auth login --token-stdin   # users/me 로 확인한 뒤 ~/.notion-cli/config.yaml(권한 600)에 저장
notion-cli auth status                                 # 토큰이 통하는지(봇 이름·워크스페이스)
notion-cli auth logout                                 # 설정 파일의 토큰만 지운다
```

설정 파일 없이 쓰려면 `NOTION_CLI_TOKEN`, 설정 전체(같은 YAML)를 환경변수로 주려면 `NOTION_CLI_CONFIG_DATA`(이때 `auth login`·`logout`은 거절). 프로필은 `--profile`·`NOTION_CLI_PROFILE`. 값 우선순위는 플래그 > 환경변수 > 프로필. 예: [config.yaml.example](config.yaml.example).

## 명령

| 명령 | 하는 일 |
|---|---|
| `search [검색어] [--type page\|database] [--sort ascending\|descending]` | 통합에 공유된 페이지·데이터베이스를 제목으로 검색 |
| `page get <id>` · `page property <id> <속성id>` | 페이지(속성 포함) · 속성 하나의 전체 값 |
| `page create (--parent-page <id>\|--parent-database <id>) [--title …] [--properties JSON] [--children JSON]` | 페이지·데이터베이스 행 만들기 |
| `page update <id> [--title …] [--properties JSON]` | 속성 고치기 |
| `page restore <id>` | 보관한 페이지 되살리기 |
| `block get <id>` · `block children <id>` | 블록 · 자식 블록(페이지 본문) |
| `block append <id> (--text 글… \| --children JSON) [--after <블록id>]` | 끝(또는 지정 블록 뒤)에 덧붙이기 |
| `block update <id> (--content JSON \| --text 글 --type 타입)` · `block restore <id>` | 블록 내용 고치기 · 되살리기 |
| `database get <id>` · `database query <id> [--filter JSON] [--sorts JSON]` | 스키마 · 행 질의 |
| `database add-row <id> [--title …] [--properties JSON]` | 행 만들기 |
| `database create --parent-page <id> [--title …] [--properties JSON]` · `database update <id> …` · `database restore <id>` | 데이터베이스 만들기·고치기·되살리기 |
| `comment list <페이지id\|블록id>` · `comment create <글> (--page <id>\|--discussion <id>)` | 댓글 |
| `user list` · `user get <id>` · `user me` | 사용자 · 이 토큰의 봇 |
| `api <경로> [-X METHOD] [-f key=value] [--input 파일\|-]` | 범용 호출 |

목록 명령은 `--limit`(1~100)·`--cursor`로 한 쪽씩, `--all`로 끝까지 받는다. JSON 인자(`--properties`·`--children`·`--filter`·`--content` …)는 값 자체, `@파일`, `-`(표준 입력) 중 하나다. 출력은 `--json`·`--yaml`·`--agent`, 목록의 사람용 출력은 표(OBJECT·ID·TYPE·TITLE·EDITED)다.

```bash
notion-cli search 회의 --type page --limit 5
notion-cli database query <db-id> --filter '{"property":"Status","select":{"equals":"Todo"}}' --all
notion-cli database add-row <db-id> --title "새 일" --properties '{"Status":{"select":{"name":"Todo"}}}'
notion-cli block append <page-id> --text "첫 문단" --text "둘째 문단"
```

## 되돌릴 수 없는 명령은 막혀 있다

`page archive`·`block archive`·`database archive`(휴지통으로 보냄 — `restore`로 되돌릴 수 있지만 삭제 성격)와 HTTP DELETE는 기본으로 막힌다. `database update --properties`는 되돌릴 수 없는 변경 셋을 따로 막는다 — 값이 `null`인 속성(속성과 그 칸의 모든 값이 사라진다)은 `database update --remove-property`, 지금과 다른 형으로 바꾸기(기존 값을 읽지 못하게 될 수 있다)는 `database update --change-type`, `select`·`multi_select`·`status`의 지금 선택지를 `options`에서 빼기는 `database update --remove-option`이 허용 목록에 있어야 한다. null이 아닌 항목이 있으면 먼저 데이터베이스를 한 번 읽어 지금 스키마와 견준다(읽지 못하면 보내지 않는다). `options`는 남길 선택지 전체라서 선택지를 더할 때는 지금 목록을 모두 담아야 한다(빠뜨린 것은 지워지므로 막힌다). 새 속성 더하기·이름 바꾸기·같은 형 유지는 허용 목록 없이 나간다. `block update --content`에 최상위 `archived`·`in_trash`는 넣을 수 없다(`block archive`·`block restore`를 쓴다). 사람이 `~/.config/hive-cli/allow.yaml`에 넣은 것만 열린다(열려도 확인 프롬프트가 있고 `--yes`·`--agent`면 생략).

```yaml
notion-cli:
  - page archive
```

`api`는 GET·HEAD만 그대로 보내고 POST·PUT·PATCH는 `api POST` 같은 항목이 있어야 하며 DELETE는 어떤 설정으로도 열리지 않는다. 검색·데이터베이스 질의는 POST지만 typed 명령이 허용 목록 없이 부른다.

## `--agent` 출력·종료 코드

성공은 `{"status":"success","data":…,"meta":{"total":n,"truncated":bool}}`, 오류는 `{"status":"error","error":{"code":"…","message":"…"}}`(stderr). 목록의 `data`는 `{results:[Notion 객체 그대로], has_more, next_cursor}`다.

| 종료 | code | 뜻 |
|---|---|---|
| 2 | `auth` | 토큰 없음·401·403 |
| 3 | `invalid_argument` | 잘못된 입력·400·422 |
| 4 | `not_found` | 404 (공유되지 않은 페이지도 404로 온다) |
| 5 | `quota` | 429 속도 제한 |
| 6 | `timeout`·`network` | |
| 7 | `not_allowed` | 허용 목록에 없는 명령·DELETE |
| 1 | `error` | 그 밖 |

## 빌드

```bash
./build.sh                       # dist/ 빌드 + ~/.local/bin/notion-cli 설치
cd ../.. && make build vet test  # 저장소 루트 검사
```

테스트는 실계정 없이 httptest 가짜 서버로 돈다.
