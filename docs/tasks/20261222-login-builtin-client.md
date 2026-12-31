# CLI 로그인 — 내장 OAuth 클라이언트 자리·PKCE·토큰 내보내기, GitHub·GitLab 로그인

> 2026-12-23: **구글(google·youtube·ga4)의 내장 데스크톱 클라이언트 길은 하이브 클라우드 로그인이 대신한다**(#f300f3d1, 시작 프로젝트 `hive`의 `docs/tasks/20261223-google-cloud-login.md`). 아래 A·B·E의 「내장 id」 규칙과 G(나)는 더는 하지 않는다.

원문 할일 #a2286936(하이브 #029a3172의 조각 E). 시작 프로젝트의 계획: `/Volumes/Develop/workspace/devtools/hive/docs/tasks/20261222-mcp-login-connections.md` 「설계 2 · 설계 3」.

요구(사람 2026-12-22, 그대로): 「하이브에서 만든 mcp 들은 둘다 되도록 해야겟네 로그인이나 액세스키 사용」 · 「자동화 앱에서 비서 앱에서 하이브 세션에서 같은 것을 사용한다고 그렇게 개발해야한다」

아래 「공통 계약」과 조각의 내용은 계획자 판단이다. 사람이 뒤집으면 바꾼다.

## 범위 (2026-12-22에 좁힘)

사람 지시(그대로, #029a3172 스레드 19777): 「우선 비서앱에 필요한 mcp 만 대상으로 해」. 이 저장소에서는 **google(지메일·구글 챗)만** 한다. gitlab(D)·ga4(E)는 미룬다(D는 2026-12-28에 사람이 승인해 다시 연다 — #5fe55b3c). github(C)와 F의 youtube·msgraph 몫은 지시 전에 코드가 끝나 그대로 둔다. 아래 절은 다시 할 때 쓰도록 남긴다. 끝난 커밋은 되돌리지 않는다.

## 지금 (코드 확인 2026-12-22)

| CLI | 로그인 | PKCE | 설정 값의 토큰만으로 돌기 | 내보내기 |
|---|---|---|---|---|
| youtube | 있음 | **없음**(SDK `youtube.AuthURL`·`Exchange`에 자리가 없다) | **안 됨** — 클라이언트 JSON 파일과 `token.json`만 읽는다 | **없음** |
| google | 있음 | 있음 | 됨(`default.refresh_token`) | `auth login --print-refresh-token`만 |
| msgraph(`m365-cli`) | 있음 | 있음 | 됨(`auth.refresh_token`) | `auth export` |
| github | 없음(토큰만) | - | 토큰만 | - |
| gitlab | 없음(토큰만) | - | 토큰만, SDK가 `PRIVATE-TOKEN` 헤더로 보낸다 | - |

내장 클라이언트 자리는 다섯 곳 모두 없다.

## 문서로 확인한 것 (2026-12-22)

- **구글**: 데스크톱 앱의 토큰 교환 표에서 `client_secret`은 「Optional」이다([native-app](https://developers.google.com/identity/protocols/oauth2/native-app)). PKCE면 생략해도 된다고 적은 문장은 없다. 설치형 앱의 비밀은 「obviously not treated as a secret」이다([개요](https://developers.google.com/identity/protocols/oauth2)). **비밀 없이 실제로 교환되는지는 확인하지 못했다** — 내장 앱이 등록된 뒤에만 잴 수 있다. 그래서 비밀 자리는 만들지 않고 #029a3172 스레드에 근거를 올렸다.
- **GitHub**([OAuth 앱](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps)): 기기 코드 로그인에 비밀이 필요 없고, 앱 설정에서 켜야 한다. 만료형 토큰은 8시간이고 갱신하면 옛 접근·갱신 토큰이 둘 다 죽는다. 기기 코드로 받은 토큰은 갱신에도 비밀이 필요 없다. **2027-01-05부터 새로 등록하는 앱은 만료형 토큰만 된다** — 만료·갱신을 처음부터 다룬다.
- **GitLab**([OAuth2 API](https://docs.gitlab.com/api/oauth2/), [제공자](https://docs.gitlab.com/integration/oauth_provider/)): PKCE면 비밀 없이 교환·갱신된다. 접근 토큰은 기본 2시간이고 갱신하면 옛 토큰 쌍이 죽는다. Git HTTPS는 사용자 이름 `oauth2`에 토큰을 비밀번호로 쓴다. 루프백 임의 포트가 되는지는 문서에 없다.
- **Microsoft**([인가 코드 흐름](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-auth-code-flow)): 공용 클라이언트는 비밀을 쓰면 안 되고 PKCE로 교환한다. 지금 코드 그대로다.

## 공통 계약

다섯 CLI가 같은 이름을 쓴다. 래퍼(go-mcp-server)는 이것만 보고 부른다.

1. **내장 클라이언트** — 각 CLI `internal/config/builtin.go`의 `var BuiltinClientID = ""`. 앱이 등록되면 이 한 줄을 채운다. `-ldflags -X`로 덮을 수도 있다. 소스에 두는 까닭: 릴리스 대상은 `cli/<이름>/internal/` 등이 바뀐 CLI만이라(`scripts/release/plan.sh`), 빌드 스크립트 쪽 파일에 두면 id를 채워도 그 CLI가 다시 릴리스되지 않는다. 비밀 자리는 만들지 않는다.
2. **고르는 순서** — 사용자 클라이언트(플래그·환경 변수·설정·파일) → 내장 → 없음(지금 오류 그대로). 사용자 클라이언트가 있는 PC에서도 내장으로 로그인할 수 있게 `auth login --builtin-client`와 설정 `builtin_client: true`를 둔다. 토큰은 발급한 클라이언트에 묶이므로, 토큰 파일에도 `builtin_client`를 적고 그 토큰을 쓸 때 같은 클라이언트를 고른다. 내장 id가 빈 채로 요구하면 입력 오류다.
3. **`auth status`**(네트워크 없음) — 지금 칸은 두고 `builtinClientReady`(내장 id가 있는가), `clientSource`(`config`·`file:<경로>`·`builtin`·빈 값), `tokenSource`(`config`·`file`·`none`)를 갖춘다.
4. **`auth export`** — 지금 쓰는 토큰을 낸다. JSON 칸은 `refresh_token`, `fingerprint`, `builtin_client`이고 github·gitlab은 `access_token`, `expires_at`(RFC 3339)을 더한다. 없으면 인증 오류.
5. **설정 내용 환경 변수(`<NAME>_CLI_CONFIG_DATA`)로 돌 때** youtube·google·github·gitlab은 토큰을 파일에 쓰지 않는다. msgraph는 회전된 토큰을 파일에 두는 지금 동작을 바꾸지 않는다.
6. **토큰이 보이는 곳은 `auth export`·`auth refresh`·`auth login --print-refresh-token`의 결과뿐이다.** 진행 줄(stderr)·오류 글·`auth status`·`config show`·`--debug`에는 없다. 토큰 엔드포인트 오류는 상태·오류 코드·설명만 싣는다.
7. CLI 코드·도움말에 하이브 이름·경로·환경 변수를 넣지 않는다. 고치는 파일에 이미 있는 「하이브 키 저장소」 문구는 「키 저장소」로 바꾼다.

## 조각

### A. youtube

- `internal/config/config.go`·`resolve.go`: `default`에 `client_id`, `client_secret`, `refresh_token`, `builtin_client`와 짝이 되는 `YOUTUBE_CLI_*` 환경 변수. 클라이언트를 고르는 함수 하나(`client_id` → `client_secret_file` → 내장)를 두고 `auth`와 `cliutil.NewClient`가 함께 쓴다. `google`의 `OAuthClient()`가 본보기다.
- `internal/login/login.go`: PKCE(S256). SDK를 바꾸지 않고 `oauth2.Config`를 직접 쓴다 — `oauth2.GenerateVerifier`·`S256ChallengeOption`·`VerifierOption`. `access_type=offline`·`prompt=consent`는 그대로. SDK `Exchange`가 하던 오류 바꾸기(`oauth2.RetrieveError` → `youtube.APIError` 401)를 여기서 한다. 원래 오류 글에는 응답 본문이 실린다.
- `internal/cli/cliutil/client.go`: 설정에 `refresh_token`이 있으면 메모리 저장소로 SDK에 넘기고 토큰 파일을 읽지도 쓰지도 않는다.
- `internal/cli/auth/auth.go`: `export`, `login --builtin-client`, `login --print-refresh-token`(설정이 환경 변수로 올 때 필요 — google과 같다), `status` 칸.

### B. google · msgraph

- 두 CLI에 내장 자리·`builtin_client`·`status` 칸. google에 `auth export`를 더하고, msgraph `auth export`에는 `builtin_client`만 더한다.
- **google 내장 클라이언트는 캘린더만이다**(채택된 결정: 「구글 로그인은 유튜브·캘린더부터 열고 지메일·드라이브는 그 검증이 끝난 뒤 더한다」). 내장으로 로그인할 때 범위를 고르지 않으면 `calendar:write`, 다른 서비스를 고르면 입력 오류로 「내 OAuth 클라이언트로 로그인하라」고 안내한다. 허용 서비스 목록은 `builtin.go`에 둔다. → **2026-12-22 바뀜:** 비서 앱에 지메일·챗 로그인이 필요해 허용 목록에 `gmail`·`chat`을 더한다(F). 공용 앱을 모두에게 여는 것은 구글 검증 뒤라는 결정은 그대로다. 사용자 클라이언트의 기본(전부 write)은 그대로다.
- **`google-cli auth status --verify`가 드라이브 `about`을 부른다**(`internal/cli/auth/auth.go` `verifyToken`). 캘린더만 동의한 토큰이면 멀쩡해도 실패한다. 동의한 범위와 무관하게 토큰 갱신이 되는지로 판정한다.

### C. 공용 `pkg/oauthlogin` · github

- 새 독립 모듈 `pkg/oauthlogin`(`go.work`·`Makefile` `PKGS`·`scripts/release/clis.tsv`의 github 빌드 경로에 등록): 기기 코드 흐름, PKCE + 루프백 흐름, 갱신, 0600 토큰 파일, 파일 잠금. 엔드포인트는 인자로 받아 시험이 가짜 서버를 쓴다.
  - HTTP는 자기 전송 계층을 쓴다. `gitlab-cli --debug`는 `http.DefaultTransport`를 바꿔 응답 본문을 찍으므로, 기본 전송을 쓰면 토큰이 stderr에 나온다.
  - 기기 코드 폴링: `authorization_pending`은 계속, `slow_down`은 간격 +5초, `expired_token`·`access_denied`·`device_flow_disabled`는 까닭을 적은 오류.
- **토큰을 고르는 순서**(github·gitlab 같음): `--token`·환경 변수 → 프로필 `token` → 프로필 `oauth_token` → 로그인 토큰 파일. 기존 토큰 방식은 바뀌지 않는다. `token`이 있는 프로필로 로그인하면 그 토큰이 먼저라고 stderr에 알린다.
- **갱신은 로그인 토큰 파일로 돌 때만 스스로 한다.** 설정(`oauth_token`)으로 받은 토큰은 만료돼도 갱신하지 않고 인증 오류로 끝낸다 — 갱신하면 옛 쌍이 죽는데 새 쌍을 부른 쪽에 돌려줄 길이 없다. 파일로 돌 때는 잠금을 잡고 파일을 다시 읽은 뒤 갱신하고, 새 쌍을 저장한 다음에 쓴다.
- 설정 칸(프로필마다): `oauth_token`, `oauth_refresh_token`, `oauth_expires_at`, `client_id`, `builtin_client`.
- **`auth refresh`**: 한 번 갱신하고 새 쌍을 `auth export`와 같은 모양으로 낸다. 설정의 `oauth_refresh_token`을 쓰면 저장하지 않고 내기만 한다(갱신을 맡은 쪽이 부른다). 로그인 파일을 쓰면 저장도 한다.
- github 명령: `auth login`(기기 코드, `--scopes` 기본 `repo,workflow,read:org`, `--no-browser`, `--timeout`), `status`, `export`, `refresh`, `logout`. 주소와 사용자 코드는 stderr 첫 출력에 함께 낸다. github.com만 — 프로필 `host`가 있으면(Enterprise) `client_id`를 요구한다.
- 토큰을 쓰는 자리: 명령 파일들의 `api.NewClientWithBaseURL(cfg.Default.Token, cfg.Default.Timeout, cfg.Default.Host)`를 `cliutil.NewClient(cfg)` 하나로 바꾼다. 같은 줄이라 스크립트로 한 번에 바꾼다. `credential` 명령도 같은 토큰 고르기를 쓴다.
- 설정에 없는 프로필이라도 로그인 토큰 파일이 있으면 프로필로 친다. 로그인은 아직 없는 프로필 이름도 받는다.

### D. gitlab (C 뒤)

- 명령은 github과 같고 로그인만 PKCE + 루프백이다. `client_id`가 없으면 내장, 내장은 `https://gitlab.com`에만 쓴다. 자체 설치 GitLab은 그 서버에 등록한 `client_id`가 있어야 한다. 범위 기본은 `api write_repository`.
- 되돌아올 주소는 **`http://127.0.0.1:17171/callback`으로 고정**한다. 임의 포트가 되는지 문서에 없어 앱 등록 값과 글자까지 같게 둔다. 포트가 쓰이고 있으면 그렇게 적은 오류로 끝낸다.
- OAuth 토큰은 `Authorization: Bearer`로 보내야 한다. SDK `NewClient`는 `PRIVATE-TOKEN`만 쓰므로, `cliutil.NewClient(cfg)`가 OAuth 토큰일 때 go-gitlab `NewOAuthClient`를 SDK와 같은 옵션(호스트·시간 상한·재시도 2)으로 직접 만든다. SDK 변경은 없다. 명령 파일들의 `api.NewClient(cfg.Default.Host, …)`는 스크립트로 바꾼다.
- `scripts/release/clis.tsv`의 gitlab 빌드 경로에 `pkg/oauthlogin`을 더한다. `pkg/configsrc`도 빠져 있어(코드는 이미 쓴다) 함께 더한다.

#### D 보강 (2026-12-31, github 조각이 끝난 뒤의 코드로 다시 확인)

- **본보기는 `cli/github`이다**: `internal/config/oauth.go`(클라이언트·토큰 고르기, 토큰 파일)·`resolve.go`(`LoadProfile`·`TokenSource`), `internal/cli/auth/auth.go`, `cliutil/client.go`·`error.go`(종료 코드), `credential`, `internal/cli/auth_test.go`. 다른 CLI의 `internal/`은 import하지 못하므로 gitlab 안에 같은 모양으로 쓴다. 환경 변수는 `GITLAB_CLI_CLIENT_ID`, 토큰 파일은 `~/.gitlab-cli/tokens/<프로필>.json`이다.
- **로그인은 `pkg/oauthlogin` `Client.PKCE`를 그대로 쓴다** — `ListenAddr: 127.0.0.1:17171`, `Path: /callback`. 엔드포인트는 프로필 host의 `/oauth/authorize`·`/oauth/token`.
- **빈 host**: 로그인할 때 프로필에 host가 없으면 `https://gitlab.com`으로 본다. 그렇게 만든 로그인 프로필은 설정에 항목이 없어도 API 명령과 `credential`에서 gitlab.com으로 돈다. host도 로그인도 없는 프로필의 지금 동작은 바꾸지 않는다.
- **토큰은 발급한 서버로만 보낸다** — 토큰 파일의 host가 프로필 host(`--host`·환경 변수로 덮은 값 포함)와 다르면 그 토큰을 쓰지 않는다.
- **OAuth API 클라이언트도 `--debug`에 찍혀야 한다** — `--debug`는 `http.DefaultTransport`를 바꾸므로 API 호출은 그 전송을 타고, 토큰 교환·갱신은 `pkg/oauthlogin`의 자기 전송을 타서 찍히지 않는다.
- 치환 대상은 `api.NewClient(cfg.Default.Host, cfg.Default.Token, cfg.Default.Timeout)`을 부르는 명령 파일 전부다. `cliutil/debug_test.go`의 호출은 시험이라 그대로 둔다.
- 내장 id는 비운 채 끝낸다. 그동안은 자기 GitLab 앱의 `client_id`로만 로그인된다.

### E. ga4 (C 뒤) — #606ca322

원문은 go-mcp-server 계획 `/Volumes/Develop/workspace/devtools/go-mcp-server/docs/tasks/20261222-config-auth.md` 「결정 3」에서 왔다. 구글 문서는 GA4 Data API를 사용자 계정으로도 인증한다고 적는다(범위 `analytics.readonly`). 데스크톱 앱 로그인으로 되는지와 범위의 검증 등급은 확인하지 못했다 — 앱 등록 뒤에 잰다.

- **SDK는 바꾸지 않는다.** `pkg/ga4` `Options.HTTPClient`를 주면 인증된 클라이언트를 통째로 대신하므로, 액세스 토큰을 붙이는 HTTP 클라이언트를 CLI가 만들어 넘긴다. Data·Admin·`api` 명령이 모두 그 클라이언트를 쓴다.
- 로그인은 C의 `pkg/oauthlogin`(PKCE + 루프백, 임의 포트)을 쓴다. 구글은 `access_type=offline`·`prompt=consent`와, 사용자 클라이언트일 때 `client_secret`이 필요하다. 모듈에 그 자리가 없으면 이 조각이 더한다. 범위는 `analytics.readonly` 하나로 고정한다.
- 설정 칸(프로필마다, `default`에도): `client_id`, `client_secret`, `refresh_token`, `builtin_client`. 클라이언트 JSON 파일 칸은 두지 않는다. 프로필은 지금 규칙대로 `default.*`를 물려받지 않는다.
- **연결을 고르는 순서**: `--credentials-file`·환경 변수 → 프로필 `credentials_file` → 프로필 `refresh_token` → 로그인 토큰 파일(`~/.ga4-cli/token(-프로필).json`) → ADC. 서비스 계정을 쓰던 프로필은 그대로다. `credentials_file`이 있는 프로필로 로그인하면 그 파일이 먼저라고 stderr에 알린다. 로그인한 프로필에서 ADC로 돌아가려면 `auth logout`을 한다.
- 명령: `auth login`(`--builtin-client`·`--no-browser`·`--timeout`·`--print-refresh-token`) · `status` · `export` · `logout`. `status`에는 공통 칸에 더해 `authMethod`(`service_account`·`login`·`adc`)를 둔다. 구글 갱신 토큰은 갱신해도 남으므로 `auth refresh`는 없다.
- 설정에 없는 프로필이라도 로그인 토큰 파일이 있으면 프로필로 친다.

#### E 남은 것 — 시험 보강 (#606ca322)

로그인 코드는 #f300f3d1 `9c38811`이 넣었다. 그 결정으로 위 규칙 가운데 `client_id`·`client_secret` 칸, 자기 OAuth 클라이언트 로그인, 내장 id(`builtin.go`)는 하지 않는다. 로그인이 거치는 서비스 이름이 하이브 클라우드이므로, 구글 로그인을 설명하는 도움말·오류 글에는 그 이름을 쓴다(공통 계약 7의 예외). 남은 것은 가짜 서버 시험이다.

- 한 설정에 서비스 계정 파일 프로필·로그인 프로필이 있고 ADC도 잡혀 있을 때, 프로필마다 자기 자격으로 API를 부른다. 자격이 바뀌면 시험이 실패해야 한다.
- 로그인·로그아웃 앞뒤로 설정 파일과 다른 프로필의 토큰 파일 내용이 그대로다.
- 로그인 토큰으로 Data API(보고서)·Admin API(계정 요약)·`api` 명령이 모두 그 계정의 토큰을 보낸다.

### F. youtube · google · msgraph 프로필 (A·B 뒤) — #46ddd244

요구(사람 2026-12-22, 그대로): 「같은 계정은 아니야 앱마다 다를수있어 그레서 프로필이 있는거잖나 mcp 설정에 있어 이해하냐?」

**지금**(코드 확인, develop `d1ab7b0`): youtube에는 `profiles.<이름>`이 있다(`internal/config/client.go` `applyProfile`). google·msgraph는 `--profile`이 토큰 파일 이름만 바꾸고, 설정의 토큰을 어느 프로필에나 쓴다. `auth builtin`(설정을 읽지 않는 준비 여부)은 youtube에만 있다.

셋 다 끝났다(#46ddd244). 아래 규칙은 셋이 같고, 「다시 로그인한 토큰」만 google·msgraph에 있다.

- **google 내장 클라이언트의 지메일·챗**: `BuiltinServices`에 `gmail`·`chat`을 더한다. 범위를 고르지 않은 기본은 `calendar:write` 그대로다 — 지메일·챗은 `--services`나 `scopes`로 고를 때만 동의를 받는다. 드라이브·킵은 계속 입력 오류다. 시험: 내장·사용자 클라이언트 각각 `--services gmail,chat`으로 로그인하면 인가 주소에 두 서비스의 범위가 있고, `auth export`의 값을 `GOOGLE_CLI_CONFIG_DATA`의 프로필에 넣어 빈 홈에서 지메일·챗 명령이 된다.

세 CLI가 같은 규칙을 쓴다. 파일로 읽든 `*_CLI_CONFIG_DATA`로 받든 같다.

- **칸** — 공통 `client_id`, `client_secret`, `refresh_token`, `builtin_client`. youtube·google은 `client_secret_file`, google은 `scopes`, msgraph는 `tenant`·`scopes`를 더한다. msgraph도 프로필 안에서는 `refresh_token`이다(`auth.refresh_token`은 `default` 구획의 짝으로 남는다). `timeout`·`output`·`agent`는 프로필에 두지 않는다.
- **클라이언트 물려받기** — 항목에 클라이언트 칸(`client_id`·`client_secret_file`·`builtin_client: true`)이 하나라도 있으면 `default`의 클라이언트·`tenant`·`scopes`를 쓰지 않고 항목의 것만 쓴다. 없으면 `default`의 것을 쓰되 항목에 적은 `tenant`·`scopes`가 이긴다. 까닭: `default.scopes`에 지메일이 있으면 내장 프로필의 캘린더 로그인이 입력 오류가 되고, 회사 `tenant`가 개인 계정 프로필에 섞인다.
- **토큰은 물려받지 않는다** — `default` 구획의 토큰은 프로필 `default`의 것이다. 예외 하나: `default.profile`에 적힌 이름은 `profiles`에 항목이 없으면 그 토큰을 쓴다(지금 `default.profile: work`와 토큰을 함께 적은 설정이 그대로 돌아야 한다). `--profile`·환경 변수로 고른 다른 이름에는 쓰지 않는다. youtube도 이 예외를 따르게 고친다.
- `profiles.default`가 있으면 그 항목이 `default` 구획보다 먼저다.
- **덮는 순서** — 플래그 > 환경 변수 > 고른 프로필 항목 > `default` 구획.
- **없는 프로필** — 설정에 `profiles` 구획이 있을 때만 가른다(없으면 지금의 인증 오류 그대로). `profiles` 항목도, 토큰 파일도, 위 예외도, 환경 변수로 준 토큰도 없는 이름이면 토큰이 필요한 명령(API 명령·`auth export`·`auth status --verify`)은 입력 오류로 끝나고 요청을 보내지 않는다. 오류에는 고른 이름과 설정에 있는 이름만 적는다. `auth login`은 새 이름을 받고, `auth status`는 `tokenSource: none`으로 답하고, `auth logout`은 지금 그대로다. 항목은 있는데 토큰이 없으면 지금의 「로그인되어 있지 않습니다」 인증 오류다.
- **준비 여부** — google·msgraph에 youtube와 같은 `auth builtin`(`builtinClientReady`, 설정·네트워크를 읽지 않는다)을 더한다. 프로필별 상태는 `auth status --profile`이 답한다.
- **표시** — `config show`는 고른 프로필의 합쳐진 값을 지금처럼 가려서 낸다. `config init`은 `profiles` 구획을 지우지 않는다.
- **다시 로그인한 토큰** — google은 설정에 토큰이 있는 프로필에서 다시 로그인하면 토큰 파일이 이긴다. 토큰 파일에 설정 토큰의 지문을 적어 두고, 설정 값이 그대로인 동안 `auth status`가 `refreshTokenRotated: true`, `auth export`가 새 토큰을 낸다. 설정의 토큰을 바꾸면 다시 설정이 이긴다.
- **youtube도 같은 규칙으로 맞춘다**(#f3651331). 자기 클라이언트 로그인과 하이브 클라우드 로그인 모두에 걸린다. 지문은 토큰을 갱신해 다시 저장해도 남아야 한다 — 빠지면 갱신 한 번 뒤 옛 설정 토큰으로 돌아간다. 이긴 파일 토큰의 클라이언트는 그 파일에 적힌 것이다. 지문이 없는 기존 토큰 파일은 지금처럼 설정에 진다. `YOUTUBE_CLI_CONFIG_DATA`로 설정을 받는 중에는 지금처럼 파일을 쓰지 않는다.
- msgraph의 회전 토큰은 지금처럼 그 프로필의 토큰 파일에 두고, 비교하는 설정 토큰도 그 프로필의 것이다.

**완료 기준**: 가짜 OAuth·API 서버 시험에서 —
- 한 설정의 프로필 셋(내장 로그인·자기 클라이언트·`default`)이 각각 자기 클라이언트와 토큰으로 요청한다. 파일 설정과 `*_CLI_CONFIG_DATA`에서 같다.
- 한 프로필의 로그인·갱신이 다른 프로필의 토큰 파일을 바꾸지 않는다.
- 없는 프로필은 요청 0번으로 끝난다. `profiles` 항목 없이 토큰 파일만 있는 지금 프로필과 `default.profile` + `default` 토큰 설정은 그대로 된다. 있던 시험은 고치지 않고 통과한다.
- 출력·오류 글에 어느 프로필의 토큰도 없다(`auth export` 결과 제외).
- 각 CLI README와 설정 예시에 이름과 규칙이 있다. `make build vet test`가 통과한다.

### G. google 릴리스 — 두 판

**(가) id가 빈 판 — 먼저 낸다.** 프로필별 계정, 자기 클라이언트 로그인, 다시 로그인한 토큰은 공용 앱 id 없이 된다. id가 없으니 「모두에게 여는 것은 검증 뒤」 결정과 부딪히지 않고, google-mcp 릴리스(go-mcp-server #4c855e11)가 이것만 기다리면 된다. 차례는 아래 3(릴리스)과 같고, 확인은 Release에서 받은 실행 파일의 `auth builtin`이 `builtinClientReady: false`인 것과 `auth status`에 `refreshTokenRotated`가 있는 것이다.

**(나) id가 든 판 (구글 앱 등록 뒤) — #085220e2.**

id가 든 판을 내면 누구나 그 앱으로 로그인할 수 있다. 공용 앱은 구글 검증 뒤에 연다는 사람 결정(#029a3172)이 있어, 등록 직후가 아니라 **검증 뒤**에 낸다. 차례:

1. **교환 확인(릴리스 전)** — id를 커밋하지 않고 `go build -ldflags "-X …/cli/google/internal/config.BuiltinClientID=<id>"`로 만든 로컬 실행 파일로 재본다. 앱의 테스트 사용자 계정으로 사람이 동의 화면을 누르고, 비밀 없이 교환·갱신되는지 본다. 구글이 거절하면 비밀을 넣지 않고 #029a3172에 올린 뒤 멈춘다.
2. **id 커밋** — `cli/google/internal/config/builtin.go`의 `BuiltinClientID` 한 줄. 검증된 범위가 `BuiltinServices`(calendar·gmail·chat)보다 좁으면 그 목록도 맞춘다. `fix`가 아니라 `feat(google)`로 적는다. main에 붙는 순간 나가므로 검증 전에는 develop에도 두지 않는다 — 다른 CLI를 릴리스할 때 함께 나간다.
3. **릴리스(사람 허락 뒤)** — `develop`을 `main`에 ff로 병합·push하면 `release.yml`이 태그와 Release를 만든다. 바뀐 CLI가 모두 나간다. 2026-12-22에 `scripts/release/plan.sh`로 잰 값은 github 0.12.0 · google 0.2.0 · msgraph 0.2.0 · youtube 0.4.0이다. google만 내는 길은 없다 — `workflow_dispatch`도 main의 코드로 돈다. 내기 직전에 다시 잰다.
4. **확인** — Release에서 받은 실행 파일의 `auth builtin`이 `builtinClientReady: true`. Homebrew 탭은 `scripts/release/tap-sync.sh google`로 커밋하고 push는 3의 허락에 함께 묻는다.

## 완료 기준 (조각 공통)

가짜 OAuth·API 서버로 가르는 시험 코드가 있고 `make build vet test`가 통과한다.

- 내장 id가 비면 지금 동작·오류가 그대로이고 `builtinClientReady`가 false다. 채우면 사용자 클라이언트 없이 로그인되고, 둘 다 있으면 사용자 것이, `--builtin-client`면 내장이 쓰인다.
- 인가 주소에 `code_challenge`(S256)가 있고 교환 요청의 `code_verifier`가 짝이 맞는다. 내장 클라이언트의 요청에는 `client_secret`이 없다.
- 로그인 → `auth export`의 값만 설정 내용 환경 변수에 넣고 빈 홈에서 API 명령이 된다. 홈에 파일이 생기지 않는다(msgraph 제외).
- 성공·실패·`--debug` 어느 출력에도 토큰·인가 코드·verifier가 없다(내보내는 명령의 결과 제외).
- github·gitlab: 설정으로 준 만료 토큰은 갱신 요청이 0번이다. 로그인 파일은 두 프로세스가 동시에 불러도 갱신이 한 번이다. 기존 `token` 방식의 요청 헤더가 바뀌지 않는다.

## 사람만 할 수 있는 것 (하이브 논의 세션이 묻는다 — 이 코드는 기다리지 않는다)

앱 등록. 등록할 때 맞춰야 하는 값: GitHub은 기기 코드 흐름 켜기, GitLab은 비기밀(public) 앱 · 되돌아올 주소 `http://127.0.0.1:17171/callback` · 범위 `api`·`write_repository`, 구글은 데스크톱 앱, Azure는 공용 클라이언트 · `http://localhost`. 등록 뒤 구글이 비밀 없이 토큰을 주는지 한 번 재고, 거절하면 #029a3172에서 다시 정한다.

## 범위 밖

- 래퍼(go-mcp-server #df5af70b), 앱 등록, 내장 id 채우기, `main` 병합·릴리스(끝난 뒤 사람 허락).
- youtube·google·msgraph의 루프백 코드를 `pkg/oauthlogin`으로 합치기 — 동작은 같고 A·B를 C 뒤로 세우게 된다. 묶음이 끝난 뒤 정리로 다룬다.

## 진행 상태

- [x] A youtube — #d097d199 `6fafef9`
- [x] B google · msgraph — #e2003685 `d1ab7b0`
- [x] C pkg/oauthlogin · github — #330d3c7d `fd5928e`·`a51e4b5`
- [ ] D gitlab — #5fe55b3c, 2026-12-28 사람 승인으로 다시 연다
- [x] E ga4 — #606ca322 대신 #f300f3d1 `9c38811`(하이브 클라우드 로그인, `cli/ga4/v0.5.0`). 자기 OAuth 클라이언트 로그인은 만들지 않았다. 시험 보강은 「E 남은 것」(#606ca322)
- [x] F google 프로필 · 내장 지메일·챗 — #46ddd244 (「없는 프로필」 입력 오류는 설정에 `profiles` 구획이 있을 때만 — 구획이 없으면 지금의 인증 오류)
- [x] F youtube · msgraph 프로필 — 범위를 좁히기 전에 #46ddd244의 프로필 커밋으로 끝냄
- [x] G(가) id가 빈 google 판 릴리스 — #5c32f91a `cli/google/v0.2.0`(github 0.12.0 · msgraph 0.2.0 · youtube 0.4.0과 함께)
- [ ] G(나) google 내장 id 릴리스 — #085220e2, 구글 앱 등록·검증(사람)과 릴리스 허락을 기다린다
