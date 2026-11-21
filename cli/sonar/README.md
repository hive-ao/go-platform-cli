# go-sonar-cli

`go-integrations-sdk/pkg/sonarqube`(조회 전용 클라이언트) 위에 얹은 CLI다. SonarQube의 품질 게이트·이슈·커버리지·지표·규칙을 터미널에서 조회한다. **자체 설치형(Server)과 SonarQube Cloud를 같은 명령으로** 쓴다. 사람이 쓰는 모드와, n8n·Claude Code·MCP 서버가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**조회 전용이다.** 이슈 상태 변경(확인·오탐 처리)·프로젝트 생성은 없다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 `dist/`에 빌드하고, 현재 아키텍처의 것을 `~/.local/bin/sonar-cli`로 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 있어야 한다. 설치 후 `~/.sonar-cli/config.yaml`이 없고 대화형 터미널이면 `config init`을 이어서 실행한다.

### 로컬 개발

`go.mod`는 SDK를 `pkg/sonarqube/v0.1.0` 태그로 고정하므로 `go.work` 없이 빌드된다. 비공개 모듈이라 `GOPRIVATE=github.com/hive-ao/*`가 필요하다.

```bash
go build ./... && go vet ./... && gofmt -l . && go test ./...
```

SDK를 함께 고칠 때만 저장소 루트에 `go.work`를 둔다(`.gitignore`에 있어 커밋되지 않는다).

```text
go 1.25.0

use .

replace github.com/hive-ao/go-integrations-sdk/pkg/sonarqube v0.1.0 => ../go-integrations-sdk/pkg/sonarqube
```

## 토큰 준비

SonarQube 우상단 사용자 메뉴 › **My Account** › **Security** 에서 사용자 토큰을 만든다. 인증은 `Authorization: Bearer <토큰>`이다(Server 10.x 이상, Cloud 공통). 토큰은 설정 파일(권한 600)이나 환경변수에만 두고 저장소·문서·로그에 넣지 않는다.

## 설정

설정 파일 기본 경로는 `~/.sonar-cli/config.yaml`(`--config`로 변경)이고 전체 항목은 [`config.yaml.example`](config.yaml.example)에 있다. `default`와 이름 붙은 `profiles.<이름>`으로 인스턴스를 여럿 둔다.

**Server(자체 설치)** — 로컬 Docker(`sonarqube:community`)든 사내 서버든 URL과 토큰이면 된다.

```yaml
default:
  url: http://localhost:9000
  token: squ_xxx
```

**Cloud** — 조직 키(`organization`)가 필수다. `url` 호스트가 `sonarcloud.io`·`sonarqube.us`이면 `type`은 생략해도 cloud로 판별한다.

```yaml
profiles:
  cloud:
    url: https://sonarcloud.io
    token: sqa_xxx
    type: cloud
    organization: my-org
```

```bash
sonar-cli config init                                   # default 프로필을 프롬프트로 입력
sonar-cli config init --profile cloud --url https://sonarcloud.io --type cloud --organization my-org --token $TOKEN
sonar-cli --profile cloud project list
```

| config.yaml (프로필) | 환경변수 | 플래그 |
|---|---|---|
| `url` | `SONAR_CLI_URL` | `--url` |
| `token` | `SONAR_CLI_TOKEN` | — (프로세스 목록에 노출되므로 플래그가 없다) |
| `type` | `SONAR_CLI_TYPE` | `--type` |
| `organization` | `SONAR_CLI_ORGANIZATION` | `--organization` |
| `timeout` | `SONAR_CLI_TIMEOUT` | — |
| (프로필 선택) | `SONAR_CLI_PROFILE` | `--profile` |
| `output.format` | `SONAR_CLI_OUTPUT` | `--json` · `--yaml` |
| `agent.enabled` | `SONAR_CLI_AGENT_MODE` | `--agent` |

우선순위: `CLI 플래그 > SONAR_CLI_* 환경변수 > 선택한 프로필`. `type: cloud`인데 `organization`이 비면 요청 전에 `invalid_argument`로 실패한다.

`SONAR_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다. 이 값이 있으면 설정을 파일에 저장하는 명령은 종료 코드 2로 거절한다.

## 명령

| 명령 | 설명 |
|---|---|
| `config init [--profile] [--url] [--type] [--organization] [--token]` | 프로필 저장 (다른 프로필은 보존) |
| `project list [--query] [--limit]` | 프로젝트 검색 (Cloud는 조직 범위) |
| `qualitygate status <project>` | 게이트 상태와 실패한 조건(지표·기준값·실제값) |
| `issue list <project> [--new-code] [--severity] [--type] [--file] [--limit]` | 미해결 이슈 |
| `measure get <project> [--metrics]` | 지표 값. 기본: `coverage`·`new_coverage`·`new_lines_to_cover`·`new_uncovered_lines`·`bugs`·`vulnerabilities`·`code_smells`·`duplicated_lines_density` |
| `coverage files <project> [--new-code] [--limit]` | 미커버 줄 많은 파일 순 |
| `coverage lines <fileKey> [--from] [--to]` | 파일의 미커버 줄 번호와 새 코드 여부 (소스 본문 없음) |
| `rule view <ruleKey>` | 규칙 이름·설명(텍스트)·심각도·고치는 법 |

- 프로젝트 단위 명령은 `--branch` 또는 `--pull-request`를 받는다. 둘 다 비면 기본 브랜치.
- `--limit` 기본: 이슈 50(최대 500), 커버리지 파일 20, 프로젝트 50. 이슈 응답의 `meta.total`은 서버의 전체 일치 수, `meta.truncated`는 잘렸는지다.
- `--severity`는 `HIGH`·`MEDIUM`·`LOW`(10.x 영향도)와 `BLOCKER`·`CRITICAL`·`MAJOR`·`MINOR`·`INFO`(옛 심각도)를 쉼표로 받는다. 응답의 `severity`는 영향도가 있으면 그 최고값, 없으면 옛 심각도다.
- 이 CLI의 필터는 모두 명시한 것만 적용된다. "새 코드 + 심각도 HIGH 이상" 같은 토큰 절약 기본값은 호출하는 MCP 서버가 정한다.

```bash
sonar-cli qualitygate status my-project --pull-request 42
sonar-cli issue list my-project --new-code --severity HIGH,BLOCKER,CRITICAL --limit 30
sonar-cli coverage files my-project --new-code
sonar-cli coverage lines my-project:src/main/Foo.java --from 100 --to 200
sonar-cli rule view java:S1481
```
| `api <경로> [-X 메서드] [-f k=v] [--input 파일]` | web API를 직접 부른다. GET·HEAD 그대로, POST·PUT·PATCH는 **허용 목록 `api POST` 등**, DELETE는 늘 막힘 — 아래 「api」 |

### api — 범용 호출

타입 명령에 없는 조회·변경은 `sonar-cli api`로 한다(새 조회마다 SDK·명령을 더하지 않는다). 위험한 것만 CLI가 거른다.

```bash
sonar-cli api api/projects/search -f ps=5
sonar-cli api api/issues/search -f componentKeys=<키>
```

| 호출 | 판정 |
|---|---|
| GET·HEAD | 그대로 보낸다 |
| POST·PUT·PATCH | 기본으로 막힌다(`not_allowed`). 사람이 `~/.config/hive-cli/allow.yaml`의 `sonar-cli:` 아래에 `- api POST`처럼 메서드를 적으면 열린다 — 경로 단위로는 열지 않는다 |
| DELETE | 늘 막힌다 — allow.yaml로도 열리지 않는다 |

- `-X`(기본 GET) · `-f key=value`(쿼리, 반복) · `--input <파일|->`(본문, POST·PUT·PATCH만).
- 경로는 호스트 뒤 부분만 받는다 — `://`·맨 앞 `//`·`\`가 있으면 요청 없이 거부한다. 앞 `/`는 있어도 없어도 된다.
- 응답이 JSON이면 JSON을, 아니면 문자열을 돌려준다(`--agent`는 `data`에).
- 값이 노출되는 GET 경로는 알려진 것이 없어 막는 경로가 없다. 찾으면 `cli/sonar/internal/cli/apicmd/api.go`의 `policy`에 이유와 함께 더한다.

## AI 에이전트 모드

`--agent`(또는 `SONAR_CLI_AGENT_MODE=true`)면 항상 JSON이다.

```json
{"status": "success", "data": {"issues": [{"key": "AX…", "rule": "java:S1481", "severity": "MEDIUM", "component": "p:src/Foo.java", "line": 12, "message": "…"}], "total": 1, "truncated": false}, "meta": {"total": 1}}
```

오류는 stderr에 `{"status":"error","error":{"code":"…","message":"…"}}`로 나온다.

| code | 원인 | 종료 코드 |
|---|---|---|
| `auth` | HTTP 401/403 (토큰 없음·만료·권한 부족) | 2 |
| `invalid_argument` | url 미지정, cloud인데 organization 없음, 없는 프로필, 잘못된 type, HTTP 400 | 3 |
| `not_found` | HTTP 404 (프로젝트·파일·규칙 키 오류) | 4 |
| `quota` | HTTP 429 | 5 |
| `timeout` · `network` | 요청 시간 초과 · 연결 실패 | 6 |
| `error` | 그 밖 | 1 |

## 릴리스

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리 4개(`sonar-cli-<os>-<arch>`)를 빌드해 Release에 올린다. 비공개 SDK는 시크릿 `SDK_GITHUB_TOKEN`으로 받는다.
