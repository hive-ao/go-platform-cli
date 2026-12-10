# weather-cli

[Open-Meteo](https://open-meteo.com) 위에 얹은 **읽기 전용** 날씨 CLI다. 예보·대기질·과거 관측·지명 찾기와 범용 `api` 명령을 한다. **키 없이** 부른다. 사람용 표 출력과, 자동화가 부르는 `--agent`(항상 JSON, 프롬프트 없음)를 함께 지원한다. API 클라이언트는 이 저장소 [`pkg/openmeteo`](../../pkg/openmeteo)다.

## 빌드·설치

```bash
./build.sh   # dist/에 darwin 바이너리를 만들고 ~/.local/bin/weather-cli로 설치
make build vet test   # 저장소 루트에서
```

## 명령

| 명령 | API | 비고 |
|---|---|---|
| `forecast` | `v1/forecast` | 현재·시간별·일별. `--current --hourly --daily`(변수 목록), `--days`(≤16), `--past-days`(≤92), `--timezone`(기본 auto), 단위 `--temperature-unit --wind-speed-unit --precipitation-unit`, `--model`. 변수를 안 주면 현재 + 3일 일별 |
| `air` | `v1/air-quality` | PM10·PM2.5·오존·자외선·AQI. `--current --hourly --days --past-days --domains`. 일별 변수는 없다. 안 주면 현재 값 |
| `history` | `v1/archive` | 지난 날짜 관측 재분석. `--start --end`(YYYY-MM-DD, 필수) `--hourly --daily` 단위·`--model`. 안 주면 일별 요약 |
| `geocode <이름>` | `v1/search` | 지명 → 좌표. `--count`(기본 5) `--language`(기본 ko) `--country-code` |
| `api <경로>` | 임의 경로 | GET·HEAD 그대로 · POST·PUT·PATCH는 허용 목록 · DELETE 불가. 경로로 API 묶음(주소)을 고른다(`v1/marine`·`v1/flood`·`v1/elevation` 등) |
| `auth status [--verify]` | — | 「키 없음(무료·비상업 조건)」/「상업 키 사용」과 호출 주소 |

위치는 `forecast`·`air`·`history`에서 `--lat`/`--lon`, `--place <이름>`(지오코딩 첫 결과), 둘 다 없으면 설정의 기본 위치(`location`)다. 전역: `--config --json --yaml --agent`.

```bash
weather-cli forecast --place Seoul
weather-cli forecast --lat 37.57 --lon 126.98 --hourly temperature_2m,precipitation_probability --days 2 --agent
weather-cli air --place 서울특별시
weather-cli history --place Busan --start 2024-07-01 --end 2024-07-07
weather-cli geocode 서울특별시 --agent
weather-cli api v1/elevation -f latitude=37.57 -f longitude=126.98
```

- `weather_code`(WMO)가 있으면 한국어 설명 `weather_code_text`가 함께 나온다.
- 지오코딩은 한글 줄임 이름 「서울」에 빈 결과를 준다. 이때 `not_found`(종료 코드 4)와 「영문 이름이나 행정구역 전체 이름(예: 서울특별시)으로 다시」 안내가 나온다(`Seoul`·`서울특별시`는 된다).
- 변수 이름을 틀리면 API의 `reason`이 그대로 오류 문구에 실린다(종료 코드 3).

## 인증·상업 키

키 없이 무료 주소(`api.open-meteo.com` 등)를 부른다 — 비상업 조건, 하루 10,000회·시간 5,000회·분 600회. 한도를 넘으면 429 → `quota`(종료 코드 5)로 안내한다. 상업 용도면 선택 칸 `apikey`(상업용 키)를 넣는다: 값이 있으면 상업용 주소(`customer-*`)로 바꿔 `&apikey=`를 붙여 부른다(코드 변경 없이 설정만). 키는 `WEATHER_CLI_APIKEY` > `WEATHER_CLI_CONFIG_DATA` > 설정 파일 순이고, 출력·오류에는 끝 4자만 보인다. 하이브는 키 저장소의 값을 `WEATHER_CLI_APIKEY`로 넣는다(이 CLI는 하이브를 모른다).

## 출처 표기(CC BY 4.0)

Open-Meteo 자료는 CC BY 4.0이다. 사람용 출력의 끝에 `Weather data by Open-Meteo.com, CC BY 4.0` 한 줄을, `--json`·`--yaml`·`--agent` 출력에 `attribution` 칸을 넣는다(`api`는 `{response, attribution}`).

## 개인 정보

기본 위치(`location`)는 설정 값으로만 두고 출력·로그에 찍지 않는다. 기본 위치로 부른 결과에서는 API가 돌려준 격자 좌표(`latitude`·`longitude`·`elevation`)도 빼고, `auth status`는 설정 여부(`default_location_set`)만 보인다. `--place`·`--lat/--lon`으로 사람이 직접 준 위치는 그대로 보인다.

## 에이전트 모드·오류

`--agent`(또는 `WEATHER_CLI_AGENT_MODE=true`)면 성공은 `{"status":"success","data":…,"meta":{"total":N}}`, 실패는 표준 오류에 `{"status":"error","error":{"code":…,"message":…}}`다.

| 코드 | 종료 코드 | 뜻 |
|---|---|---|
| `auth`·`not_allowed` | 2 | 상업 키가 틀림(401·403·「API key」 400), 허용 목록에 없는 `api` 메서드 |
| `invalid_argument` | 3 | 잘못된 입력(위치 없음·범위 밖·날짜 형식·API 400의 reason) |
| `not_found` | 4 | 지명 없음(지오코딩 빈 결과)·404 |
| `quota` | 5 | 호출 한도(429) |
| `network`·`timeout` | 6 | 네트워크·시간 초과 |
| `error` | 1 | 그 밖 |

## 되돌릴 수 없는 일

이 API에는 쓰기·삭제가 없다. `api`만 열려 있어 `pkg/rawapi`가 거른다 — POST·PUT·PATCH는 사람이 `~/.config/hive-cli/allow.yaml`의 `weather-cli`에 `api POST`처럼 적어 둔 메서드만, DELETE는 allow.yaml로도 열리지 않는다. `pkg/openmeteo`의 `Raw`도 DELETE를 보내지 않는다.

## 설정

[config.yaml.example](config.yaml.example) 참고. `base_url`(`WEATHER_CLI_BASE_URL`)은 프록시·테스트용이고 키가 그 주소로 간다.

## 확인 상태

테스트는 httptest 가짜 서버(고정 응답) 기준이다. 키 없이 부르는 무료 주소는 이 기계에서 실제로 한 번 확인했다(설계 문서 「확인」).
