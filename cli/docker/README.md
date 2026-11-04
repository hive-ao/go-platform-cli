# docker-cli

설치된 `docker` 바이너리를 감싸는 CLI다. 정해 둔 하위 명령만 받고(임의 명령 전달 없음), docker의 `--format '{{json .}}'` 출력을 구조화된 JSON으로 바꿔 `--agent` 봉투에 담는다. 주 소비자는 AI 에이전트·MCP(`--agent`)이고, 사람이 터미널에서 써도 된다. 배경과 결정은 [`docs/design.md`](docs/design.md).

**되돌릴 수 없는 명령(`rm`·`rmi`·`kill`·`push`·prune류·`volume rm`·`network rm`·`compose rm`·`compose down --volumes`)은 기본으로 막혀 있다.** 사람이 허용 목록에 넣은 것만 열린다.

## 설치

바이너리는 다른 CLI처럼 공개 저장소 [`hive-ao/hive-releases`](https://github.com/hive-ao/hive-releases)의 Release `docker-cli/vX.Y.Z`에서 받는다(garble 난독화 빌드, 자산 `docker-cli-{darwin,linux}-{arm64,amd64}`).

```bash
v=0.1.0; os=$(uname -s | tr A-Z a-z); arch=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
curl -fL -o ~/.local/bin/docker-cli "https://github.com/hive-ao/hive-releases/releases/download/docker-cli/v$v/docker-cli-$os-$arch"
chmod +x ~/.local/bin/docker-cli
```

`docker`(CLI, compose 플러그인)는 따로 설치돼 있어야 한다.

## 빌드 (개발)

```bash
cd cli/docker && ./build.sh
```

## 사용

```bash
docker-cli ps --all
docker-cli logs web --tail 50 --agent
docker-cli run -d --name web -p 8080:80 nginx
docker-cli exec web -- ls /usr/share/nginx/html
docker-cli compose --project-directory ./app up -d
```

| 구분 | 명령 |
|---|---|
| 조회 | `ps [--all] [--filter]` · `images [저장소]` · `inspect <이름…>` · `logs <컨테이너> [--tail N] [--since] [--until]` · `stats [컨테이너…]`(`--no-stream`) · `version` · `info` · `top <컨테이너>` · `port <컨테이너>` · `diff <컨테이너>` · `history <이미지>` · `network ls` · `volume ls` · `compose ps` · `compose config` |
| 되돌릴 수 있는 쓰기 | `start`·`stop`·`restart <컨테이너…>` · `pull <이미지>` · `build <경로> [-t] [-f] [--build-arg]` · `run <이미지> [-- 명령…]` · `exec <컨테이너> -- <명령…>` · `tag` · `cp` · `network create` · `volume create` · `compose up [-d]` · `compose down` |
| 기본으로 막힘 | `rm`(`-f` 포함) · `rmi` · `kill` · `push` · `system prune` · `image prune` · `container prune` · `volume prune` · `network prune` · `builder prune` · `volume rm` · `network rm` · `compose rm` · `compose down --volumes` |

- `run`·`exec`의 컨테이너 명령은 `--` 뒤에 준다. `--` 뒤는 그대로 컨테이너로 가므로 `--agent` 같은 docker-cli 플래그는 `--` 앞에 둔다. TTY·stdin은 붙이지 않는다.
- `logs`는 끝에서 `--tail`(기본 200) 줄만 가져오고 따라가지 않는다. `stats`는 한 번만 잰다.
- `compose` 공통 플래그: `-f/--file`(여러 번) · `--project-directory` · `-p/--project-name`.
- docker 바이너리: `--docker-bin` > `DOCKER_CLI_DOCKER_BIN` > PATH의 `docker`. `DOCKER_HOST`·`DOCKER_CONTEXT` 등은 그대로 docker에 넘어간다.

### 되돌릴 수 없는 명령 — 허용 목록

사람이 `~/.config/hive-cli/allow.yaml`(`HIVE_CLI_ALLOW_FILE`로 경로만 바꿈)의 `docker-cli` 아래에 명령 경로를 넣은 것만 열린다. 와일드카드는 없다.

```yaml
docker-cli:
  - rm
  - image prune
  - compose down --volumes
```

열려도 확인 프롬프트가 있다(`--yes`·`--agent`면 생략). 에이전트는 이 파일을 고치지 않는다.

## AI 에이전트 모드 (`--agent`)

결과와 오류를 항상 JSON으로 **stdout**에 쓴다. `--json`은 봉투 없이 데이터만 JSON으로 쓴다.

```json
{"status":"success","data":[{"ID":"336d1389f209","Names":"web","Status":"Up 2 minutes", "...": "..."}],"meta":{"total":1}}
{"status":"error","error":{"code":"not_allowed","message":"docker-cli rm는 되돌릴 수 없는 작업이라 기본으로 막혀 있습니다 — …"}}
```

| 명령 | `data` |
|---|---|
| `ps`·`images`·`stats`·`history`·`network ls`·`volume ls`·`compose ps` | docker JSON 줄의 배열(키는 docker 그대로), `meta.total` |
| `inspect`·`version`·`info`·`compose config` | docker가 낸 JSON 그대로 |
| `top` | `{"titles":[…],"processes":[[…]]}` |
| `port` | `[{"container_port","host_ip","host_port"}]` |
| `diff` | `[{"kind":"A|C|D","path"}]` |
| 그 밖(`logs`·`run`·`exec`·`start` 등) | `{"stdout","stderr"}` — `pull`·`build`·`push`는 `--quiet`로 돌려 이미지 이름·ID만 |

| `error.code` | 뜻 | exit |
|---|---|---|
| `docker` | docker가 0이 아닌 코드로 끝남(stderr 끝 20줄을 메시지에), docker 실행 파일 없음, 출력 해석 실패 | 1 |
| `not_allowed` | 허용 목록에 없는 되돌릴 수 없는 명령(또는 허용 목록 파일이 깨짐) — docker를 부르지 않는다 | 2 |
| `usage` | 명령행 오류(모르는 플래그, 인자 수, `-`로 시작하는 이름, `--` 없는 명령) | 3 |
| `not_found` | 없는 컨테이너·이미지·볼륨·네트워크·compose 서비스 | 4 |
| `daemon` | Docker 데몬에 연결할 수 없음 | 6 |

`--agent`가 없으면 목록은 표로, 나머지는 docker 자신의 출력을 그대로 흘려 보여 주고, 오류는 stderr에 한 줄로 쓴다(exit 코드는 같다).
