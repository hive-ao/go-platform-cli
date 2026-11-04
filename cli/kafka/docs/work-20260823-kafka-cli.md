# go-kafka-cli — 초기 구현 계획

`kafka-mcp` 기능 2단계. `go-integrations-sdk/pkg/kafka`(1단계, 별도 저장소) 위에 얹는 CLI.

전체 기능 진행 상태는 `go-mcp-server`의 [`docs/features/kafka-mcp.md`](../../go-mcp-server/docs/features/kafka-mcp.md)가 소유한다. 이 문서는 `go-kafka-cli` 저장소 안에서의 개별 작업만 다룬다.

## 전제

- **선행 조건:** `go-integrations-sdk/pkg/kafka`가 먼저 완료돼야 한다.
- **`localhost:9092` 기준.** 접속 경로(터널·프록시)는 이 CLI의 관심사가 아니다 — `pkg/kafka`가 받는 `BootstrapServers`를 그대로 전달할 뿐이다.
- **조회 전용.** SDK에 쓰기 함수가 없어 쓰기 커맨드를 만들 수 없다.


`go-kafka-cli` 저장소를 만들 때 **이 절을 그 저장소의 `docs/work-20260823-kafka-cli.md`로 옮긴다.**

- 구조·관례는 `go-grafana-cli`를 그대로 따른다 (조회 전용 SDK 위에 얹은 CLI).
- 설정: `~/.kafka-cli/config.yaml`, `kafka-cli config init`으로 생성. 우선순위 `플래그 > KAFKA_CLI_* 환경변수 > config.yaml`.
- 설정 키는 `default.bootstrap_servers`(쉼표 구분), `default.client_id`, `default.timeout_seconds`뿐이다. **접속 경로(터널·프록시) 관련 키는 두지 않는다.**
- `build.sh` → `~/.local/bin/kafka-cli` (arm64/amd64 모두 `dist/`에 빌드).

| 커맨드 | SDK 함수 | 비고 |
|---|---|---|
| `config init` | — | 설정 파일 생성 |
| `cluster info` | `ClusterInfo` | 브로커·컨트롤러·토픽 수 |
| `topic list` | `ListTopics` | 토픽 목록 |
| `topic view <name>` | `DescribeTopic` | 파티션·리더·ISR·오프셋 |
| `topic config <name>` | `TopicConfig` | 토픽 설정값 |
| `topic offsets <name>` | `TopicOffsets` | 파티션별 start/end |
| `group list` | `ListGroups` | 컨슈머 그룹 목록 |
| `group view <id>` | `DescribeGroup` | 멤버·상태·lag |
| `message peek <topic>` | `FetchRecords` | `--partition`, `--mode earliest\|latest\|offset`, `--offset`, `--limit`(기본 10) |

- **전 커맨드가 `--agent --json`을 지원해야 한다** — `{status, data, error}` 봉투. `pkg/climcp`가 이 봉투를 파싱한다 ([mcp-design.md](../mcp-design.md)).
- 쓰기·삭제 커맨드는 없다. SDK에 함수가 없어 만들 수 없다.

## 작업 순서

- [x] 저장소 뼈대 (`cmd/`, `internal/`, `go.mod`, `build.sh`) — `go-grafana-cli` 구조 복제. `build.bat`은 grafana-cli도 없어 만들지 않았다(macOS 전용 사용자 환경)
- [x] `config init` 커맨드
- [x] `cluster info`, `topic list/view/config/offsets`, `group list/view`, `message peek` 커맨드
- [x] 전 커맨드 `--agent --json` 모드
- [x] `README.md`, `docs/design.md`
- [x] `build.sh` → `~/.local/bin/kafka-cli` 설치 검증
- [x] `go-integrations-sdk/pkg/kafka`가 준비돼 빌드에 반영됨. 커맨드 8개 전부 실제 바이너리로 호출해 플래그 파싱→SDK 연결→에러 분류(network/exit 6)까지 검증했다(닫힌 포트 대상). **실제 브로커 대상 조회는 로컬 Kafka가 없어 아직 미검증**

## 주의

- `pkg/kafka`의 kadm 타입 필드명은 `go doc`으로 확인해 반영했다 (`go-integrations-sdk/docs/work-20260823-kafka-sdk.md` 참고).
- `go-integrations-sdk/pkg/kafka`가 아직 git tag 미발행이라 이 저장소 빌드는 로컬 전용 `go.work` 오버레이에 의존한다(`docs/design.md` "운영 환경·제약" 참고). committed `go.mod`에는 아직 그 패키지에 대한 `require`가 없다.
