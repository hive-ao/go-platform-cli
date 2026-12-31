# go-youtube-cli

`go-integrations-sdk/pkg/youtube` 위에 얹은 CLI(`youtube-cli`)다. YouTube Data API v3와 YouTube Analytics API v2로 채널·영상(업로드·수정·썸네일)·검색·재생목록·댓글·자막·통계를 터미널에서 다룬다. 사람이 쓰는 모드와, n8n·Claude Code·MCP 서버가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**삭제 기능은 없다.** 영상·재생목록·재생목록 항목·댓글·자막 삭제 명령을 제공하지 않는다. 업로드 기본 공개 상태는 `private`이고 공개는 `--privacy public`으로 명시해야 한다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 `dist/`에 빌드하고, 현재 아키텍처의 것을 `~/.local/bin/youtube-cli`로 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 있어야 한다.

### 로컬 개발

`go.mod`는 SDK를 `pkg/youtube/v0.1.0` 태그로 고정하므로 `go.work` 없이 빌드된다.

SDK를 함께 고칠 때만 저장소 루트에 `go.work`를 둔다(`.gitignore`에 있어 커밋되지 않는다).

```text
go 1.25.0

use .

replace github.com/hive-ao/go-integrations-sdk/pkg/youtube v0.1.0 => ../go-integrations-sdk/pkg/youtube
```

```bash
go build ./... && go vet ./... && gofmt -l . && go test ./...
```

## OAuth 클라이언트 준비 (선택, 사람이 한 번)

업로드·통계는 채널 소유자의 권한이 필요하고 서비스 계정은 YouTube 채널에 쓸 수 없어서, **OAuth 사용자 동의**로 인증한다. 아무것도 준비하지 않으면 하이브 클라우드를 거친 로그인(키·클라이언트 ID 없음, 아래 「어느 OAuth 클라이언트를 쓰나」)을 쓴다. 자기 클라이언트를 쓰려면 다음을 한다.

1. [Google Cloud Console](https://console.cloud.google.com/)에서 프로젝트를 만들고 **YouTube Data API v3**와 **YouTube Analytics API**를 켠다.
2. **OAuth 동의 화면**을 구성한다. 사용자 유형이 외부이고 게시 상태가 "테스트"면 **테스트 사용자**에 로그인할 Google 계정을 추가해야 한다(테스트 상태의 리프레시 토큰은 7일 뒤 만료된다 — 오래 쓰려면 게시한다).
3. **사용자 인증 정보 → OAuth 클라이언트 ID 만들기 → 애플리케이션 유형 "데스크톱 앱"**을 만들고 JSON을 내려받는다.
4. JSON을 `~/.youtube-cli/client_secret.json`(권한 `600`)에 둔다. 다른 위치에 두면 `youtube-cli config init --client-secret-file <경로>`로 지정한다. 저장소·문서·로그에 넣지 않는다.

## 로그인

```bash
youtube-cli auth login            # 브라우저가 열린다. 열리지 않으면 출력된 URL을 직접 연다
youtube-cli auth login --no-browser
youtube-cli auth status           # 네트워크 없이 클라이언트·토큰이 어디서 오는지 본다
youtube-cli auth export           # 지금 쓰는 리프레시 토큰을 낸다(비밀 값이 출력된다)
youtube-cli auth builtin          # 하이브 로그인 준비 여부(설정을 읽지 않는다)
youtube-cli auth logout           # 이 프로필의 로컬 토큰 파일만 지운다(다시 쓰려면 login)
```

- 로그인은 `http://127.0.0.1:<임의 포트>`로 코드를 받아 리프레시 토큰을 `~/.youtube-cli/token.json`(권한 `600`)에 저장한다. 이후 명령은 액세스 토큰을 자동 갱신한다.
- 스코프: 내 클라이언트는 `youtube.upload` · `youtube` · `youtube.force-ssl`(댓글·자막) · `yt-analytics.readonly`, 하이브 로그인은 `youtube.force-ssl` · `yt-analytics.readonly`.
- **채널이 여럿이면** `--profile <이름>`으로 프로필을 나눈다(토큰 `token-<이름>.json`). 프로필마다 `auth login --profile <이름>`을 한 번씩 한다. 로그인할 때 브라우저에서 고른 Google 계정/브랜드 채널이 그 프로필의 채널이 된다.
- 토큰이 없거나 동의가 철회되면 모든 명령이 `auth` 오류(종료 코드 2)를 낸다 — 터미널에서 `youtube-cli auth login`을 실행한다.

- 로그인은 PKCE(S256)를 쓴다.

### 어느 OAuth 클라이언트를 쓰나

내 클라이언트(`client_id` → `client_secret_file`) → 하이브 로그인 순이다. 내 클라이언트가 있는 PC에서 하이브 로그인을 쓰려면 `auth login --builtin-client`(또는 설정 `builtin_client: true`)다. 토큰은 발급한 길로만 갱신한다. 하이브 로그인의 토큰은 클라우드의 `refresh`로만 갱신하고 PC에는 클라이언트 ID·비밀이 없다. `builtin_client` 없이 준 `refresh_token`은 클라우드로 보내지 않는다. 적어 둔 `client_secret_file`이 없으면 다른 길로 가지 않고 오류다. 클라우드 장애는 `network`, 취소·만료는 `auth`(다시 로그인)이고 어느 때도 토큰을 지우지 않는다.

`auth builtin`은 `builtinClientReady`·`readyServices`와, 준비가 안 됐으면 `notReadyReason`(`preparing`·`unreachable`)을 낸다.

### 다른 기기의 브라우저에서 로그인 (`--return-to`)

`auth login`을 실행한 PC가 아닌 곳(폰 등)에서 동의를 끝낼 때 부른 프로그램이 쓴다.

```bash
youtube-cli auth login --return-to https://example.com/oauth/return --timeout 10m
```

- 하이브 로그인에서만 된다 — 내 OAuth 클라이언트가 설정돼 있으면 `--builtin-client`를 함께 준다(아니면 입력 오류). 주소는 계정 정보와 조각(`#`)이 없는 `https`여야 한다. 쿼리는 그대로 보낸다.
- 브라우저를 열지 않고 stderr에 JSON 한 줄을 쓴다: `{"web_login":{"login_id":"…","login_url":"https://…","callback":"http://127.0.0.1:<포트>/callback"}}`. 부른 프로그램은 `login_url`을 사용자의 브라우저에서 열고, 동의 뒤 돌아올 주소가 받은 `login_id`·`ticket`(거부면 `error`)을 `callback`의 쿼리로 넘긴다.
- 클라우드가 이 길을 받지 않으면 `{"web_login":{"error":"unsupported"}}` 한 줄을 쓰고 종료 코드 3으로 끝난다.
- `auth builtin`의 `webReturn: true`는 이 실행 파일이 `--return-to`를 안다는 뜻이다(클라우드 상태가 아니다).

### 파일 없이 쓰기

`default.refresh_token`(환경변수 `YOUTUBE_CLI_REFRESH_TOKEN`)이 있으면 토큰 파일보다 먼저 쓰고 파일에는 쓰지 않는다. 예외 하나: 그 값이 있는 상태에서 `auth login`으로 다시 로그인하면 토큰 파일이 이긴다(프로필마다 따로, 자기 클라이언트·하이브 로그인 모두). 설정 값이 그대로인 동안 `auth status`가 `refreshTokenRotated: true`이고 `auth export`가 새 토큰을 낸다. 설정의 토큰을 새 값으로 바꾸면 다시 설정이 이긴다. 이 규칙이 생기기 전에 만든 토큰 파일은 설정에 진다 — 한 번 다시 로그인한다. 값은 `auth export`(`refresh_token`·`fingerprint`·`builtin_client`)로 얻고, `builtin_client`가 true면 설정에도 `builtin_client: true`를 함께 넣는다. `YOUTUBE_CLI_CONFIG_DATA`로 돌 때는 토큰을 파일에 쓰지 않으므로 로그인은 `auth login --print-refresh-token`(결과의 `refreshToken`)으로 한다.

## 설정

`~/.youtube-cli/config.yaml`(`--config`로 변경, 디렉터리는 `YOUTUBE_CLI_HOME`으로 변경)이고 전체 항목은 [`config.yaml.example`](config.yaml.example)에 있다.

| config.yaml | 환경변수 | 플래그 |
|---|---|---|
| `default.client_secret_file` | `YOUTUBE_CLI_CLIENT_SECRET_FILE` | `--client-secret-file` |
| `default.profile` | `YOUTUBE_CLI_PROFILE` | `--profile` |
| `default.client_id` · `client_secret` | `YOUTUBE_CLI_CLIENT_ID` · `YOUTUBE_CLI_CLIENT_SECRET` | — |
| `default.refresh_token` | `YOUTUBE_CLI_REFRESH_TOKEN` | — |
| `default.builtin_client` | `YOUTUBE_CLI_BUILTIN_CLIENT` | `auth login --builtin-client` |
| `output.format` | `YOUTUBE_CLI_OUTPUT` | `--json` · `--yaml` |
| `agent.enabled` | `YOUTUBE_CLI_AGENT_MODE` | `--agent` |

우선순위: `CLI 플래그 > YOUTUBE_CLI_* 환경변수 > config.yaml`.

### 프로필마다 클라이언트·토큰

`profiles.<이름>`에 `client_secret_file`·`client_id`·`client_secret`·`refresh_token`·`builtin_client`를 둔다. 파일 설정과 `YOUTUBE_CLI_CONFIG_DATA`에서 같고, 이름의 대소문자는 구분하지 않는다.

- **프로필 `default`** 의 값은 `default` 구획이다. `profiles.default`가 있으면 그 항목이 먼저다.
- **클라이언트** — 항목에 클라이언트 칸(`client_id`·`client_secret_file`·`builtin_client: true`)이 하나라도 있으면 `default`의 클라이언트를 쓰지 않고 항목의 것만 쓴다. 없으면 `default`의 클라이언트를 같이 쓴다.
- **토큰은 물려받지 않는다.** 예외 하나: `default.profile`에 적힌 이름은 `profiles`에 항목이 없으면 `default` 구획의 토큰을 쓴다.
- **덮는 순서** — 플래그 > 환경 변수 > 고른 프로필 항목 > `default` 구획.
- **없는 프로필** — `profiles` 구획이 있는데 고른 이름이 항목·`default`·`default.profile`·토큰 파일·환경 변수 토큰 어디에도 없으면 API 명령과 `auth export`가 입력 오류로 끝나고 요청을 보내지 않는다. `auth login --profile <새 이름>`은 된다. `profiles` 구획이 없는 설정은 지금처럼 「로그인되어 있지 않습니다」다.
- 준비 여부는 `youtube-cli auth builtin`(설정을 읽지 않는다), 프로필별 상태는 `auth status --profile <이름>`이 답한다.

```yaml
profiles:
  work:
    client_id: "..."
    refresh_token: "..."
```

`YOUTUBE_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다. 이 값이 있으면 설정을 파일에 저장하는 명령은 종료 코드 2로 거절한다. `client_secret_file`·`token.json`은 경로·상태 파일 그대로다.

## 명령

| 명령 | 설명 | Data API 쿼터 |
| `api <경로> [--api data\|analytics] [-X 메서드] [-f k=v] [--input 파일]` | REST API를 직접 부른다. GET·HEAD 그대로, POST·PUT·PATCH는 **허용 목록 `api POST` 등**, DELETE는 늘 막힘 — 아래 「api」 |
|---|---|---|
| `config init [--client-secret-file] [--profile]` | 클라이언트 파일 경로·기본 프로필 저장 | — |
| `auth login\|status\|logout` | 로그인·상태·로컬 토큰 삭제 | — |
| `channel view [channelId] [--mine]` | 구독자·조회수·영상 수·업로드 재생목록 | 1 |
| `video list [--mine] [--playlist] [--limit]` | 영상 목록(설명 200자) | 1/페이지 |
| `video view <id>` | 제목·전체 설명·태그·공개 상태·통계 | 1 |
| `search <query> [--channel] [--type] [--limit]` | 검색 | **100**/페이지 |
| `video upload <파일> --title … [--description] [--tags] [--privacy] [--category] [--publish-at]` | 재개 가능 업로드, 기본 `private` | **약 1,600** |
| `video update <id> [--title] [--description] [--tags] [--privacy] [--publish-at]` | 준 필드만 수정 | 약 51 |
| `video thumbnail <id> <이미지>` | 썸네일 설정 | 약 50 |
| `playlist list [--mine] [--channel] [--limit]` · `view <id>` | 재생목록·항목 조회 | 1 |
| `playlist create --title … [--description] [--privacy]` · `update <id> …` · `add <playlist> <video>` | 생성·수정·항목 추가 | 50 |
| `comment list <video> [--limit]` · `reply <commentId> --text …` | 댓글 조회·답글 | 1 · 50 |
| `caption list <video>` · `upload <video> <파일> --language … [--name] [--draft]` | 자막 조회·업로드 | 50 · 400 |
| `analytics report --metrics … [--dimensions] [--start] [--end] [--video] [--filters] [--sort] [--limit]` | Analytics `reports.query` | 별도 쿼터 |

- Data API 기본 쿼터는 **하루 10,000단위**다(업로드 약 1,600 → 하루 6건 안팎). 초과하면 `quota` 오류(종료 코드 5)가 난다. 한도 상향은 Google Cloud 콘솔의 쿼터 신청으로 한다.
- `--tags`는 쉼표 구분이고 `video update --tags ""`는 태그를 비운다. 날짜는 `video`의 `--publish-at`만 RFC 3339(`2026-10-20T09:00:00+09:00`), 통계는 `YYYY-MM-DD`.
- `--publish-at`은 private으로 예약하며 `--privacy public`·`unlisted`와 함께 쓸 수 없다.
- 목록은 기본 25건·최대 200건, 통계는 기본 100행·최대 1000행. 응답의 `meta.total`은 돌려준 건수다.
- 업로드 진행률은 표준 오류로만 나가므로 `--agent` 표준 출력은 결과 JSON 하나다. 업로드·자막 업로드는 요청 시간 제한이 없다(Ctrl-C로 끝낸다).
- 통계 지표·차원·필터·정렬은 API 이름 그대로다. 지표 `views`·`estimatedMinutesWatched`·`averageViewDuration`·`subscribersGained`·`likes`, 차원 `day`·`video`·`country`·`deviceType`·`insightTrafficSourceType`, 정렬 `-views`.

```bash
youtube-cli channel view
youtube-cli video list --limit 10
youtube-cli video upload ./talk.mp4 --title "발표" --tags "go,cli"          # private으로 올라간다
youtube-cli video update <id> --privacy public                              # 공개는 명시적으로
youtube-cli analytics report --metrics views,estimatedMinutesWatched --dimensions day
youtube-cli analytics report --metrics views --dimensions country --sort -views --limit 10
```

### api — 범용 호출

타입 명령에 없는 조회·변경은 `youtube-cli api`로 한다(새 조회마다 SDK·명령을 더하지 않는다). 위험한 것만 CLI가 거른다.

```bash
youtube-cli api /youtube/v3/channels -f part=snippet -f mine=true
youtube-cli api /v2/reports --api analytics -f ids=channel==MINE -f metrics=views
```

| 호출 | 판정 |
|---|---|
| GET·HEAD | 그대로 보낸다 |
| POST·PUT·PATCH | 기본으로 막힌다(`not_allowed`). 사람이 `~/.config/hive-cli/allow.yaml`의 `youtube-cli:` 아래에 `- api POST`처럼 메서드를 적으면 열린다 — 경로 단위로는 열지 않는다 |
| DELETE | 늘 막힌다 — allow.yaml로도 열리지 않는다 |

- `-X`(기본 GET) · `-f key=value`(쿼리, 반복) · `--input <파일|->`(본문, POST·PUT·PATCH만).
- `--api data`(youtube, 기본) · `--api analytics`(youtubeanalytics, 경로 `/v2/…`). 경로는 버전을 포함한다.
- 경로는 호스트 뒤 부분만 받는다 — `://`·맨 앞 `//`·`\`가 있으면 요청 없이 거부한다. 앞 `/`는 있어도 없어도 된다.
- 응답이 JSON이면 JSON을, 아니면 문자열을 돌려준다(`--agent`는 `data`에).
- 값이 노출되는 GET 경로는 알려진 것이 없어 막는 경로가 없다. 찾으면 `cli/youtube/internal/cli/apicmd/api.go`의 `policy`에 이유와 함께 더한다.

## AI 에이전트 모드

`--agent`(또는 `YOUTUBE_CLI_AGENT_MODE=true`)면 항상 JSON이다.

```json
{"status": "success", "data": {"videos": [{"id": "abc", "title": "발표", "privacy": "private", "viewCount": 7}]}, "meta": {"total": 1}}
```

오류는 stderr에 `{"status":"error","error":{"code":"…","message":"…"}}`로 나온다.

| code | 원인 | 종료 코드 |
|---|---|---|
| `auth` | 클라이언트 파일 없음·형식 오류, 토큰 없음·만료·동의 철회, HTTP 401 | 2 |
| `invalid_argument` | 잘못된 플래그·파일, HTTP 400 | 3 |
| `not_found` | HTTP 404 | 4 |
| `quota` | 쿼터 초과(`quotaExceeded` 등)·HTTP 429 | 5 |
| `timeout` · `network` | 요청 시간 초과 · 연결 실패 | 6 |
| `forbidden` | 채널에 대한 권한 없음(HTTP 403) | 7 |
| `error` | 그 밖 | 1 |

## 릴리스

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리(`youtube-cli-<os>-<arch>`)를 빌드해 Release에 올린다. 
