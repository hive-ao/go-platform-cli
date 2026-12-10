# brave-cli

Brave Search API(`https://api.search.brave.com/res/v1`) 위에 얹은 **읽기 전용** CLI다. 웹·뉴스·이미지·동영상 검색, 자동완성, 맞춤법, 요약, 지역 장소 조회와 범용 `api` 명령을 한다. 사람용 표 출력과, 자동화가 부르는 `--agent`(항상 JSON, 프롬프트 없음)를 함께 지원한다. API 클라이언트는 이 저장소 [`pkg/brave`](../../pkg/brave)다.

## 빌드·설치

```bash
./build.sh   # dist/에 darwin 바이너리를 만들고 ~/.local/bin/brave-cli로 설치
make build vet test   # 저장소 루트에서
```

## 토큰

Brave Search API 대시보드의 **구독 토큰**이다. 우선순위는 `BRAVE_CLI_TOKEN` > `BRAVE_CLI_CONFIG_DATA`(설정 YAML 전체) > `~/.brave-cli/config.yaml`.

```bash
brave-cli auth login                 # 터미널이면 숨겨 입력, 호출 1회로 확인한 뒤 저장(권한 600)
echo "$TOKEN" | brave-cli auth login --token-stdin
brave-cli auth status [--verify]     # 출처·끝 4자·(확인) — 값 전체는 보이지 않는다
brave-cli auth logout                # 설정 파일의 토큰만 지운다
```

토큰을 플래그로 받지 않는다. 하이브는 키 저장소의 값을 `BRAVE_CLI_TOKEN`으로 넣는다(이 CLI는 하이브를 모른다). env 설정(`BRAVE_CLI_CONFIG_DATA`)이 있으면 `auth login`·`logout`은 종료 코드 2로 거절한다.

## 명령

| 명령 | API | 비고 |
|---|---|---|
| `web <검색어>` | `web/search` | 웹·뉴스·동영상 블록, `--result-filter`, `--summary`(요약 키), `--goggles`, `--units`, `--extra-snippets`. 결과 ≤20, `--offset` ≤9 |
| `news <검색어>` | `news/search` | 결과 ≤50 |
| `images <검색어>` | `images/search` | 결과 ≤200, `--safesearch`는 off·strict |
| `videos <검색어>` | `videos/search` | 결과 ≤50 |
| `suggest <검색어>` | `suggest/search` | `--rich`(요금제가 허용할 때) |
| `spellcheck <검색어>` | `spellcheck/search` | |
| `summarize <검색어>` / `--key <키>` | `web/search`(summary=1) → `summarizer/search` | 요금제가 허용할 때 |
| `local pois\|descriptions <id…>` | `local/pois`·`local/descriptions` | 웹 검색 `locations` 결과의 id, 원문 JSON |
| `api <경로>` | 임의 경로 | GET·HEAD 그대로 · POST·PUT·PATCH는 허용 목록 · DELETE 불가 |
| `auth login\|status\|logout` | — | 위 「토큰」 |

공통 검색 플래그: `--count --offset --country --search-lang --ui-lang --safesearch --freshness(pd|pw|pm|py|기간) --spellcheck=false`. 기본값은 설정 파일의 `country`·`search_lang`·`ui_lang`·`safesearch`(`BRAVE_CLI_COUNTRY` 등)다. 전역: `--config --json --yaml --agent`.

```bash
brave-cli web "go 1.26 릴리스" --country KR --search-lang ko --count 5
brave-cli --agent news "반도체" --freshness pw
brave-cli api web/search -f q=brave -f count=1
```

## 호출 한도(429)

요금제마다 초당·월간 호출 한도가 다르다. 넘으면 서버가 429를 주고 CLI는 `quota` 오류(종료 코드 5)로 "요금제의 호출 한도를 넘었습니다 … 잠시 뒤 다시 시도하거나 요금제를 확인하세요"라고 안내한다. 응답 헤더의 `X-RateLimit-*`는 결과의 `rate_limit`(limit·policy·remaining·reset, 쉼표로 가른 초당·월간 값)로 나온다. 요약·지역·추가 발췌처럼 요금제가 허용하지 않는 기능은 403·422로 오며 각각 `auth`·`invalid_argument`로 분류된다.

## 에이전트 모드·오류

`--agent`(또는 `BRAVE_CLI_AGENT_MODE=true`)면 성공은 `{"status":"success","data":…,"meta":{"total":N}}`, 실패는 표준 오류에 `{"status":"error","error":{"code":…,"message":…}}`다.

| 코드 | 종료 코드 | 뜻 |
|---|---|---|
| `auth`·`not_allowed` | 2 | 토큰 없음·거절(401·403), 허용 목록에 없는 `api` 메서드, env 설정에 저장 시도 |
| `invalid_argument` | 3 | 잘못된 입력(400·422 포함) |
| `not_found` | 4 | 404 |
| `quota` | 5 | 호출 한도(429) |
| `network`·`timeout` | 6 | 네트워크·시간 초과 |
| `error` | 1 | 그 밖 |

## 되돌릴 수 없는 일

이 API에는 쓰기·삭제가 없다. `api`만 열려 있어 `pkg/rawapi`가 거른다 — POST·PUT·PATCH는 사람이 `~/.config/hive-cli/allow.yaml`의 `brave-cli`에 `api POST`처럼 적어 둔 메서드만, DELETE는 allow.yaml로도 열리지 않는다. `pkg/brave`의 `Raw`도 DELETE를 보내지 않는다.

## 설정

[config.yaml.example](config.yaml.example) 참고. `base_url`(`BRAVE_CLI_BASE_URL`)은 프록시·테스트용이고 토큰이 그 주소로 간다.

## 확인 상태

테스트는 httptest 가짜 서버 기준이다. 응답 필드는 Brave 공개 문서 기준이며 실계정 라이브 호출은 하지 않았다.
