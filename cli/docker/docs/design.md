# docker-cli 설계 문서

## 개요

`cli/docker`(바이너리 `docker-cli`)는 설치된 `docker` 바이너리를 감싼다. 정해 둔 하위 명령만 받아 docker 인자를 조립하고, 출력을 `--agent` JSON 봉투로 돌려준다. 되돌릴 수 없는 명령은 `pkg/guard` 허용 목록으로 기본 막힘.

요구·계획: [docs/tasks/20261104-guard-and-new-clis.md](../../../docs/tasks/20261104-guard-and-new-clis.md) 「새 CLI·MCP」 — 사람 답(2026-11-04): "terraform·docker는 설치된 바이너리를 감싼다(git-cli처럼 하위 명령 허용 목록 + `--agent` JSON 봉투)", 기본 막힘 "docker rm·prune".

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈 | `github.com/hive-ao/go-platform-cli/cli/docker` |
| 바이너리 | `docker-cli` — hive-releases `docker-cli/vX.Y.Z`, 첫 버전 `0.1.0`(`scripts/release/clis.tsv`) |
| 언어 | Go 1.25(`go.mod`), Cobra |
| 공통 부품 | `pkg/agent`(봉투) · `pkg/guard`(허용 목록) · `pkg/output`(표·JSON) |
| 구조 | `cmd/main.go` · `internal/cli`(명령, `call.go` 실행·출력) · `internal/cli/cliutil`(에이전트 모드·오류 분류·가드·확인) · `internal/runner`(docker 실행·오류 종류·출력 해석) |

## 결정

| 결정 | 이유 |
|---|---|
| Engine API가 아니라 설치된 `docker`를 감싼다 | 사람 결정. docker context·`DOCKER_HOST`·인증(`~/.docker/config.json`)·compose 플러그인을 docker가 그대로 처리한다. Engine API 클라이언트 의존성이 없어 바이너리가 작다 |
| 임의 명령 전달 없이 명시한 하위 명령만 | 허용 목록 밖 명령(예: `docker system prune`)이 전달로 새지 않게. 플래그도 명령마다 정해 둔 것만 받는다(`--privileged`·`--pid=host` 등은 없다) |
| docker 플래그는 늘 `--이름=값`, 이름·이미지·경로가 `-`로 시작하면 `usage`로 거절 | 위치 인자가 docker 플래그로 읽혀(예: `inspect --format=…`) 다른 동작이 되지 않게 |
| `run`·`exec`의 컨테이너 명령은 `--` 뒤, docker 인자에서는 이미지·컨테이너 바로 뒤 | docker는 이미지·컨테이너 뒤에서 자기 플래그 읽기를 멈춘다. `--` 없이 받으면 cobra가 `echo -n`의 `-n`을 docker-cli 플래그로 읽는다 |
| TTY·stdin을 붙이지 않는다(`-i`·`-t` 없음) | 에이전트·MCP는 대화형 세션을 다룰 수 없다 |
| `logs`는 `--tail`(기본 200)로 끝을 자르고 follow 없음, `stats`는 `--no-stream` | 끝나지 않는 명령이 없게 |
| 목록 명령은 사람 모드에서도 `--format '{{json .}}'`로 받아 `pkg/output` 표로 그린다. `inspect`·`version`·`info`·`compose config`와 텍스트 명령은 사람에게 docker 자신의 출력을 흘린다 | 표 열을 docker-cli가 정해(`ps`: ID·IMAGE·STATUS·PORTS·NAMES) 버전마다 같은 모양. 상세 정보는 docker 텍스트가 더 읽기 좋다 |
| `--agent`·`--json`이면 `pull`·`build`·`push`에 `--quiet` | 진행 표시는 에이전트에게 잡음이다. 결과(이미지 이름·ID)만 `stdout`에 남는다. 실패하면 stderr 끝이 오류 메시지에 들어간다 |
| 되돌릴 수 없는 명령은 `RunE` 맨 앞에서 `guard.Check("docker-cli", <명령 경로>, <이유>)`. 열리면 y/N 확인(`--yes`·`--agent`면 생략) 뒤 docker 자신의 확인은 `--force`로 건너뛴다(prune·`compose rm`) | 저장소 규칙(「결정」 허용 목록). docker의 프롬프트는 stdin이 없어 그대로 두면 늘 중단된다 |
| 막는 명령: `rm`(`--force` 포함 같은 경로 `rm`), `rmi`, `kill`, `push`, `system prune`, `image prune`, `container prune`, `volume prune`, `network prune`, `builder prune`, `volume rm`, `network rm`, `compose rm`, `compose down --volumes` | 컨테이너 쓰기 계층·로컬 이미지·볼륨 데이터·빌드 캐시가 사라지거나(삭제), 정리 없이 끝나거나(`kill`), 원격 태그를 덮어쓴다(`push`). `compose down`은 컨테이너·네트워크만 내려 `compose up`으로 되살릴 수 있어 연다 |
| `compose down`의 `--rmi`·`--remove-orphans`, `volume rm -f`, `rm -v`는 두지 않는다 | 필요해지면 허용 목록 경로와 함께 더한다 |
| 허용 목록 파일이 깨졌을 때도 `not_allowed`(exit 2) | 열리지 않았다는 사실이 같다. 메시지가 파일 문제를 알려 준다 |
| 오류 종류는 docker stderr로 가른다 — 데몬 연결 실패(`Cannot connect to the Docker daemon`·`failed to connect to the docker API`·`error during connect`) → `daemon`, `No such container/image/object/volume/network/service`·`network|volume … not found` → `not_found`, 그 밖 → `docker` | docker CLI는 종류별 종료 코드를 주지 않는다(대개 1). 29.x에서 문구가 바뀌어 옛·새 문구를 다 본다 |
| 오류 메시지에 docker 인자 전체를 넣지 않는다 — 명령 경로(`docker run`)와 stderr 끝 20줄(2,000바이트)만 | `run -e TOKEN=…`·`--build-arg` 값이 봉투·로그에 남지 않게 |
| 테스트는 데몬 없이 — 가짜 `docker` 셸 스크립트(`DOCKER_CLI_DOCKER_BIN`)가 받은 인자를 적고 정해 둔 출력을 낸다 | CI에 데몬이 없다. 인자 조립·출력 해석·오류 분류·가드를 그대로 본다 |

## 출력 계약 (`--agent`)

봉투는 `pkg/agent` 기본(들여쓰기 2칸). 성공 `{"status":"success","data":…,"meta":{"total":N}}`(`meta`는 목록이 비어 있지 않을 때만), 실패 `{"status":"error","error":{"code":"…","message":"…"}}`. 오류 봉투도 stdout.

| 명령 | docker 인자(구조화 모드) | `data` |
|---|---|---|
| `ps` | `ps [--all] [--filter=…] --format {{json .}}` | 객체 배열 |
| `images` | `images [--all] [--filter=…] --format {{json .}} [저장소]` | 객체 배열 |
| `stats` | `stats --no-stream --format {{json .}} [컨테이너…]` | 객체 배열 |
| `history` | `history --format {{json .}} <이미지>` | 객체 배열 |
| `network ls`·`volume ls` | `<그룹> ls [--filter=…] --format {{json .}}` | 객체 배열 |
| `compose ps` | `compose [--file=…] [--project-directory=…] [--project-name=…] ps [--all] --format json [서비스…]` | 객체 배열(옛 compose의 배열 한 덩어리도 받는다) |
| `inspect` | `inspect [--type=…] <이름…>` | docker JSON 배열 그대로 |
| `version`·`info` | `<명령> --format {{json .}}` | docker JSON 그대로 |
| `compose config` | `compose … config --format json` | docker JSON 그대로 |
| `top` | `top <컨테이너>` | `{"titles","processes"}` — 머리줄 열 시작 위치로 나눠 공백 있는 CMD도 한 칸 |
| `port` | `port <컨테이너> [포트]` | `[{"container_port","host_ip","host_port"}]` |
| `diff` | `diff <컨테이너>` | `[{"kind","path"}]` |
| `pull`·`build`·`push` | `… --quiet …` | `{"stdout","stderr"}` |
| 그 밖 | 명령 그대로 | `{"stdout","stderr"}`(`stderr`는 비면 빠짐) |

| `error.code` | 뜻 | exit |
|---|---|---|
| `docker` | docker가 0이 아닌 코드로 끝남, docker 실행 파일 없음, 출력 해석 실패 | 1 |
| `not_allowed` | 허용 목록에 없는 되돌릴 수 없는 명령·깨진 허용 목록 파일 | 2 |
| `usage` | 명령행 오류 | 3 |
| `not_found` | 없는 컨테이너·이미지·볼륨·네트워크·서비스 | 4 |
| `daemon` | Docker 데몬에 연결할 수 없음 | 6 |

## 릴리스

`scripts/release/clis.tsv` 행 `docker docker-cli docker-cli 0.1.0`, `scripts/release/output-diff/docker.sh` — 데몬 없이 막힌 `rm x` 봉투, `--help`, 가짜 docker(`DOCKER_CLI_DOCKER_BIN`)의 JSON 줄·`top` 표 해석, 데몬 연결 실패 봉투를 일반↔garble로 대조한다.

## 알려진 한계

- `run`·`exec`는 컨테이너 명령의 stderr도 오류 분류에 쓴다 — 명령이 `No such container` 같은 문구를 내고 실패하면 `not_found`로 보일 수 있다. 컨테이너 명령이 0이 아닌 코드로 끝나면 `docker` 오류이고 stdout은 봉투에 실리지 않는다.
- `run`(`--detach` 없이)·`compose up`(`-d` 없이)은 컨테이너가 끝날 때까지 기다린다. 제한 시간은 두지 않았다 — 호출하는 쪽이 정한다.
- 목록 JSON의 키는 docker 버전마다 다를 수 있다(docker 출력을 그대로 싣는다). 확인한 버전: Docker 29.9.2, Compose v5.6.1.

## 범위 밖

- MCP(`go-mcp-server`의 `services/docker-mcp`) — 계획 5단계.
- `docker login`·`logout`, 레지스트리 인증 관리, swarm·`service`·`stack`, `system df`·`events`.
