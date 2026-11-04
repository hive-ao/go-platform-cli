---
name: grafana-cli
description: Use when the user needs to query Grafana dashboards, folders, datasources, or Loki logs from the command line — e.g., investigating an incident, checking a dashboard's config, listing folders/datasources, or pulling recent error logs by label. Invokes the grafana-cli binary in --agent mode for structured JSON output with predictable exit codes. Read-only only — there is no create/update/delete/alerting command to try, the underlying SDK doesn't support it.
---

# grafana-cli

Grafana 대시보드·폴더·데이터소스와 Loki 로그를 조회 전용으로 다루는 CLI. 쓰기·삭제·alerting 관리 기능은 아예 없다(내부 SDK가 조회 전용).

## 사전 확인

```bash
which grafana-cli   # 없으면 사용자에게 설치 필요 안내
```

설정 파일(`~/.grafana-cli/config.yaml`)이 없으면 `grafana-cli config init --host <url> --token <token>`으로 먼저 생성해야 한다(대화형 프롬프트 회피용으로 플래그를 준다).

## 연결 프로필 — Grafana 인스턴스·조직이 여럿일 때

설정 파일의 `profiles.<이름>.{host,token}`에 연결을 여럿 둘 수 있다. 사용자가 특정 환경(예: 운영·스테이징)을 말하면 먼저 `grafana-cli config profile list --agent`로 프로필 이름을 확인하고 `--profile <이름>`을 붙인다.

- 선택 순서: `--profile` → `GRAFANA_CLI_PROFILE` 환경변수 → 설정 파일 `default.profile` → `default`(= `default.host`/`default.token`). `profiles`가 없는 파일은 프로필 `default` 하나로 동작한다.
- 없는 프로필을 고르면 종료 코드 `1`, `--agent`에서는 `error.code` 400 — 리소스 없음(4)이 아니라 설정 오류다. `config profile list`로 이름을 확인한 뒤 다시 시도한다.
- `--host`·`--token`(및 `GRAFANA_CLI_HOST`·`GRAFANA_CLI_TOKEN`)은 선택된 프로필 값을 덮는다. 프로필에 없는 필드는 `default.*`에서 물려받지 않는다.
- `config init --profile <이름> --host <url> --token <token>`은 그 선택된 프로필에 저장한다(`--profile`을 생략하면 위 선택 순서로 정해진 프로필에 저장된다).
- `config profile list`는 이름·host·기본 여부만 출력하고 토큰은 출력하지 않는다. 없는 `--profile`을 줘도 실패하지 않는다.

```bash
grafana-cli config profile list --agent
grafana-cli dashboard list --query api --profile ops --agent
```

## 항상 `--agent` 플래그를 쓴다

`--agent`를 켜면 `output.format` 설정과 무관하게 항상 JSON을 출력하고, 예측 가능한 종료 코드로 실패를 구분할 수 있다.

## 커맨드

| 커맨드 | 설명 |
|---|---|
| `config init [--host] [--token] [--profile]` | 호스트·토큰을 선택 프로필에 저장 |
| `config profile list` | 연결 프로필 이름·호스트·기본 여부(토큰 제외) |
| `dashboard list [--query]` | 대시보드 검색(제목/태그), 생략 시 전체 |
| `dashboard view <uid>` | 대시보드 상세. `--json`/`--agent`에서만 패널 등 전체 모델 확인 가능 |
| `folder list` / `folder view <uid>` | 폴더 목록/상세 |
| `datasource list` / `datasource view <uid>` | 데이터소스 목록/상세(자격증명 미포함) |
| `loki query-range --datasource <uid> --query <logql>` | 로그 range 조회. `--since`(기본 1h) 또는 `--start`/`--end`, `--limit`(기본 100) |
| `loki query --datasource <uid> --query <logql>` | 로그 순간 조회. `--time`, `--limit` |
| `loki labels --datasource <uid>` | Loki 라벨 이름 목록 |
| `loki label-values --datasource <uid> <label>` | 특정 라벨의 값 목록 |

## 종료 코드

`0`=성공, `2`=인증 오류, `3`=권한 없음, `4`=리소스 없음, `6`=네트워크 오류, `1`=그 외.

## JSON 계약

```json
// 성공
{ "status": "success", "data": { } }

// 오류
{ "status": "error", "error": { "code": 404, "message": "..." } }
```

## 대표 워크플로우 — 장애 조사

```bash
# 1. 관련 대시보드 찾기
grafana-cli dashboard list --query api --agent

# 2. 로그용 데이터소스 확인
grafana-cli datasource list --agent

# 3. 최근 에러 로그 조회 (최근 1시간)
grafana-cli loki query-range --datasource <uid> --query '{app="api"} |= "error"' --agent

# 4. 특정 구간을 더 좁혀서 재조회
grafana-cli loki query-range --datasource <uid> --query '{app="api"}' \
  --start 2026-07-19T00:00:00Z --end 2026-07-19T01:00:00Z --agent
```

로그 타임스탬프는 항상 RFC3339Nano로 반환된다(초 이하 정밀도로 순서 판별 가능).
