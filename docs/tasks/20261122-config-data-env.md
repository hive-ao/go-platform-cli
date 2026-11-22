# 설정 파일 내용을 env로 받기 — `<NAME>_CLI_CONFIG_DATA`

## 요구

- 하이브 할일 #995c3bfe(하이브 #977a75d0 「실행기 MCP 분산」에서 넘어옴). 하이브 표준 문서는 hive 저장소 `docs/design-mcp-cli-standard.md` 「런타임 설정 — `HIVE_CLI_CONFIG`」.
- 사람(11-22, 원문): "키는 메인 것을 봐야지!"
- 사람 결정 답(11-22, 원문): "1 채택 — 메모리만: 실행기 하이브가 `hivectl mcp call`용 MCP 프로세스를 띄울 때 메인에서 받은 키를 env로만 넣고 디스크에 쓰지 않는다 — 재기동·재연결 때 다시 받는다"

## 사실 (코드 확인)

- `config schema·get·export·apply·verify` 표준 접점은 이 저장소에 없다. go-mcp-server의 `*-mcp` 래퍼(`pkg/climcp/config.go`·`yamlconfig.go`)에 있고, 래퍼가 원본 CLI의 YAML 설정 파일을 쓴다. 래퍼는 `climcp.Run`으로 원본 CLI를 자식 프로세스로 부른다(env는 물려받는다).
- 하이브 표준 원칙 1: 「원본 MCP·CLI는 하이브를 모른다. 원본에 하이브 전용 명령·경로·환경 변수를 넣지 않는다.」 그래서 `HIVE_CLI_CONFIG`라는 이름은 원본 CLI에 넣을 수 없다.
- 각 CLI는 설정을 `--config <경로>` 또는 기본 경로의 YAML에서 읽는다(`cli/<이름>/internal/config/resolve.go`의 `readFile`·`configPath` 등). 개별 env(`GITLAB_CLI_TOKEN`·`GITLAB_CLI_HOST`·`GITLAB_CLI_PROFILE` 등)는 파일을 읽은 뒤 선택된 프로필 위에 덮는다.
- 하이브 카탈로그의 표준 설정(`configure.method: standard`) 가운데 이 저장소 CLI는 12개다: aws·cloudflare·dooray·ga4·github·gitlab·grafana·kafka·mariadb·slack·sonar·youtube. diskman·sshman은 다른 저장소다.

## 결정 (계획자 판단)

1. **몫을 나눈다.**
   - 이 저장소(원본 CLI): 하이브를 모르는 일반 기능으로 **설정 파일 내용 전체를 env 하나로 받는다.** 이름은 `<NAME>_CLI_CONFIG_DATA`이고, 값은 그 CLI 설정 파일과 같은 YAML 내용이다.
   - go-mcp-server(`*-mcp` 래퍼): `HIVE_CLI_CONFIG`(표준 JSON)를 받아 메모리에서 그 CLI의 YAML로 바꾸고, 자식 CLI env의 `<NAME>_CLI_CONFIG_DATA`로 넘긴다. `config schema`에 `env_config:true`를 낸다. 그 저장소 계획자에게 백로그로 넘긴다.
   - 이유: 표준 JSON을 YAML로 바꾸는 코드(apply)는 이미 래퍼에 있다. 원본 CLI는 원칙 1을 지킨다.
2. **env 이름** `<NAME>`은 CLI 디렉터리 이름을 대문자로 쓴다. 이미 쓰는 접두어(`GITLAB_CLI_`·`SONAR_CLI_` 등)와 같다. 새로 생기는 접두어는 `AWS_CLI_`·`CLOUDFLARE_CLI_`·`MARIADB_CLI_`다.
3. **env가 있으면 다음처럼 동작한다.**
   - 설정 파일(`--config`·기본 경로)을 읽지 않고 env 내용을 같은 파서로 읽는다. 옛 형식(`default.host` 등)도 파일과 똑같이 받는다.
   - 파일을 쓰는 명령(`config init`·프로필 추가 등 설정을 저장하는 길 전부)은 쓰지 않고 오류를 낸다. 코드는 사용법 오류(2)이고, 메시지에 env 이름을 적는다. 디스크에 아무것도 남기지 않는 것이 이 기능의 목적이다.
   - 개별 env(`*_CLI_TOKEN`·`*_CLI_PROFILE` 등)와 플래그는 지금처럼 그 위에 덮는다.
   - `--config`와 env가 함께 있으면 env가 이긴다. 래퍼가 env로 넘기는 것이 명시적인 의도다.
   - env 값이 빈 문자열이면 없는 것으로 본다. YAML 파싱에 실패하면 실패(1)이고, 메시지에 env 이름을 적는다. 값 내용은 비밀이라 적지 않는다.
4. **공용 헬퍼.** 12개 CLI가 같은 규칙을 따르도록 새 독립 모듈 `pkg/configsrc`를 둔다. 하는 일은 「env 값이 있으면 그 바이트를, 없으면 파일을 읽는다」와 「env가 있으면 쓰기를 거절한다」 둘이다. `go.work`의 `use`와 `Makefile`의 `PKGS`에 등록한다(`docs/design.md` 「새 CLI를 더할 때」와 같은 방식).
5. **파일 칸**(ga4 자격증명 JSON·youtube 토큰 등 `kind:file`)의 값은 계약상 경로다. 이번 범위에서 경로 문자열은 그대로 두고, 그 파일 내용까지 메모리로 넘기는 일은 하지 않는다. youtube의 `token.json`처럼 CLI가 스스로 갱신해 쓰는 상태 파일도 같다 — 이번에는 설정 YAML만 다룬다. 래퍼가 그런 CLI에 `env_config:true`를 낼지는 go-mcp-server 계획자가 정한다.

## 조각

| id | 할 일 | 선행 |
|---|---|---|
| A | `pkg/configsrc` 모듈 + gitlab·github에 적용(하이브 기본 설치 CLI라 먼저) | — |
| B | 나머지 10개 CLI 적용: aws·cloudflare·dooray·ga4·grafana·kafka·mariadb·slack·sonar·youtube | A |

## 완료 기준

- 설정 파일이 없는 빈 `HOME`에서 `<NAME>_CLI_CONFIG_DATA`만 주면 CLI 조회 명령이 실제 서버에 붙어 돈다. 끝난 뒤 `HOME` 아래에 아무 파일도 생기지 않는다.
- env가 있을 때 설정을 쓰는 명령은 2로 끝나고 파일을 만들지 않는다.
- 개별 env 덮기와 프로필 선택이 파일일 때와 똑같이 동작한다.
- `make build vet test` 통과.

## 진행 상태

- [x] A `pkg/configsrc` + gitlab·github — 커밋 a643ab6(#e57d643a)
  - 실측 gitlab: 빈 `HOME` + `GITLAB_CLI_CONFIG_DATA`로 `project list`가 실서버 목록을 돌려줬고, `HOME` 아래 CLI가 만든 파일 없음.
  - 실측 github(계획자, 2026-11-22): 빈 `HOME` + `GITHUB_CLI_CONFIG_DATA`(`~/.github-cli/config.yaml` 내용)로 `go run ./cli/github/cmd repo list --json`이 실토큰으로 저장소 목록을 돌려줬다. `HOME` 아래엔 Go 도구의 telemetry 파일만 생겼고 CLI가 만든 파일은 없다.
  - 쓰기 거절(`CheckWritable`)은 pkg에만 있다 — 두 CLI에 설정을 쓰는 명령이 없다(`config`는 조회, credential `store`·`erase`는 무동작).
  - 함정: github-cli 설정 기본 경로는 `~/.github-cli/config.yaml`이다(`~/.config/` 아래가 아니다).
- [x] B 나머지 10개 CLI — 커밋 fb71cfb·af17528(#a722ccf2)
  - 실측 grafana·sonar(계획자, 2026-11-22): 빈 `HOME` + `GRAFANA_CLI_CONFIG_DATA`·`SONAR_CLI_CONFIG_DATA`로 `folder list`·`project list`가 실서버 목록을 돌려줬다. 같은 env로 `grafana config init`은 「환경변수로 주어져 파일에 저장할 수 없습니다」로 2에 끝났고, `HOME` 아래 CLI가 만든 파일 없음(Go telemetry만).
  - 나머지 8개(aws·cloudflare·dooray·ga4·kafka·mariadb·slack·youtube)는 같은 `pkg/configsrc` 경로 + 단위 테스트(env 파싱·오류에 값 비노출)까지 — 실서버는 보지 않았다.
  - 함정: 셸에서 `HOME=<빈 곳> X="$(cat ~/…)"`처럼 쓰면 `~`가 빈 HOME으로 풀린다 — 설정 내용은 절대경로로 읽는다.
- [x] 릴리스(사람 — 버전 올리기) 뒤 하이브 #977a75d0 스레드에 CLI별 버전을 남긴다(계획자, 2026-11-22)

## 릴리스 (2026-11-22)

- 사람 결정(「한다」): develop push → main ff → env 변경이 든 12개 CLI minor 릴리스.
- ✅ 결과: `develop`·`main` ff push(`7a247eb`) → 태그·비공개 Release·공개 `hive-ao/hive-releases` 12개 모두 성공 — aws v0.5.0 · cloudflare v0.3.0 · dooray v0.8.0 · ga4 v0.4.0 · github v0.8.0 · gitlab v0.13.0 · grafana v0.4.0 · kafka v0.3.0 · mariadb v0.4.0 · slack v0.5.0 · sonar v0.3.0 · youtube v0.3.0.
- go-mcp-server #3469c4af(`*-mcp` 래퍼 10개) 완료 — 커밋 `d7359f0`(feat/config-standard), ga4·youtube를 뺀 10개가 `env_config:true`. 원문 #6cbff3bd도 닫혔다.
- 이 저장소 몫은 끝났다. 남은 것은 go-mcp-server 경로 몫이다 — 진짜 CLI 실측 #457b9327(중단, 세션 권한 막힘)·mcp 릴리스(사람).
