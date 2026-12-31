# google-cli

구글 REST API — **지메일·챗·캘린더·드라이브·킵·문서·스프레드시트·프레젠테이션·할일·연락처·설문지·미트·서치콘솔·광고(조회만)** — 를 터미널에서 다루는 CLI(`google-cli`)다. API 클라이언트는 이 저장소의 `pkg/google`(표준 라이브러리만 쓰는 독립 모듈)이고 CLI가 그 위에 얹혀 있다. 사람이 쓰는 모드와, n8n·Claude Code·MCP 서버가 호출하는 AI 에이전트 모드(`--agent`: 항상 JSON 봉투, 프롬프트 없음)를 함께 지원한다.

**되돌릴 수 없는 명령은 기본으로 막혀 있다** — 메일·챗 보내기, 삭제, 휴지통 비우기, 링크·도메인 공유, 참석자 알림이 나가는 일정 변경. [허용 목록](#되돌릴-수-없는-명령)에 사람이 적어야 열린다.

## 빌드 및 설치

```bash
./build.sh        # dist/에 darwin arm64·amd64 빌드, 현재 아키텍처를 ~/.local/bin/google-cli에 설치
```

저장소 루트에서 `make build vet test`로 전체 검사를 한다.

## 로그인 방식

**키·클라이언트 ID 없이 로그인한다.** 내 OAuth 클라이언트가 설정돼 있지 않으면 `auth login`이 하이브 클라우드(`https://hive.autocastify.com`)를 거쳐 구글 동의를 받는다(아래 「하이브 로그인」). 자기 구글 클라우드 프로젝트의 클라이언트를 쓰고 싶으면(keep을 쓰거나 직접 관리할 때) 다음을 한 번 한다.

## OAuth 클라이언트 준비 (선택, 사람이 한 번)

1. [Google Cloud Console](https://console.cloud.google.com/)에서 프로젝트를 만들고 쓸 API(Gmail·Google Chat·Google Calendar·Google Drive·Google Keep·Google Docs·Google Sheets·Google Slides·Google Tasks·People·Google Forms·Google Meet·Google Search Console API 가운데)를 켠다.
2. **OAuth 동의 화면**을 구성한다. 사용자 유형이 외부이고 게시 상태가 "테스트"면 로그인할 계정을 **테스트 사용자**에 넣어야 한다(테스트 상태의 리프레시 토큰은 7일 뒤 만료된다 — 오래 쓰려면 게시하거나 워크스페이스 조직 내부용으로 만든다).
3. **사용자 인증 정보 → OAuth 클라이언트 ID → 애플리케이션 유형 "데스크톱 앱"**을 만든다.
4. `client_id`·`client_secret`을 설정에 넣는다(아래 「설정」). 콘솔에서 받은 JSON 파일을 `~/.google-cli/client_secret.json`(권한 `600`)에 두어도 된다.

`client_secret`·리프레시 토큰은 비밀 값이다. 저장소·문서·로그에 넣지 않는다. 하이브에서는 키 저장소에 등록하고 설정 화면의 「저장된 키에서」로 넣는다.

### 하이브 로그인

- PC에는 클라이언트 ID·비밀이 없다. 브라우저 동의 뒤 토큰을 클라우드에서 한 번 받아 PC에 두고, 갱신은 클라우드의 `refresh`로만 한다(서버는 토큰을 저장하지 않는다). 메일·파일 내용은 PC가 구글과 직접 주고받는다.
- 고르는 순서: 사용자 클라이언트(`client_id` → `client_secret_file`) → 하이브 로그인. 사용자 클라이언트가 있어도 하이브 로그인을 쓰려면 `auth login --builtin-client` 또는 `default.builtin_client: true`.
- 토큰은 발급한 길로만 갱신한다. 토큰 파일에 `builtin_client`(= 하이브 로그인)가 남고, 설정으로 옮길 때는 `auth export`의 `builtin_client`를 함께 넣는다. `builtin_client` 없이 준 `refresh_token`은 클라우드로 보내지 않는다.
- **고른 서비스 권한만 받는다.** 고르지 않으면 `calendar:write`이고 `--services`나 `scopes`로 더한다. 서비스를 더해 다시 로그인해도 받은 권한은 남는다. 허락하지 않은 범위는 `auth login`·`auth status`의 `missingScopes`로 답한다. keep은 이 길에 없다(워크스페이스 관리자 전용).
- 같은 프로필을 여러 프로세스가 동시에 불러도 토큰 파일을 잠그고 갱신은 한 번 한다. 클라우드 장애(`network`)·한도(`quota`)는 토큰을 지우지 않는다 — 나중에 다시 부른다. 취소·만료(`invalid_grant`)는 `auth`(다시 로그인)다.

## 로그인

```bash
google-cli auth login                                  # 브라우저가 열린다 (루프백 리디렉트 + PKCE)
google-cli auth login --no-browser                     # 동의 URL만 출력
google-cli auth login --services gmail:readonly,drive  # 이번에 동의할 서비스·수준을 고른다
google-cli auth status                                 # 네트워크 없이 클라이언트·토큰 유무만 본다
google-cli auth status --verify                        # 액세스 토큰을 실제로 받아 본다 (동의한 범위와 무관)
google-cli auth login --builtin-client                 # 내 클라이언트가 있어도 하이브 로그인으로 (기본은 캘린더)
google-cli auth export --agent                         # 지금 쓰는 리프레시 토큰을 JSON으로 (비밀 출력)
google-cli auth builtin --agent                        # 하이브 로그인 준비 여부·켜진 서비스 (설정을 읽지 않는다)
google-cli auth logout                                 # 이 프로필의 로컬 토큰 파일만 지운다
```

- 로그인은 `http://127.0.0.1:<임의 포트>`로 코드를 받아 **리프레시 토큰**을 `~/.google-cli/token.json`(권한 `600`)에 저장한다. 이후 명령은 액세스 토큰을 자동 갱신한다.
- **동의 범위는 서비스별로 고른다.** `--services 서비스[:수준]`(쉼표) 또는 설정의 `default.scopes`. 수준은 `readonly`·`write`(기본)이고, gmail은 `compose`(초안·보내기만)·`modify`, drive는 `file`(이 앱이 만든 파일만)이 더 있다. 범위를 바꾸려면 다시 로그인한다.
- **서비스 이름** — `gmail` `chat` `calendar` `drive` `keep` `docs` `sheets` `slides` `tasks` `contacts` `forms` `meet` `searchconsole` `ads`(하이브 클라우드의 범위 표와 같다. `ads`는 수준이 `readonly` 하나라 적지 않아도 `readonly`다). 아무것도 고르지 않으면 내 클라이언트는 `gmail`·`chat`·`calendar`·`drive`·`keep`을, 하이브 로그인은 `calendar`를 받는다. 나머지는 `--services`로 고른다.
- **동의하지 않은 서비스를 부르면** `forbidden`(종료 코드 7) 오류에 `auth login --services <서비스>` 안내가 붙는다.
- **계정이 여럿이면** `--profile <이름>`(`GOOGLE_CLI_PROFILE`)으로 나눈다(토큰 `token-<이름>.json`).
- **설정을 `GOOGLE_CLI_CONFIG_DATA`로 받는 중이면** 토큰을 파일에 쓰지 않는다. `auth login --print-refresh-token`으로 받은 리프레시 토큰을 키 저장소에 넣고 `refresh_token`(`GOOGLE_CLI_REFRESH_TOKEN`)으로 준다.
- `auth status`의 `tokenSource`는 `config`·`file`·`none`, `clientSource`는 `config`·`file:<경로>`·`builtin`·빈 값이다.
- `auth export`는 `refresh_token`·`fingerprint`·`builtin_client`를 낸다(없으면 `auth` 오류).
- `auth builtin`은 `builtinClientReady`·`readyServices`와, 준비가 안 됐으면 `notReadyReason`(`preparing` 아직 열리지 않음 · `unreachable` 클라우드에 닿지 않음)을 낸다. `auth status`의 `builtinClientReady`는 이 빌드에 하이브 로그인이 있다는 뜻이다(네트워크 없이 답하므로 항상 `true`).
- **설정에 토큰이 있는 프로필에서 다시 로그인하면** 새 토큰(토큰 파일)이 설정 값보다 먼저 쓰인다. `auth status`의 `refreshTokenRotated`가 `true`이고 `auth export`가 새 값을 낸다. 설정의 `refresh_token`을 다른 값으로 바꾸면 다시 설정이 이긴다.
- 토큰이 없거나 철회되면 모든 명령이 `auth` 오류(종료 코드 2)를 낸다.

### 다른 기기의 브라우저에서 로그인 (`--return-to`)

`auth login`을 실행한 PC가 아닌 곳(폰 등)에서 동의를 끝낼 때 부른 프로그램이 쓴다.

```bash
google-cli auth login --return-to https://example.com/oauth/return --timeout 10m
```

- 하이브 로그인에서만 된다 — 내 OAuth 클라이언트가 설정돼 있으면 `--builtin-client`를 함께 준다(아니면 입력 오류). 주소는 계정 정보와 조각(`#`)이 없는 `https`여야 한다. 쿼리는 그대로 보낸다.
- 브라우저를 열지 않고 stderr에 JSON 한 줄을 쓴다: `{"web_login":{"login_id":"…","login_url":"https://…","callback":"http://127.0.0.1:<포트>/callback"}}`. 부른 프로그램은 `login_url`을 사용자의 브라우저에서 열고, 동의 뒤 돌아올 주소가 받은 `login_id`·`ticket`(거부면 `error`)을 `callback`의 쿼리로 넘긴다.
- 클라우드가 이 길을 받지 않으면 `{"web_login":{"error":"unsupported"}}` 한 줄을 쓰고 종료 코드 3으로 끝난다.
- `auth builtin`의 `webReturn: true`는 이 실행 파일이 `--return-to`를 안다는 뜻이다(클라우드 상태가 아니다).

### 프로필마다 클라이언트·토큰

`profiles.<이름>`에 `client_id`·`client_secret`·`client_secret_file`·`refresh_token`·`builtin_client`·`scopes`를 둔다. 파일 설정과 `GOOGLE_CLI_CONFIG_DATA`에서 같고, 이름은 적힌 그대로 비교한다. `timeout`·`output`·`agent`는 프로필에 두지 않는다. `config show --profile <이름>`은 합쳐진 값을 보여 준다.

```yaml
profiles:
  work:                        # 내 클라이언트
    client_id: "..."
    client_secret: "..."
    refresh_token: "..."
  personal:                    # 하이브 로그인
    builtin_client: true
    refresh_token: "..."
```

- **프로필 `default`** 의 값은 `default` 구획이다. `profiles.default`가 있으면 그 항목이 먼저다.
- **클라이언트** — 항목에 클라이언트 칸(`client_id`·`client_secret_file`·`builtin_client: true`)이 하나라도 있으면 `default`의 클라이언트를 쓰지 않고 항목의 것만 쓴다. 없으면 `default`의 클라이언트를 같이 쓴다.
- **토큰은 물려받지 않는다.** 예외 하나: `default.profile`에 적힌 이름은 `profiles`에 항목이 없으면 `default` 구획의 토큰을 쓴다.
- **덮는 순서** — 플래그 > 환경 변수 > 고른 프로필 항목 > `default` 구획.
- **없는 프로필** — `profiles` 구획이 있는데 고른 이름이 항목·`default`·`default.profile`·토큰 파일·환경 변수 토큰 어디에도 없으면 API 명령과 `auth export`가 입력 오류로 끝나고 요청을 보내지 않는다. `auth login --profile <새 이름>`은 된다. `profiles` 구획이 없는 설정은 지금처럼 「로그인되어 있지 않습니다」다.
- 준비 여부는 `google-cli auth builtin`(설정을 읽지 않는다), 프로필별 상태는 `auth status --profile <이름>`이 답한다.
- **범위** — 클라이언트 칸이 있는 항목은 `default.scopes`도 쓰지 않는다. 그 밖의 항목은 `default.scopes`를 쓰되 항목의 `scopes`가 이긴다.

### 개인 계정과 워크스페이스 계정

**챗·킵 API는 워크스페이스(회사·학교) 계정에서만 되는 것으로 알려져 있다**(실계정으로 확인하지 못한 추정이다). 개인(gmail.com) 계정에서 `chat`·`keep` 명령이 403(`PERMISSION_DENIED`)이나 `FAILED_PRECONDITION`을 받으면 CLI는 원 오류에 **계정 종류 안내**를 붙이고 `error.code`를 `account_type`(종료 코드 7)으로 낸다. 지메일·캘린더·드라이브는 두 계정 모두 된다.

## 설정

`~/.google-cli/config.yaml`(`--config`로 변경, 디렉터리는 `GOOGLE_CLI_HOME`으로 변경). 전체 항목은 [`config.yaml.example`](config.yaml.example). 우선순위는 **플래그 > 환경변수 > 설정 파일**이다.

| config.yaml | 환경변수 | 플래그 |
|---|---|---|
| `default.client_id` | `GOOGLE_CLI_CLIENT_ID` | |
| `default.client_secret` | `GOOGLE_CLI_CLIENT_SECRET` | |
| `default.client_secret_file` | `GOOGLE_CLI_CLIENT_SECRET_FILE` | `--client-secret-file` |
| `default.refresh_token` | `GOOGLE_CLI_REFRESH_TOKEN` | |
| `default.builtin_client` | `GOOGLE_CLI_BUILTIN_CLIENT` | `auth login --builtin-client` |
| `default.profile` | `GOOGLE_CLI_PROFILE` | `--profile` |
| `default.timeout` | `GOOGLE_CLI_TIMEOUT` | |
| `default.scopes` (서비스 → 수준) | | `auth login --services` |
| `output.format` | `GOOGLE_CLI_OUTPUT` | `--json` · `--yaml` |
| `agent.enabled` | `GOOGLE_CLI_AGENT_MODE` | `--agent` |

`GOOGLE_CLI_CONFIG_DATA`에 같은 YAML을 담으면 설정 파일(`--config` 포함) 대신 그 값을 쓴다 — 비밀을 디스크에 남기지 않는다. 값은 오류 메시지에 실리지 않는다. `google-cli config show`는 비밀 값을 내용 없이 설정 여부만 보여 준다.

## 명령

모든 명령은 `--agent`(JSON 봉투)·`--json`·`--yaml`을 따른다. 목록은 `--max`·`--page-token`(JSON의 `nextPageToken`)으로 쪽을 넘긴다.

| 영역 | 명령 |
|---|---|
| `gmail` | `profile` · `label list\|view\|create\|update\|delete`* · `message list\|view\|modify\|trash\|untrash\|attachments\|attachment\|delete`* · `thread list\|view\|modify` · `draft list\|view\|create\|update\|send`*`\|delete`* · `send`* |
| `chat` | `space list\|view\|create` · `member list` · `message list\|view\|send`*`\|update\|delete`* |
| `calendar` | `list` · `event list\|view\|create\|quick\|update\|respond\|delete`* · `freebusy` |
| `drive` | `about` · `list` · `view` · `mkdir` · `upload` · `update-content` · `update` · `move` · `copy` · `trash` · `untrash` · `download` · `export` · `drives` · `permission list\|share\|update\|delete`* · `delete`* · `empty-trash`* |
| `keep` | `note list\|view\|create\|attachment\|delete`* |
| `docs` | `view` · `create` · `append` |
| `sheets` | `view` · `create` · `read` · `write` · `append` |
| `slides` | `view` · `create` · `replace` |
| `tasks` | `lists` · `list` · `add` · `done` · `delete`* |
| `contacts` | `list` · `search` · `view` · `create` · `update` |
| `forms` | `view` · `responses` · `create` |
| `meet` | `create`(`--access open`*) · `view` · `record list\|view\|participants` |
| `searchconsole` | `sites` · `query` (조회만) |
| `ads` | `accounts` · `campaigns` · `report` · `query` (조회만, 아래 「광고」) |
| `api` | 범용 REST 호출(아래) |
| `auth` · `config` | `login\|status\|export\|logout` · `show` |

\* 허용 목록이 열어야 하는 명령이다(아래).

```bash
google-cli gmail message list -q "is:unread newer_than:7d" --details --max 10
google-cli gmail message view <id>                       # 헤더·본문 글·첨부 목록
google-cli gmail draft create --to a@x.com --subject 안녕 --body-file body.txt --attach report.pdf
google-cli gmail draft create --reply-to-message <id> --body "확인했습니다"   # 스레드·제목·받는 사람을 원 메일에서
google-cli calendar event list --from 2026-12-11T00:00:00+09:00 --to 2026-12-12T00:00:00+09:00
google-cli calendar event create --summary 점심 --start 2026-12-11T12:00:00+09:00 --end 2026-12-11T13:00:00+09:00 --meet
google-cli calendar event respond <id> --status declined --comment "다른 일정이 있습니다"
google-cli drive list --name 보고서 --order-by "modifiedTime desc"
google-cli drive upload ./report.pdf --parent <폴더ID>
google-cli drive download <id> --output ./report.pdf
google-cli drive export <docId> --mime application/pdf --output ./doc.pdf
google-cli keep note create --title 장보기 --item 우유 --item 달걀
google-cli docs create --title 회의록 --text "첫 줄"
google-cli docs append <문서ID> --text $'\n다음 줄'
google-cli sheets read <ID> '시트1!A1:C20'
google-cli sheets append <ID> 시트1 --row "이름,3"      # 기본은 글자 그대로, --parse면 수식·날짜로 해석
google-cli slides replace <ID> --find '{{이름}}' --replace 홍길동
google-cli tasks add --title 장보기 --due 2026-12-24
google-cli contacts search 길동
google-cli forms responses <ID>
google-cli meet create --access restricted
google-cli meet record list --filter 'start_time>="2026-12-01T00:00:00Z"'
google-cli searchconsole query sc-domain:example.com --from 2026-12-01 --to 2026-12-20 --dimensions query,page
```

문서·스프레드시트·프레젠테이션의 고치기(`docs append`·`sheets write`·`slides replace`)는 구글의 버전 기록으로 되돌릴 수 있어 허용 목록 없이 열려 있다(`drive update-content`와 같다). `contacts update`의 `--email`·`--phone`은 그 칸의 값 전부를 바꾼다. 설문지의 질문 더하기처럼 명령에 없는 호출은 `api`로 한다.

초안을 만들어 확인한 뒤 `draft send`로 보내는 길과, `send`로 바로 보내는 길이 있다. 둘 다 허용 목록이 필요하다. 일정의 참석자 알림은 기본이 꺼져 있다(`--notify none`).

### 광고 (`ads`) — 조회만

```bash
google-cli auth login --services ads                     # 기본 로그인에는 들어 있지 않다
google-cli ads accounts                                  # 바로 볼 수 있는 계정 ID
google-cli ads accounts --under 111-222-3333             # 관리자 계정과 그 아래 전부 (이름·통화)
google-cli ads campaigns 123-456-7890
google-cli ads report 123-456-7890 --from 2026-12-01 --to 2026-12-20 --by campaign   # campaign | date | account
google-cli ads query 123-456-7890 "SELECT campaign.name, metrics.clicks FROM campaign WHERE segments.date DURING LAST_7_DAYS"
```

- **고치는 명령은 없다.** 돈이 나가고, 구글 권한(`adwords`)은 읽기·쓰기를 가르지 않는다. 클라이언트가 GET·HEAD와 `googleAds:search` 밖의 광고 요청을 보내지 않으며, `api --api ads`도 GET·HEAD만 된다. 허용 목록으로도 열리지 않는다.
- 관리자 계정 아래의 계정을 볼 때는 `--login-customer-id <관리자 계정 ID>`를 준다.
- 비용·예산은 구글의 백만분의 일 값(`costMicros`)과 계정 통화 금액(`cost`)을 함께 준다. `query`도 `…Micros` 칸마다 금액 칸을 더한다(통화는 조회문에 `customer.currency_code`를 넣는다). 평균 클릭 비용처럼 이름이 `Micros`로 끝나지 않는 금액 칸은 바꾸지 않는다.
- 쪽 크기는 구글이 10,000줄로 고정해 `--max`가 없다. 다음 쪽은 `--page-token`, 줄 수를 줄이려면 `query`에 `LIMIT`을 쓴다.
- 개발자 토큰은 필요 없다(2026-09-09부터). 대신 **로그인한 클라이언트의 구글 클라우드 프로젝트**(하이브 로그인이면 하이브의 프로젝트)가 운영 계정용 [접근 등급](https://developers.google.com/google-ads/api/docs/api-policy/access-levels)(Explorer 이상)을 받아야 한다. 모자라면 `project_not_approved`(종료 코드 7), 하루 한도·요청 속도 초과는 `quota`(5)이고, 둘 다 로그인 문제가 아니다.
- 하이브 로그인으로 쓰려면 하이브 클라우드가 `ads`를 켜야 한다(`auth builtin`의 `readyServices`).
- 검증은 가짜 광고 API까지다. 실제 광고 계정으로는 확인하지 않았다.

### `api` — 범용 호출

`google-cli api <경로> [--api <서비스 이름, 기본 gmail>] [-X METHOD] [-f key=value] [--input 파일|-]`. 경로는 그 API 기준 주소(`https://gmail.googleapis.com/gmail/v1/` · `https://chat.googleapis.com/v1/` · `https://www.googleapis.com/calendar/v3/` · `https://www.googleapis.com/drive/v3/` · `https://keep.googleapis.com/v1/` · `https://docs.googleapis.com/v1/` · `https://sheets.googleapis.com/v4/` · `https://slides.googleapis.com/v1/` · `https://tasks.googleapis.com/tasks/v1/` · `https://people.googleapis.com/v1/`(`contacts`) · `https://forms.googleapis.com/v1/` · `https://meet.googleapis.com/v2/` · `https://www.googleapis.com/webmasters/v3/`(`searchconsole`) · `https://googleads.googleapis.com/v26/`(`ads`)) 뒤 부분이다.

GET·HEAD는 그대로 나가고, POST·PUT·PATCH는 허용 목록의 `api <METHOD>`가 있을 때만, **DELETE는 허용 목록으로도 열리지 않는다**(`pkg/rawapi`). `--api ads`는 GET·HEAD만 된다.

## 되돌릴 수 없는 명령

`~/.config/hive-cli/allow.yaml`에 사람이 `google-cli` 아래로 명령 경로를 적으면 그 명령만 열린다. 열린 삭제는 확인 프롬프트가 있다(`--yes`·`--agent`면 생략). 에이전트는 이 파일을 고치지 않는다.

```yaml
google-cli:
  - gmail send                      # 메일 보내기 (보낸 메일은 취소할 수 없다)
  - gmail draft send
  - gmail message delete            # 휴지통을 거치지 않는 영구 삭제
  - gmail draft delete
  - gmail label delete
  - chat message send
  - chat message update            # 보낸 챗 메시지 고치기
  - chat message delete
  - calendar event delete
  - calendar event create --notify  # 참석자에게 메일이 나가는 일정 만들기·수정·응답
  - calendar event update --notify
  - calendar event respond --notify
  - calendar event quick --notify
  - drive delete                    # 영구 삭제
  - drive empty-trash
  - drive permission share --public # 링크가 있는 모두·도메인 전체 공유
  - drive permission share --notify # 공유 알림 메일이 나가는 공유
  - drive permission delete
  - keep note delete
  - tasks delete                    # 지운 할일은 되살릴 수 없다
  - meet create --open              # 링크를 아는 누구나 들어오는 회의
  - api POST                        # 범용 호출의 쓰기 메서드
```

휴지통으로 옮기기(`gmail message trash`·`drive trash`)는 되돌릴 수 있어 열려 있다.

## 넣지 않은 구글 서비스

2026-12-23 구글 공식 문서 기준이다.

| 서비스 | 로그인만으로 열지 않은 까닭 | 근거 |
|---|---|---|
| 킵 | 구글이 기업 관리자용 API로 소개한다. 하이브 로그인 범위에 없고 `keep` 명령은 내 OAuth 클라이언트로만 쓴다 | [Keep API](https://developers.google.com/workspace/keep/api/guides) |
| 포토 | 2025-03-31부터 앱이 만든 사진·앨범만 읽는다. 내 사진 전체를 다룰 수 없다 | [Photos API 변경](https://developers.google.com/photos/support/updates) |
| 비즈니스 프로필 | 프로젝트마다 사용 신청·승인이 있어야 한다(승인 전 한도 0) | [사전 준비](https://developers.google.com/my-business/content/prereqs) |
| 지도 | 내 데이터가 아니라 결제 프로젝트에 매이는 API다. 기본은 API 키이고, OAuth는 클라우드 전체 범위(`cloud-platform`)를 요구한다 | [인증](https://developers.google.com/maps/documentation/places/web-service/oauth-token) |

## 종료 코드와 오류

| 종료 코드 | `error.code` | 뜻 |
|---|---|---|
| 0 | | 성공 |
| 1 | `error` | 그 밖 |
| 2 | `auth` | 클라이언트·토큰 없음, 거절된 토큰(`auth login`을 다시) |
| 3 | `invalid_argument` | 잘못된 입력·400 |
| 4 | `not_found` | 404 |
| 5 | `quota` | 429·사용량 한도 |
| 6 | `network` · `timeout` | 네트워크 |
| 7 | `forbidden` · `account_type` · `project_not_approved` | 403 · 챗·킵의 계정 종류 가능성 · 광고 API 접근 등급 모자람 |
| 8 | `not_allowed` | 허용 목록이 닫은 명령 |

`--agent` 오류는 `{"status":"error","error":{"code":…,"message":…}}`로 stderr에 나간다.

설계·결정은 [docs/design.md](docs/design.md).
