# CHANGELOG

## 2026-12-31
- google-cli·youtube-cli·ga4-cli: `auth login --return-to` — 구글 로그인을 다른 기기의 브라우저에서 끝냄, `auth builtin`에 `webReturn`, ga4-cli가 윈도우에서 브라우저를 엶. 상세는 changelog/20261231.md

## 2026-12-25
- youtube-cli: 설정 토큰이 있는 프로필에서 다시 로그인하면 새 토큰을 씀(`auth status`의 `refreshTokenRotated`, `auth export`가 새 값). 상세는 changelog/20261225.md

## 2026-12-24
- gitlab-cli: `group|instance variable list`, `project|group|instance variable protect`, `project protected-tag list|add` 추가, `--debug`가 CI 변수 값·토큰을 가림. 상세는 changelog/20261224.md

## 2026-12-23
- google-cli: 구글 광고 조회(`ads accounts·campaigns·report·query`) 추가 — 고치기 호출은 허용 목록으로도 나가지 않는다. 로그인은 `--services ads`. 상세는 changelog/20261223.md
- google-cli: 문서·스프레드시트·프레젠테이션·할일·연락처·설문지·미트·서치콘솔(조회) 명령과 `api --api` 대상 추가, 동의하지 않은 서비스는 다시 로그인 안내. `tasks delete`·`meet create --access open`은 허용 목록. 상세는 changelog/20261223.md
- google-cli·youtube-cli·ga4-cli: 키·클라이언트 ID 없이 하이브 클라우드로 로그인·갱신(공용 `pkg/oauthlogin`). 내장 데스크톱 클라이언트 길은 걷어 내고 `builtin_client`는 이 로그인을 뜻한다. ga4-cli에 `auth` 명령 신설. 상세는 changelog/20261223.md

## 2026-12-22
- google-cli: 내장 클라이언트로 지메일·챗 로그인, 설정 토큰이 있는 프로필에서 다시 로그인한 토큰이 `auth export`로 나감(`refreshTokenRotated`). 상세는 changelog/20261222.md
- youtube-cli·google-cli·m365-cli: 설정 `profiles.<이름>`마다 클라이언트·토큰, google·m365 `auth builtin`. `profiles`가 없는 이름을 고르면 입력 오류. 상세는 changelog/20261222.md
- youtube-cli: 로그인 PKCE·내장 OAuth 클라이언트 자리(id는 비어 있음), `auth export`·`auth builtin`·`login --builtin-client/--print-refresh-token`, 설정 `refresh_token`·`client_id`·`profiles:`(파일 없이 실행). 상세는 changelog/20261222.md
- google-cli·m365-cli: 내장 OAuth 클라이언트 자리·`builtin_client`·준비 여부 조회, google `auth export`. 상세는 changelog/20261222.md
- github-cli: `auth login|status|export|refresh|logout` — OAuth 기기 코드 로그인(공용 모듈 `pkg/oauthlogin` 신설). `token` 방식은 그대로, 내장 client_id는 비어 있다. 상세는 changelog/20261222.md

## 2026-12-11
- dooray-cli: `messenger message list <channel-id>` 신설(채널·스레드 메시지 읽기, `--size/--before/--after/--since`). SDK `pkg/dooray` 메시지 조회(551d5bf22, 아직 태그 없음 — 의존은 임시 pseudo-version). 새 판 릴리스는 SDK 태그 뒤. 상세는 changelog/20261211.md
- release 마무리: 맥 `~/.local/bin`의 dooray-cli v0.10.1·gitlab-cli v0.15.1·github-cli v0.11.1 교체(SHA256 대조, 직전 판 `*.prev`)와 탭 formula 3개 push. 상세는 changelog/20261211.md
- release: 삭제 명령 대상 대조·id 형식 검증 고침(afc474a)이 든 dooray-cli v0.10.1·gitlab-cli v0.15.1·github-cli v0.11.1 릴리스, 리눅스 기계 교체(맥·탭 formula는 남음). 상세는 changelog/20261211.md
- release 마무리: 맥 `~/.local/bin`의 dooray-cli v0.10.0·gitlab-cli v0.15.0·github-cli v0.11.0 교체(SHA256 대조, 옛 판 `*.prev`)와 탭 formula 3개 push. 상세는 changelog/20261211.md
- release: 삭제 명령이 든 dooray-cli v0.10.0·gitlab-cli v0.15.0·github-cli v0.11.0 릴리스(run 48702124836). 상세는 changelog/20261211.md
- gitlab-cli·github-cli: 댓글 삭제 명령 5개(`comment delete`·`issue comment delete`·`discussion delete` / `issue comment delete`·`pr comment delete`·`pr review delete`) — 가드로 기본 막힘. 상세는 changelog/20261211.md
- release: 비서 앱 CLI 7개 v0.1.0 Release·탭 formula·brew install 완료 — brave go.mod tidy, telegram 교차 빌드는 대상을 하나씩. 상세는 changelog/20261211.md
- release: clis.tsv msgraph 행 4열로, apple 행 targets(darwin만) 추가, output-diff/msgraph.sh 삭제 — 비서 앱 CLI 7개 첫 릴리스 준비. 상세는 changelog/20261211.md

## 2026-12-10
- release: 릴리스에 tar.gz·deb·rpm·brew formula·SHA256SUMS와 CLI별 빌드 대상(clis.tsv targets 열) — package.sh·tap-sync.sh, 옛 Release는 다시 빌드하지 않는다. 상세는 changelog/20261210.md
- pkg/openmeteo(새 모듈)·weather(새 CLI `weather-cli`): Open-Meteo 읽기 전용 — forecast·air·history·geocode·범용 api·auth status. 키 없이 무료 주소, 선택 apikey면 상업 주소. --place 지오코딩, 기본 위치 비출력, attribution(CC BY 4.0), 429 quota. 상세는 cli/weather/docs/design.md.
- notion-cli: database update의 형 바꾸기(--change-type)·선택지 빼기(--remove-option)도 허용 목록으로 막고 확인 문구를 하는 일에 맞춘다. 상세는 changelog/20261210.md.
- msgraph(`m365-cli`)·pkg/msgraph: 새 CLI — Microsoft Graph로 메일·캘린더·To Do·OneDrive·OneNote와 범용 `api`. OAuth 루프백+PKCE, 회전한 리프레시 토큰을 호출 전에 저장. 삭제 없음, 보내기·초대 응답·공유 링크·덮어쓰기는 허용 목록. 상세는 `changelog/20261210.md`.
- pkg/brave(새 모듈)·brave(새 CLI `brave-cli`): Brave Search API 읽기 전용 — 웹·뉴스·이미지·동영상 검색, 자동완성, 맞춤법, 요약, 지역 장소, 범용 `api`(GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가), `auth login|status|logout`. 호출 한도 429는 quota 오류(종료 코드 5). 토큰은 `BRAVE_CLI_TOKEN`·`BRAVE_CLI_CONFIG_DATA`·설정 파일. 상세는 `changelog/20261210.md`.
- apple(새 CLI `apple-cli`): 맥의 메일·메모·캘린더(osascript JXA, cgo 없음)·iCloud 드라이브 읽기·쓰기, `auth login|status|logout`·`verify`(맥 권한 안내). `mail send`·`drive get|put --force`는 허용 목록, 삭제 없음, 맥이 아니면 `mac_only`. 상세는 `changelog/20261210.md`.
- telegram: 새 CLI `telegram-cli` + `pkg/telegram` — 봇 API(보내기·편집·파일·updates·웹훅·채팅 정보)와 사용자 계정 API(MTProto/gotd — 대화·메시지·검색·연락처), `auth login`, 범용 `api`. 보내기 간격·FLOOD_WAIT 대기, `bot delete`·`auth logout`은 허용 목록. 상세는 `changelog/20261210.md`.

- pkg/google(새 모듈)·cli/google(`google-cli`, 새 CLI): 구글 워크스페이스 지메일·챗·캘린더·드라이브·킵. OAuth 루프백+PKCE, 서비스별 동의 범위, 삭제·메일/챗 보내기·휴지통 비우기·링크 공유·알림 일정은 허용 목록. 상세는 `changelog/20261210.md`.

## 2026-12-09
- 저장소를 공개로 바꾸고 MIT 라이선스(`LICENSE`)를 넣는다. 릴리스는 이 저장소 Release(`cli/<이름>/vX.Y.Z`)에만 올린다 — garble 빌드·hive-releases 업로드·문자열 점검·출력 대조(`check-strings.sh`·`output-diff/`·`local-public.sh`)와 `clis.tsv`의 prefix·gogarble·heavy·deny 열을 걷어 냈다. 태그·자산 이름은 그대로. hive-releases의 기존 릴리스는 남긴다.

## 2026-11-28
- gitlab: `mr merge --remove-source-branch`를 가드에서 뺀다 — 허용 목록 없이 병합 후 소스 브랜치를 지운다. github: `pr merge --delete-branch`(새 플래그) — 병합 후 head 브랜치를 지운다(같은 저장소 브랜치만). 상세는 `changelog/20261128.md`.

## 2026-11-26
- pkg/mariadb·mariadb: `ALTER`를 허용 목록으로 열 수 있게 한다(`Openable`에 ALTER) — 사람이 `allow.yaml`에 `query ALTER`를 넣으면 스키마 변경 한 문장을 보낸다. 안의 `DROP`은 따로 열어야 한다. 상세는 `changelog/20261126.md`.

## 2026-11-22
- pkg/configsrc(새 모듈)·gitlab·github: 설정 파일 내용을 env `GITLAB_CLI_CONFIG_DATA`·`GITHUB_CLI_CONFIG_DATA`로 받는다 — 있으면 설정 파일(`--config` 포함)을 읽지 않는다. 상세는 `changelog/20261122.md`.
- aws·cloudflare·dooray·ga4·grafana·kafka·mariadb·slack·sonar·youtube: 같은 방식으로 `<NAME>_CLI_CONFIG_DATA`를 받는다. env가 있으면 설정 저장 명령은 2로 거절한다. 상세는 `changelog/20261122.md`.

## 2026-11-12
- pkg/output: 사람용 출력이 `json.RawMessage`·`[]byte`를 받으면 들여쓴 JSON으로(JSON이 아니면 텍스트 그대로) 찍는다 — 각 CLI `api` 명령이 바이트 배열 `[123 34 …]`를 찍던 결함. 상세는 `changelog/20261112.md`.
- scripts/release: 로컬(macOS bash 3.2) 릴리스 결함 수정 — 빈 배열 `flags`·`pflags` unbound, plan.sh 버전 계산의 `git log | grep -q` SIGPIPE. 상세는 changelog/20261112.md.
- aws: 값 노출 거름 보강 F3 — `ec2 describe-launch-template-versions`·`autoscaling describe-launch-configurations`(UserData) 차단. 상세는 changelog/20261112.md.
- aws·gitlab·cloudflare-cli: 값 노출 거름 보강 — userData·terraform state·secure files·터널 토큰, cloudflare `client/v4` 접두 우회 차단. 상세는 changelog/20261112.md.
- slack: api 메서드 이름 형식 검사 — 정책 거름이 SDK 검증에 기대지 않는다. 상세는 changelog/20261112.md.
- rawapi·gitlab: 값 노출 거름 보강 — .json 접미 우회 차단, 스케줄·파이프라인 변수 경로 추가. 상세는 changelog/20261112.md.
- cloudflare·ga4·youtube·slack: `api` 명령 — `pkg/rawapi` + SDK `Raw`(slack은 `Call`을 조회 메서드 목록으로 거름). 조회 그대로, 쓰기는 허용 목록, DELETE는 늘 막는다. 상세는 `changelog/20261112.md`.
- dooray: `api` 명령 — `pkg/rawapi` + SDK `Raw`(pkg/dooray v0.10.0). GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록 `api <METHOD>`, DELETE는 늘 막는다. 상세는 `changelog/20261112.md`.
- grafana·sonar: `api` 명령 — `pkg/rawapi` + SDK `Raw`(grafana v0.4.0·sonarqube v0.2.0). GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록 `api <METHOD>`, DELETE는 늘 막는다. dooray는 Raw가 든 SDK 태그가 아직 없어 빠졌다. 상세는 `changelog/20261112.md`.
- github·gitlab: `api` 명령이 `pkg/rawapi` 위에서 `-X`·`--input`으로 POST·PUT·PATCH를 허용 목록(`api <METHOD>`)으로 열고 DELETE는 늘 막는다. gitlab `api`는 새 명령, CI 변수·트리거 경로는 GET도 막는다. 상세는 `changelog/20261112.md`.
- aws: 타입 명령에 없는 `<서비스> <작업>`을 공식 aws CLI v2로 바이패스한다(예: `ec2 describe-security-group-rules`) — aws-ro-cli 프로필 키만 쓰고 `~/.aws`·`AWS_*`는 자식에게 안 간다. 조회 작업만 통과, 쓰기는 `allow.yaml`, 값 노출 작업은 늘 `not_allowed`(종료 코드 7). 상세는 `changelog/20261112.md`.
- pkg/rawapi: CLI `api` 명령의 공용 코어(새 모듈) — `-X`·`-f`·`--input` 파싱, 메서드 게이트(GET·HEAD 통과, DELETE 늘 거부, 그 밖은 allow.yaml `api <METHOD>`), 값 노출 경로 매칭, 이름 기반 게이트(slack용). CLI 연결은 다음 조각. 상세는 `changelog/20261112.md`.

## 2026-11-11
- github: `file get`이 1MB 넘는 파일도 읽는다 — contents API가 `encoding: none`을 주면 원문 내려받기로 재조회. SDK pkg/github v0.10.1. 상세는 `changelog/20261111.md`.

## 2026-11-06
- github·gitlab: 병합(`pr merge`·`mr merge`)을 허용 목록 가드에서 뺐다 — `git revert`로 되돌릴 수 있고 이력을 지우지 않는다. 확인 프롬프트는 남는다. gitlab `mr merge --remove-source-branch`만 브랜치를 지우므로 기본으로 막는다. gitlab `mr merge`는 기본이 fast-forward — 프로젝트 `merge_method`가 `ff`가 아니면 아무것도 바꾸지 않고 실패하며, `--allow-merge-commit`으로 머지 커밋을 허용한다. github `pr merge`도 기본이 fast-forward(base ref를 PR head로 옮김, `--merge-method ff|merge|squash|rebase`, SDK pkg/github v0.10.0) — base가 앞서 있으면 리베이스를 안내하고 실패하며 ff에서 `--commit-title`·`--commit-message`는 거부한다. 상세는 `changelog/20261106.md`.

## 2026-11-05
- mariadb: 설정 파일(`~/.mariadb-cli/config.yaml`, `--config`·`--profile`·`MARIADB_CLI_PROFILE`)에서 접속값을 읽는다. 우선순위 플래그 > MARIADB_* > 파일 > 기본값이라 환경변수 사용자는 그대로. 파일의 `timeout`이 먹도록 `--timeout`은 명시했을 때만 앞선다. 상세는 `changelog/20261105.md`.
- dooray: `wiki create`·`wiki update`에 `--referrer`(참조자 id·이메일, 반복 가능). update는 주면 목록 교체·생략하면 유지. pkg/dooray v0.9.0. 상세는 `changelog/20261105.md`.
- 허용 목록 우회 막음(보안): `HIVE_CLI_ALLOW_FILE`로 허용 파일을 바꿔 한 줄에 가드를 우회할 수 있었다(공개 릴리스 18개에 있던 구멍). `pkg/guard`가 환경변수를 더는 읽지 않고 경로를 계정 정보(passwd)의 홈 아래 `~/.config/hive-cli/allow.yaml`로 고정한다. 테스트는 `guard.SetPathForTest`(테스트 바이너리 밖에서는 panic). 출력 대조 스크립트는 실제 허용 파일이 있으면 멈춘다. 새 릴리스부터 적용된다.
- Actions는 배포할 때만: `ci.yml`은 수동 실행만, `release.yml`은 잡 하나(바뀐 CLI만 차례로, 한 러너에서 4개 대상 교차 빌드, 같은 잡에서 비공개·공개 Release까지)로 합쳤다 — 옛 구조는 CLI × os × arch 빌드 잡이라 첫 배포가 295잡. Actions를 못 쓸 때 공개 Release를 사람이 올리는 `scripts/release/local-public.sh`. 상세는 `changelog/20261105.md`.
- slack: 채널 이름 지정·스레드 찾기·최근 답글만 읽기 — 채널 인자에 이름, `message list --oldest/--latest/--query/--threads-only/--scan-limit/--max-chars/--user-names`, `thread view --limit/--latest/--max-chars`, `channel list --query/--limit`. 옛 go-slack-cli `feat/slack-thread-reading`(미머지)을 옮김. SDK `pkg/slack`은 `v0.3.0`. 상세는 `changelog/20261105.md`.
- gitlab: `--debug`가 실제로 HTTP 요청(메서드·URL·상태)과 응답 본문을 stderr에 찍는다 — 선언만 있고 연결이 안 돼 아무것도 안 찍던 결함. 토큰은 가린다. 옛 go-gitlab-cli `fix/debug-flag`(미머지)를 옮김. 상세는 `changelog/20261105.md`.

## 2026-11-04
- 되돌릴 수 없는 명령을 허용 목록(`~/.config/hive-cli/allow.yaml`, `pkg/guard`)으로 — 기본은 막고 사람이 연다. github·gitlab의 항상 거부던 삭제는 허용 목록에 있으면 실제로 지우고, 병합·초기화·강제 push 등도 허용 목록에 있어야 한다. 공통 출력·봉투를 `pkg/output`·`pkg/agent`로 뺐다(출력 불변). 취약 의존성 올림, CI에 govulncheck. 상세는 `changelog/20261104.md`.
- go-*-cli 13개(aws·cloudflare·dooray·ga4·git·github·gitlab·grafana·kafka·quality·slack·sonar·youtube)를 cli/<이름>으로 옮김(git subtree, 이력 보존). 릴리스는 루트 release.yml 하나 — 바뀐 CLI만 cli/<이름>/vX.Y.Z 태그와 hive-releases 공개 Release(공개 태그·자산 이름은 그대로). 상세는 `changelog/20261104.md`.
- cloudflare: main 머지 때 자동 태그 + garble 빌드본 공개 릴리스(`release.yml`). 상세 내용은 `changelog/20261104.md` 참고. 문자열 점검(`check-strings.sh`)의 fail-open·값 노출·없는 파일 통과 수정.
- ga4: 공개 릴리스 자동화 — main 머지 때 자동 태그 + garble 빌드본을 공개 저장소에 올린다. 상세 내용은 `changelog/20261104.md` 참고. 이어서 `check-strings.sh`의 fail-open(키 놓침)·값 노출을 고쳤다.
- sonar: main 머지 때 자동 태그 + garble 빌드본 공개 릴리스(`release.yml`). `check-strings.sh`가 없는 파일을 통과시키던 문제 수정. 상세 내용은 `changelog/20261104.md` 참고.
- aws: `release.yml` 추가 — main 머지 때 자동 태그 + garble 빌드본 공개 릴리스(`aws-cli/vX.Y.Z`), ci.yml release 잡 삭제. 상세 내용은 `changelog/20261104.md` 참고.
- aws: `check-strings.sh` 없는 파일 fail-open 수정(없으면 실패). 상세 내용은 `changelog/20261104.md` 참고.
- aws: `release.yml` garble 빌드 러너 종료 수정 — 대상별 매트릭스 잡으로 분리. 이어서 스왑·병렬도 제한 추가. 디스크 확보 단계 추가. 상세 내용은 `changelog/20261104.md` 참고.
- dooray: 회사(테넌트)별 Admin 토큰(`admins.<회사ID>`, 같은 회사 연결이 공유)과 `config init`, `default.profile`, `config profile list`의 TENANT·ADMIN 열. 옛 설정 파일은 그대로 읽히고 init이 옛 단일 파일을 `profiles.default`로 이관한다. 상세는 `changelog/20261104.md`.
- dooray: 릴리스 버전 기준 태그를 HEAD에서 닿는 semver 최대 태그로 변경, v0.4.0(연결 프로필)을 main에 머지해 공개 릴리스 역행(v0.3.1<v0.4.0)을 바로잡음 — 다음 릴리스는 v0.4.1.
- dooray: 릴리스 문자열 점검(`check-strings.sh`) 결함 수정: SIGPIPE로 키를 놓치던 fail-open 제거, 걸린 값 로그 노출 제거, 없는 파일 거부.
- dooray: 릴리스 자동화: `main` 머지 때 자동 태그 + 비공개 Release + garble 빌드본 공개 릴리스(`dooray-cli/vX.Y.Z`) — `.github/workflows/release.yml`. 상세는 `changelog/20261104.md`.
- git: 릴리스 자동화: main push 때 `release.yml`이 다음 버전 태그를 달고 비공개 Release와 garble 난독화 빌드본의 공개 Release(`PUBLIC_RELEASE_REPO`의 `git-cli/vX.Y.Z`)를 올린다. 올리기 전 문자열 점검·일반↔garble JSON 대조. `ci.yml`의 `release` 잡·태그 트리거 삭제. 문자열 점검이 키를 놓치거나 걸린 값을 로그에 남기던 결함, 없는 파일을 통과시키던 결함 수정. 상세: [changelog/20261104.md](changelog/20261104.md)
- github: main 머지 때 자동 태그 + garble 빌드본을 공개 저장소 `github-cli/vX.Y.Z` Release로 올리는 `release.yml` 신설, `ci.yml`의 태그 release 잡 삭제. 문자열 점검·일반↔garble 출력 대조 스크립트 포함. 상세는 `changelog/20261104.md`.
- github: `scripts/release/check-strings.sh` 수정 — SIGPIPE로 키를 놓치던 fail-open 제거, 없는 파일·잘못된 패턴은 실패, 걸린 값은 로그에 찍지 않고 건수만. 상세는 `changelog/20261104.md`.
- gitlab: 릴리스 자동화: main push 때 `release.yml`이 다음 버전 태그(feat→minor, 그 밖 patch)를 달고 비공개 Release와 garble 난독화 빌드본의 공개 Release(`PUBLIC_RELEASE_REPO`의 `gitlab-cli/vX.Y.Z`)를 올린다. 올리기 전 문자열 점검·JSON 대조. `ci.yml`의 `release` 잡·태그 트리거 삭제. 상세는 `changelog/20261104.md`.
- gitlab: `check-strings.sh` 수정 — 키가 3줄 이상이면 놓치던 fail-open을 막고, 걸린 값은 로그에 남기지 않고 건수만 알림.
- grafana: 문자열 점검(`check-strings.sh`) 수정 — 키를 놓치던 fail-open 제거, 없는 파일 실패 처리, 로그에 매치 값 미노출. 상세 내용은 `changelog/20261104.md` 참고.
- grafana: 릴리스 자동화 — main push 때 `release.yml`이 다음 버전 태그를 달고 비공개 Release와 garble 난독화 빌드본의 공개 Release(`grafana-cli/vX.Y.Z`)를 올린다. 문자열 점검·출력 대조 포함, `ci.yml`의 `release` 잡 삭제. 상세 내용은 `changelog/20261104.md` 참고.
- kafka: 릴리스 자동화 — main 머지 때 다음 버전 태그를 달고 일반 빌드는 이 저장소 Release에, garble 난독화 빌드는 공개 저장소(`PUBLIC_RELEASE_REPO`)의 `kafka-cli/vX.Y.Z`에 올리는 `release.yml` 추가. 태그 push 기반 `ci.yml` release 잡 제거. 상세는 `changelog/20261104.md`.
- kafka: `check-strings.sh` — 없는 파일을 통과시키던 문제 수정(없으면 실패).
- kafka: `release.yml`을 공용 릴리스 워크플로 호출로 교체, `scripts/release/` 스크립트 제거. 상세는 `changelog/20261104.md`.
- quality: 공개 릴리스 자동화 — main 머지 때 자동 태그 + garble 빌드본을 공개 저장소에 올린다. 상세는 `changelog/20261104.md` 참고. `check-strings.sh`의 fail-open·값 노출 결함도 같은 파일에 기록했다.
- slack: `check-strings.sh` fail-open 수정 — 없는 파일(빈 글롭)을 통과시키던 것을 `::error::<파일> 파일이 없다`로 실패시킨다. 상세는 `changelog/20261104.md`.
- slack: 릴리스 자동화 — main 머지 때 `release.yml`이 태그를 달고 일반 빌드는 이 저장소 Release에, garble 난독화 빌드는 `hive-releases`의 `slack-cli/vX.Y.Z`에 올린다. `ci.yml`의 태그 릴리스 잡은 제거. 상세는 `changelog/20261104.md`.
- youtube: main 머지 때 자동 태그 + garble 난독화 빌드본 공개 릴리스(`release.yml`). 상세 내용은 `changelog/20261104.md` 참고.
- youtube: fix: `check-strings.sh`가 없는 파일을 통과시키던 문제 수정(`changelog/20261104.md` 참고).

## 2026-11-03
- gitlab: `pipeline create --input KEY=VALUE`·`--input-json KEY=<JSON>` 추가 — GitLab spec:inputs 지정(문자열/형 그대로). 상세는 `changelog/20261103.md`

## 2026-10-30
- git: `--path`가 직접 가리킨 경로(및 `repo add` 매칭 경로·등록 경로)의 `.git`이 파일(`gitdir: …`, 서브모듈·git worktree)이어도 저장소로 인정 — 서브모듈 경로가 「git 저장소를 찾지 못했습니다」로 실패하던 결함 수정. 하위 폴더 스캔은 그대로 `.git` 디렉터리만 본다. 터미널 헤더 브랜치도 `gitdir:`를 따라가 읽는다. 상세: [changelog/20261030.md](changelog/20261030.md)

## 2026-10-27
- aws: `secrets list [--prefix] [--limit]`·`secrets get <secret-id> [--key]` 추가 — Secrets Manager 시크릿 조회(값은 get만). 상세 내용은 `changelog/20261027.md` 참고.
- aws: `ecr policy <repo>... [--registry-id]` 추가 — ECR 리포 정책 조회. 상세 내용은 `changelog/20261027.md` 참고.

## 2026-10-26
- aws: `ecr repos <name>...`·`ecr images <repo> [--limit]` 추가 — ECR 리포 존재·이미지 push 조회. 상세 내용은 `changelog/20261026.md` 참고.
- gitlab: `project trigger list|create` 추가 — 트리거 토큰 조회(뒤 4자리만)·생성(`--out` 0600 파일, 에이전트 모드는 필수)
- gitlab: `project variable list|set` 추가 — CI 변수 조회·등록(`--value|--value-file`, `--masked·--protected·--raw·--type·--environment-scope`), 값은 출력하지 않음

## 2026-10-24
- github: Actions 설정 커맨드 신설 — `variable list|get|set|delete`(저장소 변수, `delete`만 확인 프롬프트·지운 값 반환), `workflow enable|disable`, `actions permission view|update`(Actions 사용 여부·허용 액션·GITHUB_TOKEN 기본 권한, 지정한 플래그가 속한 API만 호출). SDK는 그대로 두고 go-github client를 직접 호출. 상세는 `changelog/20261024.md`.
- gitlab: `pipeline schedule update --unset-var KEY` 추가 — 스케줄 변수 떼기(삭제 정책 예외, `--var`로 되붙임 가능)
- gitlab: go-integrations-sdk pkg/gitlab v0.13.0으로 올림 — go.work 없이 빌드(ArchiveProject 의존)
- gitlab: `pipeline schedule list|view|create|update|run` 추가 — 스케줄 조회·생성·수정(cron·ref·inputs·변수)·즉시 실행(run은 확인 프롬프트)
- gitlab: `project ci view|update <group/project>` 추가 — CI/CD 설정 조회·수정(`--pipeline-variables-minimum-override-role` 등)

## 2026-10-22
- mariadb 가드를 선두 키워드 허용 목록으로 바꿔 EXECUTE·CREATE·CALL 등 우회를 막음
- mariadb-cli·pkg/mariadb를 모노레포(cli/mariadb·pkg/mariadb)로 옮김

## 2026-10-20
- github: `repo view` 출력에 `archived` 필드 추가(json/yaml `archived`, human `Archived:` 줄). 상세는 `changelog/20261020.md`.
- github: `repo archive <owner/repo>` 신설 — 저장소를 아카이브(읽기 전용)한다. 해제(unarchive)는 GitHub API가 지원하지 않아 웹(Settings › Danger Zone)에서만 가능. SDK `pkg/github v0.8.0` → `v0.9.0`(`ArchiveRepo`). 상세는 `changelog/20261020.md`.
- github: `workflow run <file|id> --ref <branch|tag> [--input KEY=VALUE]` 신설 — workflow_dispatch로 워크플로우를 수동 실행. 숫자 인자는 ID, 그 외는 파일명. 확인 프롬프트(`--yes`·`--agent`면 생략). 결과 `{workflow, ref, dispatched, runs_url}`(API가 새 run ID를 주지 않음). SDK는 그대로 두고 go-github client를 직접 호출. 상세는 `changelog/20261020.md`.
- gitlab: `project view` 출력에 `archived` 필드 추가(human 출력은 `Archived:` 줄)
- gitlab: `project archive·unarchive <group/project>` 추가 — 읽기 전용 전환·해제(데이터 유지). SDK 의존성을 `pkg/gitlab v0.12.4` → `v0.13.0`(`ArchiveProject`·`UnarchiveProject`)으로 갱신
- gitlab: `pipeline create --ref <branch|tag> [--var KEY=VALUE]` 추가 — ref로 새 파이프라인 실행(확인 프롬프트, --yes/--agent로 skip)

## 2026-10-18
- aws: `codedeploy deployments <app> <group> [--limit]` 추가 — 배포 그룹의 최근 배포를 최신 순으로 조회. 상세 내용은 `changelog/20261018.md` 참고.

## 2026-10-17
- ga4: 연결 프로필 — `--profile`·`GA4_CLI_PROFILE`·`default.profile`로 `profiles.<이름>`의 서비스 계정·속성을 고르고, `config profile list`로 이름·기본 여부를 본다. 상세 내용은 `changelog/20261017.md` 참고.
- aws: 자격증명을 aws-ro-cli 설정 파일(`~/.aws-ro-cli/config.yaml`)의 프로필에서만 읽는다 — `AWS_*`·`~/.aws`·SSO 표준 체인 제거, `config init`·`config profile list` 추가. 상세 내용은 `changelog/20261017.md` 참고.
- github: 연결 프로필 추가 — `--profile`·`GITHUB_CLI_PROFILE`·`default.profile`, `profiles.<이름>.{token,host}`, `config profile list`. `host`(또는 `default.host`)로 GitHub Enterprise Server를 지정한다(비우면 github.com). `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. SDK `pkg/github v0.7.0` → `v0.8.0`. 상세는 `changelog/20261017.md`.
- gitlab: `pipeline test-report`가 `/test_report` 대신 요약 엔드포인트(`/test_report_summary`)를 읽는다 — JUnit 아티팩트가 만료되면 0이 나오던 문제. 출력 키는 그대로. SDK 의존성을 `pkg/gitlab v0.12.3` → `v0.12.4`(`GetPipelineTestReportSummary`)로 갱신
- gitlab: `pipeline test-report <id>` 커맨드 신설 — JUnit 테스트 리포트 합계·스위트별 개수 조회(리포트 없으면 0건). SDK 의존성을 `pkg/gitlab v0.12.0` → `v0.12.3`(`GetPipelineTestReport`)으로 갱신. 상세는 `changelog/20261017.md`
- grafana: 연결 프로필 추가 — `--profile`·`GRAFANA_CLI_PROFILE`·`default.profile`, `profiles.<이름>.{host,token}`, `config profile list`, `config init --profile`. `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. 상세 내용은 `changelog/20261017.md` 참고.
- kafka: 연결 프로필 추가 — `--profile`·`KAFKA_CLI_PROFILE`·`default.profile`, `profiles.<이름>.{bootstrap_servers,client_id}`, `config profile list`. `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. 상세는 `changelog/20261017.md`.
- slack: 연결 프로필 추가 — `--profile`·`SLACK_CLI_PROFILE`·`default.profile`, `profiles.<이름>.bot_token`, `config profile list`. `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. 상세는 `changelog/20261017.md`.

## 2026-10-14
- dooray: 연결 프로필 추가 — `--profile`·`DOORAY_CLI_PROFILE`·`dooray.profile`, `profiles.<이름>.{host,token,web,adminHost,adminToken,fileHost}`, `config profile list`. `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. 캐시·레지스트리는 default 외 프로필에서 `cache-<이름>.json`·`registry-<이름>.json`으로 분리. 상세는 `changelog/20261014.md`.

## 2026-10-10
- sonar: 저장소 초기 구현 — `go-integrations-sdk/pkg/sonarqube`(조회 전용 클라이언트) 위에 얹은 SonarQube (Server·Cloud) 조회 CLI. 상세 내용은 `changelog/20261010.md` 참고.
- gitlab: 연결 프로필(--profile·GITLAB_CLI_PROFILE·config profile list) 추가 — 호스트 여럿 지원, 기존 설정 파일 호환
- grafana: Grafana 주소·토큰이 비어 있으면 네트워크 오류 대신 「설정 필요」 오류로 끝나도록 수정. 상세 내용은 `changelog/20261010.md` 참고.
- quality: `--agent`·`--json` 전역 플래그 추가 — quality-mcp가 붙이는 인자를 받는다. 상세는 `changelog/20261010.md` 참고.

## 2026-10-09
- cloudflare: 저장소 초기 구현 — `go-integrations-sdk/pkg/cloudflare` 위에 얹은 Cloudflare 조회 CLI. 상세 내용은 `changelog/20261009.md` 참고.
- ga4: 저장소 초기 구현 — `go-integrations-sdk/pkg/ga4`(조회 전용 클라이언트) 위에 얹은 GA4 조회 CLI. 상세 내용은 `changelog/20261009.md` 참고.
- aws: 저장소 초기 구현 — `go-integrations-sdk/pkg/aws`(조회 전용 클라이언트) 위에 얹은 AWS 조회 CLI. 상세 내용은 `changelog/20261009.md` 참고.
- quality: 저장소 초기 구현 — `go-integrations-sdk/pkg/coverage` 위에 얹은 커버리지 조회 CLI. 상세 내용은 `changelog/20261009.md` 참고.
- youtube: 저장소 초기 구현 — `go-integrations-sdk/pkg/youtube` 위에 얹은 YouTube 업로드·조회·통계 CLI. 상세 내용은 `changelog/20261009.md` 참고.

## 2026-10-08
- dooray: `member search` 신설(일반 토큰, `--name`/`--email`/`--user-code`) — 이름으로 organizationMemberId를 찾아 DM 대상을 특정할 수 있게 함. `messenger channel members`에 이름·이메일 열 추가, `messenger channel list --with-names`로 direct 채널 상대 이름 표시. 상세는 `changelog/20261008.md`.

## 2026-09-10
- gitlab: `pipeline job play <job-id>` 커맨드 신설 — manual job(`when: manual`)을 실행한다. SDK(`pkg/gitlab`)의 `PlayJob`(2026-08-09 추가)이 이미 있었는데 이 CLI만 옮기지 않은 채 방치돼 있었다 — `gitlab-mcp`에서 "play가 없다"는 질문이 나와 발견했다. SDK 버전은 이미 최신(`v0.12.0`)이라 별도 갱신 없이 커맨드만 추가했다.

## 2026-09-09
- dooray: `pkg/dooray` 의존성을 `v0.3.0` → `v0.7.0`으로 갱신(`go.mod`/`go.sum`). 이 버전이 오래 방치돼 있던 탓에 원격 CI가 2026-08-22부터 계속 실패 중이었던 것을 발견해 함께 복구했다(GitLab 파이프라인 재확인, 통과). 상세 내용은 `changelog/20260909.md` 참고.

## 2026-09-08
- dooray: `drive` 커맨드 신설(`drive`/`drive file`/`drive folder`/`drive shared-link`, 16개) — 드라이브·파일 조회, 업로드·다운로드·버전갱신, 폴더 생성, 복사·이동, 공유링크 생성·조회·수정. 영구삭제·공유링크 삭제는 SDK 정책상 제공하지 않아 커맨드 자체를 두지 않았다.
- dooray: 이미 있는 파일을 다루는 명령(`file get/download/update/rename/copy/move`, `shared-link *`)은 `--project` 없이 file-id만으로 동작 — `wiki comment`와 동일하게 파일 메타 조회로 드라이브ID를 자동 해석한다.
- dooray: `dooray.fileHost` 설정 추가(선택) — 드라이브 파일 업로드/다운로드/버전갱신 전용 호스트를 오버라이드할 때만 필요.
- dooray: SDK(`go-integrations-sdk`)가 아직 실 토큰으로 검증되지 않아 이 CLI도 동일하게 미검증 상태. 상세 내용은 `changelog/20260908.md` 참고.

## 2026-08-23
- grafana: Prometheus/Alerting/Annotations/Tempo 커맨드 18개 추가. 조회 전용 방침 유지. 상세 내용은 `changelog/20260823.md` 참고.
- kafka: 저장소 초기 구현 — `go-integrations-sdk/pkg/kafka` 위에 얹은 조회 전용 CLI. 상세 내용은 `changelog/20260823.md` 참고.
- slack: 저장소 초기 구현 — `go-integrations-sdk/pkg/slack` 위에 얹은 CLI. 상세 내용은 `changelog/20260823.md` 참고.

## 2026-08-11
- gitlab: SDK 의존성을 `pkg/gitlab v0.11.1` → `v0.12.0`으로 갱신(breaking). `ApplyProtectedBranches`/`ApplyWebhooks`에 스킵/덮어쓰기 모드 파라미터가 추가되어 `project update`의 `applyExtras`가 기존 동작(브랜치=덮어쓰기, webhook=스킵)을 그대로 유지하도록 모드를 명시적으로 전달하게 갱신했다. go-devopsman의 GitLab 설정 표준 프로필 일괄 적용에 모드 선택 기능을 추가하는 과정에서 SDK가 함께 고쳐졌다 — 이 CLI 쪽 동작 변화는 없음.

## 2026-08-03
- git: `--baseDir`를 `--path`로 개명하고, `repo add`/`repo remove`/`repo list`로 저장소 등록 목록(`~/.git-cli/repos.yaml`)을 관리하는 기능을 추가 — `--path` 없이 실행하면 등록된 저장소 전체가 기본 대상이 된다. 터미널 출력 헤더를 `>>> <repo>`에서 `📁 <경로> | ⎇ <브랜치>`로 변경, 브랜치 조회는 `.git/HEAD` 파일을 직접 읽는 방식으로 전환(에이전트 모드 JSON은 변경 없음). 상세: [changelog/20260803.md](changelog/20260803.md)

## 2026-08-02
- git: `build.sh`가 로컬 설치 단계에서 아키텍처뿐 아니라 OS까지 감지하도록 수정 — WSL/Linux에서 실행해도 실행 가능한 바이너리가 설치된다. PATH 안내 문구도 실제로 없을 때만 출력하도록 변경. 상세: [changelog/20260802.md](changelog/20260802.md)

## 2026-07-26
- dooray: 업무 생성·수정에 담당자·참조자·만기일·단계·태그·우선순위 플래그 추가
- dooray: 업무 목록 필터 전체 확장, `post children` 하위 업무 조회 추가
- dooray: `member project-list` 담당자 후보 조회와 `milestone` 단계 관리 명령 추가
- dooray: 첨부파일·템플릿·프로젝트 이동·상하위 관계 변경은 제외
- gitlab: `milestone`/`search`/`commit`/`release` 커맨드 신설, `mr`/`issue`에 `time`/`events` 서브커맨드 추가, `file tree` 추가. `mr create`/`update`의 `--assignee`가 다중 지정 가능한 `StringSlice`로 변경(breaking), `--reviewer`/`--milestone-id` 신규. SDK 의존성을 `pkg/gitlab v0.10.0` → `v0.11.0`으로 갱신. 상세 내용은 `changelog/20260726.md` 참고.
- gitlab: `cliutil.FormatError()` 추가 — 401/403 에러 메시지에 필요한 토큰 스코프·발급 경로 안내를 직접 덧붙인다(human/`--agent` 모드 공통, `gitlab-mcp`에도 자동 반영). 스코프 안내 로직은 SDK의 `pkg/gitlab.ExplainAPIError()`(`v0.11.1`)로 이동하고 CLI는 설정 파일 경로만 덧붙이도록 정리했다.

## 2026-07-22
- github: 워크플로우 실행(run)/job 재시도·취소·로그 조회 커맨드 신설 — `run rerun`/`run cancel`, `run job`을 독립 서브그룹으로 재구성(`job view`/`job list`/`job rerun`/`job log` 신설, 기존 `run job <id>`/`run jobs <id>`는 각각 `job view`/`job list`로 이동 — 파괴적 변경). SDK 의존성을 `pkg/github v0.5.0` → `v0.7.0`으로 갱신
- gitlab: 파이프라인/job 재시도·취소·로그 조회 커맨드 신설 — `pipeline retry`/`pipeline cancel`, `pipeline job`을 독립 서브그룹으로 재구성(`job view`/`job list`/`job retry`/`job cancel`/`job trace` 신설, 기존 `pipeline job <id>`/`pipeline jobs <id>`는 각각 `job view`/`job list`로 이동 — 파괴적 변경). SDK 의존성을 `pkg/gitlab v0.8.0` → `v0.10.0`으로 갱신

## 2026-07-20
- gitlab: `project update --apply-config` 플래그 신설 — 이미 생성된 프로젝트에도 `create`와 동일하게 config의 `visibility`/`default_branch`/`settings.*`를 반영할 수 있게 함(개별 플래그로 재오버라이드 가능). `--group`/`--readme` 등 생성 전용·부수효과가 큰 항목은 영향받지 않음
- gitlab: `project update`가 존재하지 않는 `default_branch`로 인해 전체 실패하던 버그 수정 — GitLab이 400을 반환하며 `visibility`/`settings.*`/`protected_branches`/`webhooks`/`variables`까지 통째로 반영되지 않던 문제. 이제 브랜치 존재 여부를 먼저 확인해 없으면 경고 후 해당 필드만 건너뛰고 나머지는 그대로 적용

## 2026-07-19
- grafana: `go-grafana-cli` 신규 저장소 생성. `go-integrations-sdk/pkg/grafana`(조회 전용 클라이언트) 위에 `dashboard`/`folder`/`datasource`/`loki` 커맨드를 얹은 CLI를 `go-gitlab-cli` 구조를 참고해 작성했다. 생성/수정/삭제 커맨드는 없다 — 내부 SDK 자체가 조회 전용이기 때문이다. `go build`/`go vet`/`gofmt` 통과. `gitlab.frefins.link/frefins/go-grafana-cli`에 원격 생성 및 push 완료.
- grafana: `config init` 커맨드 추가 — 호스트·토큰을 대화형(또는 플래그)으로 입력받아 설정 파일에 저장, 기존 파일은 병합(다른 섹션 보존). `build.sh`는 이 커맨드를 호출하도록 단순화. 상세 내용은 `changelog/20260719.md` 참고.

## 2026-07-16
- dooray: `workflow list` 커맨드 신설 — `post workflow --workflow-id`에 넘길 ID를 조회할 방법이 없던 공백을 메웠다(SDK `pkg/dooray v0.3.0`의 `ListWorkflows` 반영)
- dooray: `README.md`에 "별칭과 실제ID" 절 추가 — GitLab/GitHub 브랜치명이 Dooray 별칭 기준으로 만들어져 별칭→실제ID 변환이 필요하다는 배경 기록

## 2026-07-15
- github: `pr view`/`issue view`가 본문(body)을 반환하지 않던 버그 수정 — `list`와 공유하던 결과 구조체에 애초에 해당 필드가 없었음. `list`는 기존처럼 요약만 유지
- gitlab: `mr view`/`issue view`가 본문(description)을 반환하지 않던 버그 수정 — `list`와 공유하던 결과 구조체에 애초에 해당 필드가 없었음. `list`는 기존처럼 요약만 유지

## 2026-07-13
- dooray: GitLab CI에 `publish` 스테이지 추가 — 태그 push 시 GitLab Package Registry에 바이너리를 발행해 `dooray-mcp`가 소스 체크아웃 없이 받아 쓸 수 있게 함(`go-github-cli`에 먼저 적용한 패턴과 동일)
- git: 프로젝트명을 `mgit` → `git-cli`로 변경하고, `config.yaml` 그룹 순회 방식을 `--baseDir` 자동 탐색으로 전환, Cobra 기반 구조로 재작성. 보호 브랜치(main/master/develop) 대상 강제/삭제 push 차단 가드 추가, 이후 `reset --hard`/`clean -f`/`branch -D` 같은 위험한 로컬 명령까지 차단 범위 확장. `go-mcp-server`의 `git-mcp` 연동을 위해 `gitlab-cli`/`dooray-cli`와 동일한 `--agent`/`--json` 모드 추가. GitLab CI를 신설(build+publish) — 태그 push 시 GitLab Package Registry에 바이너리를 발행해 `git-mcp`가 소스 없이 받아 쓸 수 있게 함. 상세: [changelog/20260713.md](changelog/20260713.md)
- github: `pr reopen`/`pr merge` 커맨드 신설 — "SDK가 대칭 맞추느라 안 만들었다"던 근거가 실제론 근거 없는 공백이었음을 SDK 쪽에서 추적 후 채움(v0.4.0). `pr merge`는 되돌릴 수 없어 이 저장소 최초로 확인 프롬프트(`cliutil.Confirm` 신설) 적용
- github: `workflow`/`run` 패키지 신설 — `workflow list`, `run list`/`view`/`jobs`/`job` 조회 전용 커맨드(`gh` CLI의 workflow/run 분리 관례를 따름)
- github: SDK(`pkg/github`) 의존성을 `v0.2.0` → `v0.4.0`으로 갱신
- github: git tag(`v*`) push 시 GitLab Package Registry에 바이너리를 올리는 `publish` CI 스테이지 추가 — `github-mcp`가 소스 체크아웃 없이 바이너리만 받아 쓸 수 있도록
- github: `repo.secrets` config 신설 — `repo create`/`update`가 GitHub Actions Secret을 `webhooks`/`protected_branches`처럼 선언적으로 적용(SDK `pkg/github v0.5.0`의 `ApplySecrets` 반영, `golang.org/x/crypto/nacl/box` 암호화). 값 비교가 불가능해 매번 덮어쓴다
- gitlab: `mr reopen`/`mr approve`/`mr merge` 커맨드 신설 — 이 저장소가 원래부터 갖고 있지 않던 공백을 SDK가 먼저 채운 뒤(v0.7.0) 대응 커맨드로 반영. `mr merge`는 되돌릴 수 없어 `mr close`와 동일한 확인 프롬프트 패턴(`--yes`) 적용
- gitlab: `pipeline` 패키지 신설 — `list`/`view`/`jobs`/`job` 조회 전용 커맨드(트리거/재시도/취소 없음)
- gitlab: SDK(`pkg/gitlab`) 의존성을 `v0.4.0` → `v0.7.0`으로 갱신
- gitlab: `project.variables` config 신설 — `project create`/`update`가 CI/CD 변수를 `protected_branches`/`webhooks`처럼 선언적으로 적용(SDK `pkg/gitlab v0.8.0`의 `ApplyVariables` 반영). 새 프로젝트에 CI/CD 배포 토큰 등록을 깜빡해 파이프라인이 실패하는 문제를 막기 위해 추가
- gitlab: GitLab CI에 `publish` 스테이지 추가 — 태그 push 시 GitLab Package Registry에 바이너리를 발행해 `gitlab-mcp`가 소스 없이 받아 쓸 수 있게 함

## 2026-07-12
- github: 프로젝트 초기 세팅: `go.mod`, `cmd/main.go` + `internal/cli/root.go`(글로벌 플래그), `build.sh`, `.gitlab-ci.yml`, `.gitmessage.txt`, `config.yaml.example`
- github: 설정/출력 기반: `internal/config`(우선순위 병합), `internal/output`(human/json/yaml 포매터) 구현 및 테스트 추가. SDK(`pkg/github`) 태그 발행 전까지 로컬 `go.work` 오버레이로 개발
- github: `repo list`/`view`/`create` 커맨드 구현. `repo delete`는 항상 거부
- github: `issue list`/`view`/`create`/`update`/`close`/`reopen` 커맨드 구현
- github: `issue comment list`/`create`/`update` 서브커맨드 구현
- github: `internal/cli/cliutil` 신설 — `WriteResult`/`Meta`, override/optional 플래그 헬퍼, `RepoRef()`, `BodyFromEditor()`
- github: `pr list`/`view`/`create`/`update`/`close` 커맨드 구현(reopen 없음 — SDK 미제공)
- github: `pr comment list`/`create`/`update`, `pr review list`/`create` 서브커맨드 구현. 인라인 댓글 입력은 `--comment path:line:body` 반복 지정으로 확정
- github: `label list`/`view`/`create`/`update` 커맨드 구현. `label delete`는 항상 거부
- github: `webhook apply` 커맨드 구현 — config의 `repo.webhooks` 또는 `--url`로 지정한 단일 webhook을 선언적으로 등록
- github: AI 에이전트 모드 완성: `cliutil.ResolveAgentMode`/`PrintAgentError`/`ExitCode`, `root.go`의 `Execute()`가 이를 사용하도록 갱신
- github: `pr diff` 커맨드 구현 — `CommitFile.Patch`로 파일별 unified diff 조회. `file get` 커맨드 구현 — 저장소 파일 전체 내용 조회(`--ref`). 두 커맨드로 AI 코드리뷰 워크플로우(diff → 인라인 댓글) 완성
- github: `README.md` 작성 — 설치, 커맨드 전체 표, 사용 예시, 삭제 제약 안내, AI 에이전트 모드 코드리뷰 워크플로우. Phase 1~10 전부 완료
- github: SDK가 `pkg/github/v0.2.0`에서 `UpdateRepo`/`ApplyProtectedBranches` 추가. `repo update` 커맨드 신설, `repo.protected_branches` config 지원. `repo create`/`repo update`가 `applyExtras`(webhook + 브랜치 보호 재적용)를 공유하도록 리팩터링. `webhook apply` 독립 커맨드는 그대로 유지
- gitlab: `internal/cli/issue`의 순수 로직 함수(`parseIID`/`projectPathFromIssue`/`newIssueResult`/`newCommentResult`/`summarize` 등) 단위 테스트 추가
- gitlab: `label list`/`view`/`create`/`update` 커맨드 신설 (프로젝트 라벨 + 그룹 라벨). `label delete`는 항상 거부
- gitlab: SDK(`pkg/gitlab/label.go`) 의존성을 `v0.3.0` → `v0.4.0`으로 갱신

## 2026-07-11
- gitlab: `issue list`/`view`/`create`/`update`/`close`/`reopen` 커맨드 신설 (`mr`와 동일한 구조)
- gitlab: `issue comment list`/`create`/`update` 서브커맨드 신설 (이 저장소 첫 2단계 중첩 커맨드)
- gitlab: `comment` 패키지의 `bodyFromEditor()`를 `cliutil.BodyFromEditor()`로 공용화
- gitlab: SDK 의존성을 `v0.1.0` → `v0.3.0`으로 갱신 (이슈 API 추가분 반영)

## 2026-07-09
- dooray: `internal/dooray`를 제거하고 외부 SDK(`go-integrations-sdk/pkg/dooray`)로 전환
- dooray: SDK 삭제 미제공 정책에 따라 `post comment delete`/`wiki delete`/`wiki comment delete` 커맨드 제거
- dooray: `.gitlab-ci.yml` 신규 작성 (private module 인증 포함)
- gitlab: `internal/api`를 제거하고 외부 SDK(`go-integrations-sdk/pkg/gitlab`)로 전환
- gitlab: SDK 삭제 미제공 정책에 따라 `comment delete`/`discussion delete` 커맨드 제거
- gitlab: `internal/cache`(username/그룹 ID 캐시) 제거 — SDK 구조상 캐시 지점을 가로챌 수 없어짐
- gitlab: `.gitlab-ci.yml`에 private module 인증(`before_script`) 추가

## 2026-07-08
- dooray: `--project`/`project get`이 프로젝트 code뿐 아니라 실제 project id도 받도록 수정 (`dooray.FindProject`)
- dooray: 메신저 `send`/`dm` 응답의 `result.id`가 JSON 숫자로 오는 경우 파싱 실패하던 버그 수정 (`flexID`)

## 2026-07-04
- dooray: Cobra + AI 에이전트 모드(`--agent`)로 전면 전환, 기존 4개 명령을 `post create`/`post update`/`wiki create`/`wiki update`로 재편
- dooray: 프로젝트/태그/업무/댓글/위키/메신저/회원/조직 신규 도메인 추가 (Admin API 지원 포함)
- dooray: 프로젝트·위키 조회용 임시 TTL 캐시 신설 (`internal/cache`, `--refresh`, `cache clear`)

## 2026-07-02
- gitlab: 프로젝트 초기 세팅: `go.mod`, `cmd/main.go` + `internal/cli/root.go`(글로벌 플래그, `--help`), `build.sh`, `.gitlab-ci.yml`(build 스테이지만), `config.yaml.example`
- gitlab: 설정/API/출력 기반: `internal/config`(우선순위 병합 로드), `internal/api`(GitLab 클라이언트 생성), `internal/output`(human/json/yaml 포매터) 구현 및 테스트 추가
- gitlab: `project create`/`project update` 커맨드 구현. 루트 커맨드 에러 출력 중복 버그 수정
- gitlab: `mr list`/`view`/`create`/`update`/`close`/`delete` 커맨드 구현. project/mr가 공유하는 플래그 헬퍼를 `internal/cli/cliutil`로 분리
- gitlab: `comment list`/`create`/`update`/`delete` 커맨드 구현. `$EDITOR` 연동, 확인 프롬프트 공용화(`cliutil.Confirm`), 에이전트 모드에서 프롬프트/에디터 자동 비활성화
- gitlab: AI 에이전트 모드 완성: JSON 성공/오류 래핑(`cliutil.WriteResult`/`PrintAgentError`), exit code 매핑(0~6), `Execute()`가 exit code를 직접 반환하도록 변경
- gitlab: `build.sh`가 `~/.local/bin`에 자동 설치하도록 변경(`sudo` 불필요). `--help`에서 내부 플래그셋 사용법이 잘못 출력되던 버그 수정
- gitlab: `project list`/`project view` 조회 커맨드 추가 (`mr`/`comment`는 이미 조회 커맨드가 있었음)
- gitlab: `project.protected_branches`/`project.webhooks` config 지원 추가 — `project create`/`update` 시 go-gitlab-clone과 동일한 로직으로 브랜치 보호·webhook을 적용
- gitlab: 버그 수정: `agent.output_format`/`suppress_prompts`/`exit_on_error`가 실제로는 어디서도 읽히지 않는 죽은 필드였음을 발견해 제거. `agent`는 이제 `enabled`만 있고, 에이전트 모드는 `output.format` 설정과 무관하게 항상 JSON 고정
- gitlab: 실 GitLab 인스턴스(frefins.link)에 프로젝트 생성 테스트 완료. `project delete` 커맨드를 추가했지만 항상 거부하도록 구현(저장소 전체 삭제는 웹 UI에서만). JSON 출력에서 `>` 등이 `>`로 이스케이프되던 것도 수정
- gitlab: `mr diff` 커맨드 추가 — MR 변경 파일·diff 조회. `diff_refs`(sha 3개) 포함 출력으로 인라인 댓글 워크플로우 지원
- gitlab: `discussion create` 커맨드 추가 — MR diff 특정 파일·줄에 GitLab 인라인 코드리뷰 댓글 게시. `diff_refs`는 내부 자동 조회
- gitlab: 기능 문서 작성(`docs/feat-code-review.md`), README 업데이트(코드리뷰 워크플로우 예시 추가)
- gitlab: `discussion delete` 커맨드 추가 — MR 인라인 댓글(discussion) 삭제
- gitlab: `discussion list` / `discussion resolve` 커맨드 추가 — 인라인 댓글 목록 조회 및 해결 처리
- gitlab: `file get` 커맨드 추가 — 저장소 파일 전체 내용 조회 (`--ref`로 브랜치·커밋 SHA 지정)
- gitlab: `mr list`가 `--project` 없이 `--group`(또는 config의 `project.default_group`)으로 그룹 전체 MR을 조회할 수 있도록 개선. 결과에 `PROJECT` 필드 추가
- gitlab: README.md 사용법을 전체 25개 커맨드 표 + 예시로 재정리 (그동안 `project list`/`view`, `mr view`/`update`/`delete`, `comment update`/`delete`, `discussion delete`, `mr list --group`이 누락돼 있었음)
- gitlab: `internal/cache` 패키지 추가 — `--assignee`/`--group` 조회(username/그룹 경로 → ID)를 `~/.gitlab-cli/cache.json`에 host-scoped·TTL 24시간으로 캐시해 매 실행마다 나가던 API 호출을 줄임
- gitlab: `project update --group`으로 프로젝트를 다른 그룹으로 이동 가능. `group list`/`create`/`update` 커맨드 신설, `group delete`는 `project delete`와 동일하게 커맨드는 존재하되 항상 거부
- gitlab: README.md에 "⚠️ 삭제 기능 안내" 섹션 신설 — 커맨드별 되돌릴 수 있는지/확인 프롬프트 여부/위험 범위를 표로 정리, `--agent` 모드의 확인 프롬프트 자동 생략 위험성 명시. `docs/design.md`에도 동일한 위험도 표 추가
- gitlab: `mr delete`를 `project delete`/`group delete`와 동일하게 "커맨드는 있지만 항상 거부"로 전환하고 `mr close` 사용을 안내. 더 이상 쓰이지 않는 `internal/api.DeleteMergeRequest`와 관련 타입 제거
- gitlab: `build.sh`가 설치 후 `~/.gitlab-cli/config.yaml`이 없으면(대화형 실행 시) 호스트·토큰만 물어 최소 설정 파일을 자동 생성. `config.yaml.example`의 protected_branches/webhooks 예시값은 복사하지 않음(의도치 않은 적용 방지)

## 2026-06-29
- dooray: `wiki-post` 커맨드: MD 파일로 두레이 위키 페이지 등록
- dooray: `wiki-put` 커맨드: MD 파일로 두레이 위키 페이지 수정
- dooray: 업무·위키 등록/수정 후 URL 링크 출력 (`config.yaml`에 `dooray.web` 설정 시)
- dooray: 레지스트리(`~/.config/dooray-cli/registry.json`): 등록 정보 저장, `put`/`wiki-put` 시 `--id` 자동 조회
- dooray: `-r` 플래그 및 `config.yaml dooray.registry` 로 레지스트리 위치 지정 가능
- dooray: 설정 파일 탐색에서 `./config.yaml` 제거 — `-c 플래그` → `~/.config/dooray-cli/config.yaml` 순으로 단순화
- dooray: 위키 페이지 생성 시 `parentPageId` 누락으로 인한 400 오류 수정 — `--parent` 생략 시 위키 홈 페이지 ID 자동 조회

## 2026-06-25
- dooray: `build.sh`: darwin arm64/amd64 동시 빌드, 현재 arch에 맞는 바이너리를 `/usr/local/bin/`에 설치 (sudo)
- dooray: `task.go`: 프로젝트 목록 API 엔드포인트 수정 (`/project/v1/projects?member=me`)
- dooray: `cmd/main.go`: `--id`에 Dooray post ID(15자 이상) 직접 지정 지원

## 2026-06-24
- dooray: 프로젝트 초기 구성
- dooray: `post` 커맨드: MD 파일로 두레이 업무 등록
- dooray: `put` 커맨드: MD 파일로 두레이 업무 수정
