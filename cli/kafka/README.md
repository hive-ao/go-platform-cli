# go-kafka-cli

`go-integrations-sdk/pkg/kafka`(조회 전용 클라이언트) 위에 얹은 CLI다. Kafka 클러스터·토픽·컨슈머 그룹을 터미널에서 조회한다. 사람이 직접 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화 도구가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**produce·토픽 생성/삭제/설정 변경·오프셋 커밋 등 운영에 영향을 주는 기능은 제공하지 않는다** — 내부적으로 쓰는 SDK 자체가 조회 전용이기 때문이다. `message peek`도 컨슈머 그룹에 절대 join하지 않는다. 자세한 배경은 [`docs/design.md`](docs/design.md)를 참고한다.

**터널·프록시는 다루지 않는다.** bastion 경유 접속이 필요하면 미리 접속 가능하게 만든 뒤 그 주소를 `--bootstrap-servers`로 넘긴다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 모두 `dist/`에 빌드하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/kafka-cli`로 자동 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 없다면 셸 설정에 추가해야 한다.

설치 후 `~/.kafka-cli/config.yaml`이 없으면(대화형 터미널에서 실행한 경우) bootstrap 서버 주소만 물어본 뒤 최소 설정 파일을 생성한다. 나머지 옵션(`output.*`/`agent.*`)은 [`docs/design.md`](docs/design.md#configyaml-전체-스키마)를 참고해 필요할 때 직접 추가한다. 파이프/CI처럼 비대화형으로 실행되면 생성을 건너뛰고 안내 메시지만 출력한다.

## 릴리스 (GitHub Release)

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리를 빌드해 이 저장소의 GitHub Release에 `kafka-cli-darwin-arm64`·`kafka-cli-darwin-amd64`·`kafka-cli-linux-arm64`·`kafka-cli-linux-amd64`로 올린다. linux도 릴리스에서 바이너리를 받아 쓸 수 있다. 비공개 SDK는 저장소 시크릿 `SDK_GITHUB_TOKEN`으로 받는다.

## 설정

설정 파일 기본 경로는 `~/.kafka-cli/config.yaml`이며, `--config` 플래그로 다른 경로를 지정할 수 있다.

```bash
kafka-cli config init
```

bootstrap 서버 주소(쉼표 구분)만 입력받아 저장한다. `--bootstrap-servers`/`--client-id` 플래그로 미리 값을 줄 수도 있다. 이미 설정 파일이 있으면 `default.bootstrap_servers`/`default.client_id`만 갱신하고 `output.*`/`agent.*` 등 나머지 설정은 그대로 둔다.

우선순위: `CLI 플래그 > KAFKA_CLI_* 환경변수 > config.yaml`

`KAFKA_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다. 이 값이 있으면 설정을 파일에 저장하는 명령은 종료 코드 2로 거절한다.

### 연결 프로필 (클러스터 여럿)

클러스터(환경)가 여럿이면 최상위 `profiles.<이름>`에 `bootstrap_servers`·`client_id`를 나눠 적는다. **`profiles`가 없는 기존 파일은 프로필 `default`로 읽어 동작이 그대로다.**

```yaml
default:
  profile: dev             # 기본 프로필 (생략하면 default = 위 default.bootstrap_servers/client_id)
  timeout: 30
profiles:
  dev:
    bootstrap_servers: ["dev-kafka:9092"]
  prod:
    bootstrap_servers: ["prod-kafka-1:9092", "prod-kafka-2:9092"]
    client_id: kafka-cli-prod
```

- 선택 순서: `--profile` → `KAFKA_CLI_PROFILE` → `default.profile` → `default`. 없는 프로필은 오류(`--agent`에서는 code `"profile"`, exit 5).
- `--bootstrap-servers`·`--client-id`·`KAFKA_CLI_BOOTSTRAP_SERVERS`·`KAFKA_CLI_CLIENT_ID`는 선택된 프로필 값을 덮는다.
- 프로필에 없는 필드는 `default.*`로 채우지 않는다(다른 클러스터 값과 섞이지 않게). `default.timeout`·`output`·`agent`는 전역이다.
- `kafka-cli config profile list` — 프로필 이름·bootstrap 서버·기본 여부(`client_id`는 출력하지 않는다).
- `config init`은 지금처럼 `default.*`(프로필 `default`)에만 저장한다. 다른 프로필은 파일에 직접 적는다.

## 사용법

```bash
kafka-cli --help
```

### 전체 커맨드

| 커맨드 | 설명 |
|---|---|
| `config init [--bootstrap-servers] [--client-id]` | bootstrap 서버 주소를 입력받아(생략 시 프롬프트) 설정 파일에 저장 |
| `config profile list` | 연결 프로필 이름·bootstrap 서버·기본 여부 조회 |
| `cluster info` | 브로커 목록·컨트롤러·토픽 수 조회 |
| `topic list` | 토픽 목록(파티션 수·복제 계수) 조회 |
| `topic view <name>` | 파티션별 리더·복제본·ISR 조회 |
| `topic config <name>` | 토픽 설정값 조회 |
| `topic offsets <name>` | 파티션별 start/end 오프셋 조회 |
| `group list` | 컨슈머 그룹 목록 조회 |
| `group view <id>` | 멤버·상태·파티션별 lag 조회 |
| `message peek <topic> [--partition] [--mode earliest\|latest\|offset] [--offset] [--limit]` | 컨슈머 그룹 미가입 메시지 조회. `--mode`는 기본 `latest`, `--limit`은 기본 10 |

### 예시

```bash
# 클러스터 정보
kafka-cli cluster info

# 토픽 목록/상세
kafka-cli topic list
kafka-cli topic view orders

# 컨슈머 그룹 lag 확인
kafka-cli group view orders-consumer

# 최근 메시지 10개 미리보기 (그룹 join 없음)
kafka-cli message peek orders --mode latest --limit 10

# 특정 오프셋부터 조회
kafka-cli message peek orders --partition 0 --mode offset --offset 1000
```

## 출력 형식

일반 모드에서는 사람이 읽기 좋은 human(텍스트/테이블) 형식이 기본이다. `config.yaml`의 `output.format`(`human` | `json` | `yaml`) 또는 매 실행 시 `--json`/`--yaml` 플래그로 바꿀 수 있다.

```bash
kafka-cli topic list            # human (테이블)
kafka-cli topic list --json     # JSON
kafka-cli topic list --yaml     # YAML
```

**`--agent`가 켜지면 이 설정과 무관하게 항상 JSON으로 고정된다.**

## AI 에이전트 모드

`--agent` 플래그(또는 `KAFKA_CLI_AGENT_MODE=true`, `config.yaml`의 `agent.enabled: true`)를 주면 항상 JSON으로만 결과를 출력해 n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.

```bash
kafka-cli topic list --agent
echo $?   # 0=성공, 6=타임아웃/네트워크 오류(연결 거부 포함), 1=그 외
```

성공/오류 JSON 구조는 [`docs/design.md`](docs/design.md#ai-에이전트-모드)를 참고한다.
