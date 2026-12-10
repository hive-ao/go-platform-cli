# weather-cli 설계

Open-Meteo(키 없음) 날씨 CLI. 하이브 할일 #8db1d750, 주제 #ffdc6ed0. 사용법은 [README](../README.md).

## 요구(사람 원문, 2026-12-10)

- 「날씨, 뉴스, 증시 mcp 이건 api 키 없이 무료로 그냥 가져올수있는 정보가 있다면 고려해본다.」
- 결정 답: 「날씨 CLI·MCP만 Open-Meteo로 키 없이 만들고 뉴스는 Brave로 대신하며 증시는 만들지 않는다」
- 공통: 「단순하게 만들지마라 api 연동이다.」 · 「하이브 키관리가 있는 데 거기에 키 정보나 개인 정보를 등록해서 사용해야」

## 구조

| 위치 | 역할 |
|---|---|
| `pkg/openmeteo` | 클라이언트(표준 라이브러리만). 예보·지오코딩·대기질·아카이브 메서드 + 범용 `Raw` |
| `cli/weather/internal/cli` | 명령(`forecast`·`air`·`history`·`geocode`·`api`·`auth status`), 위치 해석(`location.go`), 출력·오류 분류(`util.go`) |
| `cli/weather/internal/config` | 설정(`~/.weather-cli/config.yaml`·`WEATHER_CLI_*`·`WEATHER_CLI_CONFIG_DATA`) |

## 결정

| 결정 | 이유 |
|---|---|
| 클라이언트는 `pkg/openmeteo`, SDK(go-integrations-sdk)에 넣지 않는다 | 저장소 결정(`docs/design.md`) — 새 클라이언트는 이 저장소 `pkg/<이름>` |
| 키 없이 무료 주소, 선택 칸 `apikey`가 있으면 상업용 주소(`customer-*` + `&apikey=`) | 상업 문법은 무료와 같고 호스트 앞에 `customer-`만 붙는다(검토에서 가짜 키로 「The supplied API key is invalid.」 재현). 하이브가 유료 제품이 되면 코드 변경 없이 설정만으로 옮긴다 |
| API 묶음(예보·지오코딩·대기질·아카이브·marine·flood·climate·ensemble)마다 호스트가 다르다 — `Raw`는 경로(`v1/…`)로 묶음을 고른다 | 범용 `api`가 이 API 전체를 덮는다. 모르는 경로는 예보 주소 |
| `--place`는 지오코딩 첫 결과, 빈 결과면 `not_found` + 「영문 이름이나 행정구역 전체 이름(예: 서울특별시)으로 다시」 | 실측(2026-12-10): 한글 줄임 이름 「서울」은 빈 결과, `Seoul`·`서울특별시`는 서울특별시를 첫 결과로 준다. 이름 바꾸기 표를 손으로 만들지 않는다 |
| 위치 우선순위: `--lat/--lon` > `--place` > 설정 `location`. `--lat`·`--lon`은 쌍, `--place`와 같이 못 쓴다 | 모호함을 막는다 |
| 설정 기본 위치로 부른 결과에서 격자 좌표(`latitude`·`longitude`·`elevation`)를 뺀다. `auth status`는 설정 여부만 | 기본 위치는 개인 정보 — 출력·로그에 찍지 않는다(할일 지시). API가 돌려주는 격자 좌표는 집 위치와 거의 같다 |
| 출처: 사람용 출력 끝 한 줄, JSON·YAML·`--agent`에 `attribution`(`api`는 `{response, attribution}`) | 자료가 CC BY 4.0 |
| 변수를 안 주면 기본 변수 묶음(forecast: 현재 + 3일 일별, air: 현재, history: 일별) | 에이전트가 변수 이름을 몰라도 한 번에 쓸 수 있게. 이름을 주면 그대로 넘기고 틀리면 API `reason`을 그대로 보인다(변수 이름 표를 따로 두지 않는다) |
| `weather_code`에 한국어 설명 `weather_code_text`를 곁들인다(WMO 표 28종, `pkg/openmeteo.WeatherCodeText`) | 숫자 코드만으로는 에이전트·사람이 읽기 어렵다. 원 값은 그대로 둔다 |
| 429(하루 한도 포함)는 `quota`(종료 5)와 한도 숫자·대처 안내. 400의 `reason`은 그대로. 키 오류(400 「API key」·401·403)는 `auth`(2) | 한도·오류 구분을 분명히 |
| 오류·로그에 키를 싣지 않는다(요청 주소가 든 전송 오류에서 키를 `***`로 가림, `-f apikey=`는 버린다) | 키가 쿼리 문자열로 간다 |
| `auth login`·`logout`은 없다, `auth status [--verify]`만 | 키 없이 쓰는 CLI. 상업 키는 하이브 키 저장소가 환경변수로 넣는다. `--verify`는 개인 위치를 보내지 않도록 (0,0)의 현재 기온 한 값을 부른다 |
| 쓰기·삭제 없음. `api`는 `pkg/rawapi` 그대로(GET·HEAD 열림, 나머지는 allow.yaml `api <METHOD>`, DELETE 불가) | 저장소 공통 장치. Open-Meteo는 GET 읽기 API뿐이라 따로 막을 경로는 없다 |

## 확인

- 테스트: `pkg/openmeteo`(자원마다 가짜 서버, `apikey` 유무에 따른 주소 전환 — 전송 계층을 가로채 요청 URL 대조, 오류·키 비노출, 경로→묶음 라우팅), `cli/weather`(명령마다 가짜 응답, `--place`→geocode→forecast 연결, `attribution`, 기본 위치 비노출, 오류 분류·종료 코드, `api` 게이트).
- 이 기계 실측은 할일 메모의 「검증:」 줄에 있다.
