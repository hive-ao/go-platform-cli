# google·youtube·ga4 — `auth login --return-to`

할일 #f48f842d. 상태: 계획 끝, 구현 전.

**계약의 정본은 하이브 저장소** `/Volumes/Develop/workspace/devtools/hive/docs/tasks/20261231-cli-login-same-browser.md` 「흐름」·「계약 › CLI」·「계약 › 클라우드」의 start 줄이다. 읽기만 한다. 이 문서는 이 저장소에서만 정한 것을 적고, 어긋나면 정본이 이긴다.

## 확인한 사실 (2026-12-31)

- 하이브 클라우드 로그인은 세 CLI 모두 `pkg/oauthlogin`의 `Cloud.Login`을 지난다. google·youtube는 `internal/login/login.go`의 `Cloud`를 거치고, ga4는 `internal/cli/auth/auth.go`에서 바로 부른다. ga4에는 자기 클라이언트 로그인이 없다.
- 지금 클라우드(hive-cloud `main`)는 https `return_to`를 400 `bad_return_to`로 거절한다(`apps/cloud/src/auth/google-connect.ts`).
- 윈도우 분기가 없는 `OpenBrowser`는 `pkg/oauthlogin`의 것뿐이고 ga4만 쓴다. google·youtube는 자기 것에 `rundll32`가 이미 있다.
- 세 CLI에는 SKILL.md가 없다. 문서는 README다.
- `CloudError.Class()`는 400을 `invalid_argument`·종료 코드 3으로 준다.

## 정한 것

- **공용 자리** — 돌아올 주소 검사, 알리는 줄, `unsupported` 판정은 `pkg/oauthlogin`에 한 벌로 둔다. CLI에는 플래그와 넘기는 코드만 둔다. 지금 `Cloud.Login`의 시그니처와 동작은 바꾸지 않는다(있는 시험이 그대로 통과해야 한다). 새 입구의 모양은 작업자가 정한다.
- **주소 검사** — `https`, 호스트 있음, 계정 정보·조각 없음. 쿼리는 그대로 보낸다. 플래그를 빈 값으로 준 것도 오류다. 요청을 보내기 전에 가르고, 세 CLI 모두 지금의 인자 오류(`invalid_argument`, 종료 코드 3)로 낸다.
- **자기 클라이언트 로그인**(google·youtube)에 `--return-to`를 주면 인자 오류다. 루프백도 열지 않는다. `--builtin-client`를 함께 주면 된다.
- **알리는 줄** — stderr에 한 줄 JSON 하나. 루프백이 콜백을 받을 수 있게 된 뒤에 찍는다. 동의 주소 안내는 찍지 않고 브라우저도 열지 않는다. `--no-browser`가 있든 없든 같다.
- **`login_url`이 없는 응답**은 지금의 `bad_response`다. `google_url`로 대신하지 않는다.
- **`unsupported`** — `--return-to`를 준 로그인에서 400 `bad_return_to`일 때만 찍는다. 그 뒤 오류는 지금 길로 나가 종료 코드 3이 된다.
- **`auth builtin`의 `webReturn: true`** 는 로그인이 준비되지 않았거나 클라우드에 닿지 않아도 싣는다. 이 판이 플래그를 안다는 뜻이지 클라우드 상태가 아니다.
- **기다리는 시간**은 바꾸지 않는다. 부르는 쪽이 `--timeout`으로 준다.
- **가짜 클라우드**(`cloudtest`)는 https `return_to`에 `google_url` 없이 `login_url`을 답하고, 돌아갈 주소의 기존 쿼리를 지키며, https를 거절하는 옛 클라우드도 흉내 낸다. 돌아온 `login_id`·`ticket`을 루프백에 넘기는 것은 시험이 한다(실제로는 데몬이 한다).

## 완료 기준

- 세 CLI 각각: `--return-to` → stderr의 `web_login` 줄 → 그 `callback`에 `login_id`·`ticket` 도착 → 토큰 저장. 클라우드가 받은 `return_to`는 준 주소 그대로다. 브라우저는 열리지 않는다.
- 거부(`error=denied`), 옛 클라우드(`unsupported`), https가 아닌 주소·계정 정보·조각·빈 값, 자기 클라이언트 로그인이 각각 갈린다. 인자 오류는 클라우드 요청이 0번이다.
- `login_id`가 다른 콜백은 404이고 로그인은 계속 기다린다.
- stdout·stderr에 `secret`·verifier·ticket·토큰이 없다(`--print-refresh-token`의 결과는 예외).
- `auth builtin`에 `webReturn: true`가 있고 옛 칸은 그대로다.
- `--return-to`가 없는 로그인의 있던 시험을 고치지 않고 통과한다.
- `pkg/oauthlogin`의 `OpenBrowser`가 윈도우에서 `rundll32 url.dll,FileProtocolHandler <주소>`를 고르는 것을 시험이 가른다.
- 세 README에 `--return-to`와 `webReturn`이 있다.
- 저장소 루트 `make build vet test` 통과.

배포 뒤(계획자가 잰다): 릴리스된 세 실행 파일의 `auth builtin` 답에 `webReturn: true`가 있다.

## 릴리스 (계획자 몫)

허락은 결정 `2135d315`(사람 2026-12-31 21:48)로 받았고, **google·youtube·ga4에, 이 변경에 한한다.** 차례는 hive-cloud 운영 배포 다음, go-mcp-server 릴리스 앞이다.

- 🔴 `main`에 그냥 push하면 github-cli도 함께 나간다. github-cli도 `pkg/oauthlogin`으로 빌드돼 `plan.sh`가 고르기 때문이다. 허락에 없는 CLI다.
- 셋만 내는 길: `main`으로 올리는 마지막 커밋 제목에 `[skip ci]`를 넣어 자동 실행을 막고, `release` 워크플로를 CLI 이름으로 세 번(google·youtube·ga4) 돌린다. github-cli는 다음에 `main`이 자동으로 릴리스될 때 나간다. 이 길은 아직 돌려 보지 않았다.
- 내기 직전에 `scripts/release/plan.sh`와 `git log origin/main..develop`으로 다른 변경이 섞였는지 다시 잰다. 섞였으면 사람에게 묻는다.

## 범위 밖

msgraph, 자기 클라이언트로 하는 구글 로그인, google·youtube의 `OpenBrowser` 합치기, hive-cloud·go-mcp-server·하이브 변경.
