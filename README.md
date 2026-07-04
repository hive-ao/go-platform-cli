# go-gitlab-cli

Self-hosted GitLab(REST API v4, v18.10.3 기준)을 대상으로 프로젝트 생성·수정, Merge Request, 댓글을 터미널에서 관리하는 CLI다. 사람이 직접 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화 도구가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

자세한 설계는 [`docs/design.md`](docs/design.md)를 참고한다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 모두 `dist/`에 빌드하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/gitlab-cli`로 자동 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 없다면 셸 설정에 추가해야 한다.

설치 후 `~/.gitlab-cli/config.yaml`이 없으면(대화형 터미널에서 실행한 경우) GitLab 호스트 URL과 Personal Access Token만 물어본 뒤 최소 설정 파일을 생성한다. 나머지 옵션(`project.*`, `output.*`, `agent.*` 등)은 [`config.yaml.example`](config.yaml.example)을 참고해 필요할 때 직접 추가한다. 파이프/CI처럼 비대화형으로 실행되면 생성을 건너뛰고 안내 메시지만 출력한다.

## 설정

설정 파일 기본 경로는 `~/.gitlab-cli/config.yaml`이며, `--config` 플래그로 다른 경로를 지정할 수 있다. `./build.sh`가 최초 실행 시 자동 생성해주며, 직접 만들려면 [`config.yaml.example`](config.yaml.example)을 복사해 사용한다.

우선순위: `CLI 플래그 > GITLAB_CLI_* 환경변수 > config.yaml`

`--assignee`/`--group`으로 지정하는 담당자·그룹은 조회한 ID를 `~/.gitlab-cli/cache.json`에 24시간 캐시한다(호스트별로 분리 저장). 최신 값을 강제로 다시 조회하려면 이 파일을 지우면 된다.

## 사용법

```bash
gitlab-cli --help
```

대상 프로젝트는 `--project` 플래그 또는 `GITLAB_CLI_PROJECT` 환경변수로 지정한다.

### 전체 커맨드

| 커맨드 | 설명 |
|---|---|
| `project list [group]` | 그룹(하위 그룹 포함)의 프로젝트 목록 조회. 생략 시 config의 `project.default_group` 사용 |
| `project view <group/project>` | 프로젝트 상세 조회 |
| `project create <name>` | 프로젝트 생성 (`config.yaml`의 `project.*` 기본값 + `protected_branches`/`webhooks` 함께 적용) |
| `project update <group/project>` | 프로젝트 설정 변경 (지정한 플래그만 반영, 나머지는 기존 값 유지). `--group`으로 다른 그룹으로 이동 |
| `project delete` | 커맨드는 있지만 **항상 거부**함 — 아래 참고 |
| `group list` | 접근 가능한 그룹 목록 조회 (`--search`) |
| `group create <name>` | 그룹 생성 (`--parent`로 하위 그룹 생성) |
| `group update <group>` | 그룹명/경로/visibility/설명 변경 |
| `group delete` | 커맨드는 있지만 **항상 거부**함 — 아래 참고 |
| `mr list` | MR 목록 조회. `--project` 하나 또는 `--group`으로 그룹 전체 |
| `mr view <iid>` | MR 상세 조회 |
| `mr diff <iid>` | MR 변경 코드(diff) 조회 — AI 코드리뷰용 |
| `mr create` | MR 생성 |
| `mr update <iid>` | MR 수정 (제목/설명/대상 브랜치/담당자/라벨 등) |
| `mr close <iid>` | MR 닫기 (삭제 아님) |
| `mr delete` | 커맨드는 있지만 **항상 거부**함 — 대신 `mr close`를 사용 |
| `comment list <mr-iid>` | MR 댓글 목록 조회 |
| `comment create <mr-iid>` | 댓글 작성 (`--body` 없으면 `$EDITOR`) |
| `comment update <mr-iid> <note-id>` | 댓글 수정 |
| `comment delete <mr-iid> <note-id>` | 댓글 삭제 (확인 프롬프트) |
| `discussion list <mr-iid>` | 인라인 코드리뷰 댓글 목록 (해결 여부 포함) |
| `discussion create <mr-iid>` | diff의 특정 파일·줄에 인라인 댓글 게시 |
| `discussion delete <mr-iid> <discussion-id>` | 인라인 댓글 삭제 (확인 프롬프트) |
| `discussion resolve <mr-iid> <discussion-id>` | 인라인 댓글 해결/`--unresolve`로 취소 |
| `file get <path>` | 저장소 파일 전체 내용 조회 (`--ref`로 브랜치·SHA 지정) |

각 커맨드의 전체 플래그는 `gitlab-cli <커맨드> --help`로 확인한다. 삭제 관련 커맨드의 위험도는 아래 "삭제 기능 안내"를 반드시 읽고 사용한다.

### 예시

```bash
# 프로젝트 조회/생성/수정
gitlab-cli project list my-org
gitlab-cli project view my-org/my-service
gitlab-cli project create my-service --group my-org
gitlab-cli project update my-org/my-service --visibility internal
gitlab-cli project update my-org/my-service --group other-org   # 다른 그룹으로 이동

# 그룹 조회/생성/수정
gitlab-cli group list --search my-org
gitlab-cli group create my-org
gitlab-cli group create my-sub-team --parent my-org
gitlab-cli group update my-org --description "설명 변경"

# MR 조회 — 프로젝트 하나 또는 그룹 전체
gitlab-cli mr list --project my-org/my-service
gitlab-cli mr list --group my-org --state all        # 그룹 내 여러 프로젝트를 한 번에, PROJECT 컬럼으로 구분
gitlab-cli mr view --project my-org/my-service 42

# MR 생성/수정/종료 (삭제는 지원하지 않음 — mr close 사용)
gitlab-cli mr create --project my-org/my-service -t "feat: 기능 추가" -s feature/x -b main
gitlab-cli mr update --project my-org/my-service 42 --title "새 제목"
gitlab-cli mr close --project my-org/my-service 42

# MR 변경 코드 조회 (AI 코드리뷰용)
gitlab-cli mr diff --project my-org/my-service 42

# 저장소 파일 전체 내용 조회 (브랜치 또는 커밋 SHA 기준)
gitlab-cli file get --project my-org/my-service src/Foo.tsx
gitlab-cli file get --project my-org/my-service src/Foo.tsx --ref abc1234

# 댓글 조회/생성/수정/삭제
gitlab-cli comment list --project my-org/my-service 42
gitlab-cli comment create --project my-org/my-service 42 -b "LGTM"
gitlab-cli comment update --project my-org/my-service 42 <note-id> -b "수정된 내용"
gitlab-cli comment delete --project my-org/my-service 42 <note-id>

# MR 인라인 코드리뷰 댓글 목록 조회 (해결 여부 포함)
gitlab-cli discussion list --project my-org/my-service 42

# MR diff 특정 줄에 인라인 코드리뷰 댓글 게시
gitlab-cli discussion create --project my-org/my-service 42 \
  --file src/main/java/com/example/Foo.java --line 87 \
  -b "에러 처리가 없습니다"

# 인라인 댓글 해결 처리 / 취소 / 삭제
gitlab-cli discussion resolve --project my-org/my-service 42 <discussion-id>
gitlab-cli discussion resolve --project my-org/my-service 42 <discussion-id> --unresolve
gitlab-cli discussion delete --project my-org/my-service 42 <discussion-id>
```

## ⚠️ 삭제 기능 안내

`gitlab-cli`에는 되돌릴 수 없는 작업과 되돌릴 수 있는 작업이 섞여 있다. 실행 전 반드시 아래 표로 위험도를 확인한다.

| 커맨드 | 되돌릴 수 있는가 | 확인 프롬프트 | 위험 범위 |
|---|---|---|---|
| `mr close` | ✅ 가능 (다시 열 수 있음) | 없음 | 삭제가 아니라 상태 변경일 뿐 |
| `discussion resolve` / `--unresolve` | ✅ 가능 | 없음 | 삭제가 아니라 해결 상태 토글일 뿐 |
| `comment delete` | ❌ **불가능** | 있음 (`--yes`로 생략 가능) | 댓글 1건만 삭제 |
| `discussion delete` | ❌ **불가능** | 있음 (`--yes`로 생략 가능) | 인라인 댓글 스레드(모든 답글 포함) 삭제 |
| `mr delete` | — | 해당 없음 | **커맨드 자체가 항상 거부한다.** 대부분의 경우 목적은 `mr close`(닫기, 다시 열 수 있음)로 충분하다. 정말 삭제가 필요하면 GitLab 웹 UI에서 직접 삭제해야 한다 |
| `project delete` | — | 해당 없음 | **커맨드 자체가 항상 거부한다.** 저장소·이슈·위키·CI 설정이 통째로 사라지는 작업이라 이 CLI에서 실행 자체를 막아뒀다. GitLab 웹 UI(Settings > General > Advanced)에서 직접 삭제해야 한다 |
| `group delete` | — | 해당 없음 | **커맨드 자체가 항상 거부한다.** 그룹에 속한 모든 프로젝트·하위 그룹이 함께 사라지는 작업이라 이 CLI에서 실행 자체를 막아뒀다. GitLab 웹 UI(Settings > General > Advanced)에서 직접 삭제해야 한다 |

**`--agent` 모드에서는 확인 프롬프트가 자동으로 생략된다.** `comment delete`/`discussion delete`를 에이전트 모드로 호출하면 `--yes` 없이도 즉시 실행된다 — 자동화 스크립트나 AI 에이전트가 이 커맨드들을 호출하도록 만들 때는 호출 전 로직에서 한 번 더 확인하는 절차를 두는 것을 권장한다. `mr delete`/`project delete`/`group delete`는 에이전트 모드 여부와 무관하게 항상 거부된다.

`project delete`/`group delete`는 위 표에 나온 대로 에이전트 모드에서도 동일하게 항상 거부되며, 이 동작은 플래그로 바꿀 수 없다.

## 출력 형식

일반 모드에서는 사람이 읽기 좋은 human(텍스트/테이블) 형식이 기본이다. `config.yaml`의 `output.format`(`human` | `json` | `yaml`) 또는 매 실행 시 `--json`/`--yaml` 플래그로 바꿀 수 있다.

```bash
gitlab-cli mr list --project my-org/my-service            # human (테이블)
gitlab-cli mr list --project my-org/my-service --json     # JSON
gitlab-cli mr list --project my-org/my-service --yaml     # YAML
```

**`--agent`가 켜지면 이 설정과 무관하게 항상 JSON으로 고정된다.** human으로 떨어지는 경우는 없다 — 아래 "AI 에이전트 모드" 참고.

## AI 에이전트 모드

`--agent` 플래그(또는 `GITLAB_CLI_AGENT_MODE=true`, `config.yaml`의 `agent.enabled: true`)를 주면 확인 프롬프트·`$EDITOR` 없이 항상 JSON으로만 결과를 출력해 n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다. `output.format`이 무엇으로 설정돼 있든 무시하고 JSON을 강제한다 — 다른 형식으로 바꾸는 옵션은 없다.

```bash
gitlab-cli mr list --project my-org/my-service --agent
echo $?   # 0=성공, 2=인증 오류, 3=권한 없음, 4=리소스 없음, 5=입력 오류, 6=네트워크 오류
```

에이전트 모드에서 AI 코드리뷰 워크플로우:

```bash
# 1. MR 변경 코드 조회 (diff_refs + 파일별 diff 포함)
gitlab-cli mr diff --project my-org/my-service 42 --agent

# 2. 필요 시 파일 전체 내용 조회 (diff_refs.head_sha를 --ref로 활용)
gitlab-cli file get --project my-org/my-service src/Foo.tsx --ref <head_sha> --agent

# 3. AI가 리뷰 후 특정 줄에 인라인 댓글 게시
gitlab-cli discussion create --project my-org/my-service 42 \
  --file src/main/java/com/example/Foo.java --line 87 \
  -b "리뷰 내용" --agent

# 4. 인라인 댓글 목록 조회 (해결 여부 확인)
gitlab-cli discussion list --project my-org/my-service 42 --agent

# 5. 댓글 해결 처리
gitlab-cli discussion resolve --project my-org/my-service 42 <discussion-id> --agent
```

성공/오류 JSON 구조는 [`docs/design.md`](docs/design.md#ai-에이전트-모드)를 참고한다.
