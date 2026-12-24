# go-gitlab-cli

Self-hosted GitLab(REST API v4, v18.10.3 기준)을 대상으로 프로젝트 생성·수정, Merge Request, 이슈, 라벨, 댓글을 터미널에서 관리하는 CLI다. 사람이 직접 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화 도구가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

자세한 설계는 [`docs/design.md`](docs/design.md)를 참고한다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 모두 `dist/`에 빌드하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/gitlab-cli`로 자동 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 없다면 셸 설정에 추가해야 한다.

설치 후 `~/.gitlab-cli/config.yaml`이 없으면(대화형 터미널에서 실행한 경우) GitLab 호스트 URL과 Personal Access Token만 물어본 뒤 최소 설정 파일을 생성한다. 나머지 옵션(`project.*`, `output.*`, `agent.*` 등)은 [`config.yaml.example`](config.yaml.example)을 참고해 필요할 때 직접 추가한다. 파이프/CI처럼 비대화형으로 실행되면 생성을 건너뛰고 안내 메시지만 출력한다.

## 릴리스 (GitHub Release)

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리를 빌드해 이 저장소의 GitHub Release에 `gitlab-cli-<os>-<arch>`(`darwin-arm64`·`darwin-amd64`·`linux-arm64`·`linux-amd64`)로 올린다. linux 바이너리는 `CGO_ENABLED=0` 정적 빌드라 배포판에 상관없이 받아 쓸 수 있다. main push만으로는 발행되지 않는다.

## 설정

설정 파일 기본 경로는 `~/.gitlab-cli/config.yaml`이며, `--config` 플래그로 다른 경로를 지정할 수 있다. `./build.sh`가 최초 실행 시 자동 생성해주며, 직접 만들려면 [`config.yaml.example`](config.yaml.example)을 복사해 사용한다.

우선순위: `CLI 플래그 > GITLAB_CLI_* 환경변수 > config.yaml`

`GITLAB_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다.

### Personal Access Token 발급

이 CLI는 토큰을 발급하는 기능을 제공하지 않는다 — GitLab 웹 UI에서 사람이 직접 발급해야 한다(이유는 [`pkg/gitlab`의 "필요한 GitLab 토큰 스코프"](https://github.com/hive-ao/go-integrations-sdk/-/blob/main/pkg/gitlab/README.md#필요한-gitlab-토큰-스코프) 참고 — GitLab 토큰 스코프 체계엔 "쓰기는 되는데 삭제는 안 되는" 중간 단계가 없어 SDK가 안전하게 감쌀 방법이 없다).

1. GitLab에 로그인 → 우측 상단 아바타 → **Edit profile**(또는 **Preferences**) → **Access Tokens**
2. Token name을 입력하고, **Expiration date**는 가능한 한 짧게 잡는다(예: 90일 이내 — 길게 잡을수록 유출 시 위험 기간이 길어진다)
3. **Scopes**에서 실제로 쓸 기능에 맞춰 최소한만 체크한다:

   | 쓰는 기능 | 필요 스코프 |
   |---|---|
   | 조회만 (`*_list`/`*_view`/`*_diff`, `search_*`, `file_get`/`file_tree`, `pipeline_job_trace` 등) | `read_api` |
   | MR/이슈 생성·수정, 댓글, 라벨, milestone, release, webhook, CI 변수, 파이프라인 재시도/취소 등 쓰기 기능도 사용 | `api` |

4. **Create personal access token** 클릭 → 화면에 표시되는 토큰 값을 그 자리에서 복사한다(GitLab이 이후로는 다시 보여주지 않는다)
5. `~/.gitlab-cli/config.yaml`의 `default.token`(프로필을 쓰면 `profiles.<이름>.token`)에 붙여넣거나, `GITLAB_CLI_TOKEN` 환경변수로 지정한다

**`api` 스코프로 발급한 토큰은 기술적으로 삭제·프로젝트 설정 변경까지 가능하다** — 이 CLI/SDK가 삭제 커맨드를 만들지 않았을 뿐, 토큰 값 자체를 `curl` 등 다른 도구로 쓰면 막을 방법이 없다. `config.yaml`이 git에 커밋되지 않도록 확인하고, 더 이상 안 쓰는 토큰은 GitLab 웹 UI에서 즉시 Revoke한다.

### 호스트가 여럿일 때 — 프로필

GitLab 인스턴스가 둘 이상이면 `profiles.<이름>`에 호스트·토큰을 각각 적고 `default.profile`로 기본을 고른다.

```yaml
default:
  profile: work              # 기본 프로필 (생략하면 "default")
  timeout: 30
profiles:
  work:
    host: https://gitlab.work.example.com
    token: glpat-xxxx
  home:
    host: https://gitlab.home.example.com
    token: glpat-yyyy
```

- 고르는 순서: `--profile` → `GITLAB_CLI_PROFILE` → `default.profile` → `default`. `--host`·`--token`, `GITLAB_CLI_HOST`·`GITLAB_CLI_TOKEN`은 고른 프로필의 값을 덮는다.
- `profiles` 없이 `default.host`·`default.token`만 있는 기존 파일은 프로필 `default`로 읽는다.
- 없는 프로필을 고르면 종료 코드 5(`--agent`면 `error.code` 400)로 끝나고 등록된 프로필 이름을 알려 준다.
- `gitlab-cli config profile list [--agent --json]` — 프로필 이름·호스트·기본 여부를 보여 준다(토큰은 출력하지 않는다).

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
| `project create <name>` | 프로젝트 생성 (`config.yaml`의 `project.*` 기본값 + `protected_branches`/`webhooks`/`variables` 함께 적용) |
| `project update <group/project>` | 프로젝트 설정 변경 (지정한 플래그만 반영, 나머지는 기존 값 유지). `--group`으로 다른 그룹으로 이동 |
| `project archive <group/project>` | 프로젝트 아카이브(읽기 전용, 데이터는 그대로). `project unarchive`로 되돌린다 |
| `project unarchive <group/project>` | 아카이브 해제 |
| `project ci view <group/project>` | CI/CD 설정 조회 (변수 사용 최소 역할·ci 설정 경로·타임아웃·clone 깊이) |
| `project ci update <group/project>` | CI/CD 설정 수정 — `--pipeline-variables-minimum-override-role no_one_allowed\|developer\|maintainer\|owner`, `--restrict-user-defined-variables`, `--ci-config-path`, `--build-timeout`(초), `--default-git-depth`. 준 플래그만 바뀐다 |
| `project trigger list <group/project>` | 파이프라인 트리거 토큰 목록 — 토큰은 뒤 4자리만(`****abcd`) |
| `project trigger create <group/project> --description <d> [--out <파일>]` | 트리거 토큰 생성. `--out`을 주면 토큰을 그 파일에 0600으로 쓰고(이미 있으면 거부) 출력에서 뺀다. `--agent`에서는 `--out` 필수 |
| `project variable list <group/project>` | CI/CD 변수 목록 — 키·type·protected·masked·raw·scope (값 제외) |
| `project variable protect <group/project> <KEY> [--environment-scope <s>] [--off]` | Protected만 켠다(`--off`면 끈다). 값은 보내지도 출력하지도 않는다. 같은 KEY가 여러 scope에 있으면 `--environment-scope` 없이는 바꾸지 않는다 |
| `project protected-tag list <group/project>` | 보호 태그 목록 — 이름 패턴과 만들 수 있는 권한 |
| `project protected-tag add <group/project> <패턴> --create-level no_one\|developer\|maintainer` | 보호 태그 추가. 같은 규칙이 있으면 그대로, 다른 규칙이 있으면 바꾸지 않고 오류. 해제 명령은 없다 |
| `project variable set <group/project> <KEY>` | CI/CD 변수 등록(같은 KEY·scope가 있으면 수정) — `--value` 또는 `--value-file`(`-`=stdin) 중 하나, `--protected`, `--masked`, `--raw`, `--type env_var\|file`, `--environment-scope`(기본 `*`). 출력에 값이 나오지 않는다 |
| `project delete` | **기본으로 막힘** — 허용 목록에 있으면 확인 뒤 실행(아래 참고) |
| `group list` | 접근 가능한 그룹 목록 조회 (`--search`) |
| `group create <name>` | 그룹 생성 (`--parent`로 하위 그룹 생성) |
| `group update <group>` | 그룹명/경로/visibility/설명 변경 |
| `group variable list <group>` | 그룹 CI/CD 변수 목록 (값 제외) |
| `group variable protect <group> <KEY> [--environment-scope <s>] [--off]` | 그룹 변수의 Protected만 바꾼다 |
| `instance variable list` | 인스턴스 CI/CD 변수 목록 (값 제외, 관리자 토큰) |
| `instance variable protect <KEY> [--off]` | 인스턴스 변수의 Protected만 바꾼다(관리자 토큰) |
| `group delete` | **기본으로 막힘** — 허용 목록에 있으면 확인 뒤 실행(아래 참고) |
| `mr list` | MR 목록 조회. `--project` 하나 또는 `--group`으로 그룹 전체 |
| `mr view <iid>` | MR 상세 조회 |
| `mr diff <iid>` | MR 변경 코드(diff) 조회 — AI 코드리뷰용 |
| `mr create` | MR 생성 (`--assignee`/`--reviewer`는 쉼표 구분 다중 지정 가능, `--milestone-id`) |
| `mr update <iid>` | MR 수정 (제목/설명/대상 브랜치/담당자·리뷰어(다중)/라벨/마일스톤 등) |
| `mr close <iid>` | MR 닫기 (삭제 아님) |
| `mr reopen <iid>` | 닫힌 MR을 다시 열기 |
| `mr approve <iid>` | MR 승인 (`--sha`로 승인 대상 커밋 고정 가능) |
| `mr merge <iid>` | MR 병합 실행 (기본은 fast-forward — 프로젝트 `merge_method`가 `ff`가 아니면 실패하고, `--allow-merge-commit`으로 머지 커밋을 허용한다. `--squash`/`--when-pipeline-succeeds`/`--remove-source-branch`(병합 후 소스 브랜치 삭제 — 허용 목록 없이 된다) 지원) |
| `mr delete` | **기본으로 막힘** — 허용 목록에 있으면 실행. 대부분은 `mr close`로 충분 |
| `mr time get/estimate/reset-estimate/spend/reset-spend <iid>` | MR 시간 추적 (추정치/소요 시간 조회·기록·초기화) |
| `mr events <iid>` | 라벨/상태/마일스톤 변경 이력 조회 (`--type`) |
| `pipeline list` | 프로젝트 파이프라인 목록 조회 (`--status`/`--ref`/`--sha`/`--source` 필터) |
| `pipeline view <id>` | 파이프라인 상세 조회 |
| `pipeline create --ref <branch\|tag>` | ref로 새 파이프라인 실행 (`--var KEY=VALUE` 반복 지정, spec:inputs는 `--input KEY=VALUE`(문자열)·`--input-json KEY=<JSON>`(형 그대로), 확인 프롬프트 — `--yes`/`--agent`로 skip) |
| `pipeline schedule list` / `view <id>` | 스케줄 목록 / 상세(입력 inputs·변수 포함) |
| `pipeline schedule create --ref --cron --description` | 스케줄 생성 (`--cron-timezone`, `--active=false`, `--input KEY=VALUE`·`--var KEY=VALUE` 반복 지정) |
| `pipeline schedule update <id>` | 준 플래그만 수정 — `--input`은 그 이름만 넣거나 바꾸고, `--var`는 있으면 수정·없으면 생성, `--unset-var KEY`는 스케줄 변수를 뗀다(없는 키는 오류, `--var`로 다시 붙일 수 있음). 스케줄·input 삭제는 제공하지 않는다 |
| `pipeline schedule run <id>` | 스케줄을 지금 실행 (확인 프롬프트 — `--yes`/`--agent`로 skip) |
| `pipeline retry <id>` | 파이프라인 내 실패/취소된 job을 모두 재시도 |
| `pipeline cancel <id>` | 파이프라인 내 실행 중인 job을 모두 취소 |
| `pipeline test-report <id>` | 파이프라인 JUnit 테스트 리포트 개수 조회 — 합계 다음 스위트별(total·success·failed·skipped·error), GitLab 요약(`test_report_summary`)을 읽어 아티팩트가 만료돼도 나온다, 리포트가 없으면 0건 |
| `pipeline job view <job-id>` | job 상세 조회 |
| `pipeline job list <pipeline-id>` | 파이프라인 내 job 목록 조회 |
| `pipeline job retry <job-id>` | job 재시도 |
| `pipeline job cancel <job-id>` | job 취소 |
| `pipeline job play <job-id>` | manual job(`when: manual`) 실행 |
| `pipeline job trace <job-id>` | job 로그(trace) 조회 |
| `issue list` | 이슈 목록 조회. `--project` 하나 또는 `--group`으로 그룹 전체 |
| `issue view <iid>` | 이슈 상세 조회 |
| `issue create` | 이슈 생성 |
| `issue update <iid>` | 이슈 수정 (제목/설명/담당자/라벨/마일스톤 등) |
| `issue close <iid>` / `issue reopen <iid>` | 이슈 닫기/다시 열기 |
| `issue comment list/create/update <issue-iid>` | 이슈 댓글 조회/생성/수정 (`--body` 없으면 `$EDITOR`) |
| `issue time get/estimate/reset-estimate/spend/reset-spend <iid>` | 이슈 시간 추적 (추정치/소요 시간 조회·기록·초기화) |
| `issue events <iid>` | 라벨/상태/마일스톤 변경 이력 조회 (`--type`) |
| `milestone list` | 프로젝트 마일스톤 목록 조회 |
| `milestone view <id>` | 마일스톤 상세 조회 |
| `milestone create` | 마일스톤 생성 |
| `milestone update <id>` | 마일스톤 수정 (`--state close`로 닫기, `activate`로 재오픈) |
| `search issues/mrs/commits/projects <query>` | 이슈/MR/커밋/프로젝트 검색 (`--project`/`--group` 생략 시 전역, 커밋은 프로젝트/그룹 범위 필수) |
| `commit list` | 커밋 목록 조회 (`--ref`/`--path`/`--author` 필터) |
| `commit view <sha>` | 커밋 상세 조회 |
| `commit compare <from> <to>` | 두 ref(브랜치/태그/SHA) 비교 |
| `commit comment list/create <sha>` | 커밋 댓글 조회/작성 (`--path`/`--line` 지정 시 인라인) |
| `commit status list <sha>` | 커밋 상태(CI/외부 체크) 목록 조회 |
| `commit status set <sha>` | 커밋에 상태 보고 (외부 CI/봇 연동용) |
| `release list` | 릴리스 목록 조회 |
| `release view <tag>` | 릴리스 상세 조회 |
| `release create <tag>` | 릴리스 생성 (**tag가 없으면 `--ref` 기준 자동 생성** — 아래 참고) |
| `release update <tag>` | 릴리스 이름/설명 수정 |
| `file tree` | 저장소 디렉토리/파일 목록 조회 (`--path`/`--ref`/`--recursive`) |
| `label list` | 라벨 목록 조회. `--project` 하나 또는 `--group`으로 그룹 전체 |
| `label view <name>` | 라벨 상세 조회 |
| `label create` | 라벨 생성 (`--name`/`--color` 필수) |
| `label update <name>` | 라벨 수정 (이름/색상/설명/우선순위) |
| `label delete` | **기본으로 막힘** — 허용 목록에 있으면 확인 뒤 실행(아래 참고) |
| `comment list <mr-iid>` | MR 댓글 목록 조회 |
| `comment create <mr-iid>` | 댓글 작성 (`--body` 없으면 `$EDITOR`) |
| `comment update <mr-iid> <note-id>` | 댓글 수정 |
| `comment delete <mr-iid> <note-id>` | MR 댓글 삭제 — **기본으로 막힘**, 허용 목록에 `comment delete` (`--yes`) |
| `issue comment delete <issue-iid> <note-id>` | 이슈 댓글 삭제 — **기본으로 막힘**, 허용 목록에 `issue comment delete` (`--yes`) |
| `discussion delete <mr-iid> <discussion-id> <note-id>` | 인라인 디스커션의 댓글 삭제 — **기본으로 막힘**, 허용 목록에 `discussion delete` (`--yes`) |
| `discussion list <mr-iid>` | 인라인 코드리뷰 댓글 목록 (해결 여부 포함) |
| `discussion create <mr-iid>` | diff의 특정 파일·줄에 인라인 댓글 게시 |
| `discussion resolve <mr-iid> <discussion-id>` | 인라인 댓글 해결/`--unresolve`로 취소 |
| `file get <path>` | 저장소 파일 전체 내용 조회 (`--ref`로 브랜치·SHA 지정) |
| `api <경로> [-X 메서드] [-f k=v] [--input 파일] [--paginate]` | REST API v4를 직접 부른다. GET·HEAD 그대로(CI 변수·트리거 경로 제외), POST·PUT·PATCH는 **허용 목록 `api PUT` 등**, DELETE는 늘 막힘 — 아래 「api」 |

각 커맨드의 전체 플래그는 `gitlab-cli <커맨드> --help`로 확인한다. 삭제 관련 커맨드의 위험도는 아래 "삭제·수정 제약 안내"를 반드시 읽고 사용한다.

### api — 범용 호출

타입 명령에 없는 조회·변경은 `gitlab-cli api`로 한다(새 조회마다 SDK·명령을 더하지 않는다). 위험한 것만 CLI가 거른다.

```bash
gitlab-cli api projects/group%2Frepo/pipelines -f status=failed
gitlab-cli api projects/group%2Frepo/issues/2 -X PUT --input body.json
```

| 호출 | 판정 |
|---|---|
| GET·HEAD | 그대로 보낸다 — 아래 값 노출 경로만 예외 |
| POST·PUT·PATCH | 기본으로 막힌다(`not_allowed`). 사람이 `~/.config/hive-cli/allow.yaml`의 `gitlab-cli:` 아래에 `- api POST`처럼 메서드를 적으면 열린다 — 경로 단위로는 열지 않는다 |
| DELETE | 늘 막힌다 — allow.yaml로도 열리지 않는다. 삭제는 이 명령으로 하지 않는다 |

- `-X`(기본 GET) · `-f key=value`(쿼리, 반복) · `--input <파일|->`(본문, POST·PUT·PATCH만) · `--paginate`(GET의 배열 응답을 모두 모은다).
- 경로는 서비스 안의 상대 경로만 받는다 — `://`·맨 앞 `//`·`\`가 있으면 요청 없이 거부한다. 앞 `/`는 있어도 없어도 된다.
- 응답이 JSON이면 JSON을, 아니면 문자열을 돌려준다(`--agent`는 `data`에).
- 경로는 `/api/v4` 뒤 기준이다. 프로젝트 경로는 `group%2Frepo`처럼 인코딩한다(한 마디로 본다).

값 노출 경로 — GET이어도 막는다(`not_allowed`, allow.yaml로도 열지 않는다):

| 경로 | 이유 |
|---|---|
| `projects/*/variables`, `projects/*/variables/*`, `groups/*/variables`, `groups/*/variables/*`, `admin/ci/variables`, `admin/ci/variables/*` | CI 변수 값이 평문으로 온다 |
| `projects/*/triggers`, `projects/*/triggers/*` | 트리거 토큰이 온다 |
| `projects/*/pipeline_schedules/*`, `projects/*/pipeline_schedules/*/variables`, `projects/*/pipeline_schedules/*/variables/*` | 스케줄 변수 값이 평문으로 온다 |
| `projects/*/pipelines/*/variables` | 파이프라인 변수 값이 평문으로 온다 |
| `projects/*/terraform/state/*`, `projects/*/terraform/state/*/versions/*` | terraform state에 비밀이 평문으로 들어 있다 |
| `projects/*/secure_files/*/download` | 보안 파일 내용이 그대로 온다 |

마지막 마디의 `.json` 접미(`projects/1/variables.json`)도 같은 경로로 보고 막는다.

### Webhook

GitLab webhook은 프로젝트에서 push, MR, 이슈, 파이프라인 같은 이벤트가 발생할 때마다 GitLab이 지정된 URL로 HTTP POST를 보내주는 기능이다. `gitlab-cli`는 이 이벤트를 직접 받는 서버가 아니라, GitLab API로 **프로젝트에 webhook을 등록**해주는 역할만 한다 — 실제로 이벤트를 받아 처리하는 건 URL로 지정한 외부 서버(n8n 등, 위에서 언급한 자동화 도구) 몫이다.

`config.yaml`의 `project.webhooks`에 URL·시크릿 토큰·감지할 이벤트 종류(push, merge_requests, pipeline 등, [`config.yaml.example`](config.yaml.example) 참고)를 정의해두면 `project create`/`project update` 실행 시 자동으로 등록된다. 같은 URL이 이미 등록돼 있으면 건너뛰고(중복 방지), 등록된 webhook의 이벤트 구성을 바꾸는 기능은 없다 — GitLab 웹 UI에서 직접 수정한다.

### CI/CD 변수

`config.yaml`의 `project.variables`에 key/value(및 `protected`/`masked`/`variable_type`)를 정의해두면 `project create`/`project update` 실행 시 프로젝트 CI/CD 변수로 자동 등록·갱신된다([`config.yaml.example`](config.yaml.example) 참고). 기존 값과 완전히 같으면 건너뛰고, 다르면 갱신, 없으면 새로 만든다 — webhook과 달리 값 변경도 감지해 반영한다. 사설 GitLab에 새 프로젝트를 만들 때 CI 파이프라인이 참조하는 배포 토큰(`SDK_DEPLOY_TOKEN_USERNAME`/`SDK_DEPLOY_TOKEN` 등)을 프로젝트별로 매번 수동 등록하지 않아도 되게 하려고 추가했다.

### 예시

```bash
# 프로젝트 조회/생성/수정
gitlab-cli project list my-org
gitlab-cli project view my-org/my-service
gitlab-cli project create my-service --group my-org
gitlab-cli project update my-org/my-service --visibility internal
gitlab-cli project update my-org/my-service --group other-org   # 다른 그룹으로 이동
gitlab-cli project archive my-org/my-service     # 읽기 전용으로 (unarchive로 되돌림)

# 그룹 조회/생성/수정
gitlab-cli group list --search my-org
gitlab-cli group create my-org
gitlab-cli group create my-sub-team --parent my-org
gitlab-cli group update my-org --description "설명 변경"

# MR 조회 — 프로젝트 하나 또는 그룹 전체
gitlab-cli mr list --project my-org/my-service
gitlab-cli mr list --group my-org --state all        # 그룹 내 여러 프로젝트를 한 번에, PROJECT 컬럼으로 구분
gitlab-cli mr view --project my-org/my-service 42

# MR 생성/수정/종료/재오픈 (삭제는 지원하지 않음 — mr close 사용)
gitlab-cli mr create --project my-org/my-service -t "feat: 기능 추가" -s feature/x -b main
gitlab-cli mr update --project my-org/my-service 42 --title "새 제목"
gitlab-cli mr close --project my-org/my-service 42
gitlab-cli mr reopen --project my-org/my-service 42

# MR 승인 / 병합 (확인 프롬프트, --yes로 skip)
gitlab-cli mr approve --project my-org/my-service 42
gitlab-cli mr merge --project my-org/my-service 42 --squash --remove-source-branch

# MR 변경 코드 조회 (AI 코드리뷰용)
gitlab-cli mr diff --project my-org/my-service 42

# 파이프라인 조회/재시도/취소 (트리거는 지원하지 않음)
gitlab-cli pipeline list --project my-org/my-service --status failed
gitlab-cli pipeline view --project my-org/my-service 12345
gitlab-cli pipeline create --project my-org/my-service --ref develop --var DEPLOY_ENV=dev   # 새 파이프라인 실행
gitlab-cli pipeline create --project my-org/my-service --ref main --input action=plan --input-json force=true   # spec:inputs 지정
gitlab-cli pipeline schedule update 7 --project my-org/my-service --input job=expire   # 스케줄 입력 변경
gitlab-cli project ci update my-org/my-service --pipeline-variables-minimum-override-role no_one_allowed
gitlab-cli project trigger create my-org/my-service --description notify --out /tmp/trigger-token   # 토큰은 파일로만
gitlab-cli project variable set my-org/my-service NOTIFY_URL --value https://example.com --masked --protected
printf %s "$SECRET" | gitlab-cli project variable set my-org/my-service NOTIFY_TOKEN --value-file - --masked
gitlab-cli pipeline retry --project my-org/my-service 12345    # 실패/취소된 job만 재시도
gitlab-cli pipeline cancel --project my-org/my-service 12345   # 실행 중인 job 모두 취소
gitlab-cli pipeline test-report --project my-org/my-service 12345 --json   # 테스트 개수

# job 조회/재시도/취소/실행/로그
gitlab-cli pipeline job list --project my-org/my-service 12345
gitlab-cli pipeline job view --project my-org/my-service 67890
gitlab-cli pipeline job retry --project my-org/my-service 67890
gitlab-cli pipeline job cancel --project my-org/my-service 67890
gitlab-cli pipeline job play --project my-org/my-service 67890   # manual job 실행
gitlab-cli pipeline job trace --project my-org/my-service 67890   # 실패 로그 원문 출력

# 이슈 조회/생성/수정/종료 (삭제는 지원하지 않음)
gitlab-cli issue list --project my-org/my-service
gitlab-cli issue create --project my-org/my-service -t "버그: 로그인 실패" -a sj.kim,ms.gong
gitlab-cli issue update --project my-org/my-service 7 --title "새 제목"
gitlab-cli issue close --project my-org/my-service 7
gitlab-cli issue reopen --project my-org/my-service 7

# 이슈 댓글 조회/생성/수정
gitlab-cli issue comment list --project my-org/my-service 7
gitlab-cli issue comment create --project my-org/my-service 7 -b "확인했습니다"
gitlab-cli issue comment update --project my-org/my-service 7 <note-id> -b "수정된 내용"

# 라벨 조회/생성/수정 (--project 또는 --group 중 하나, 삭제는 지원하지 않음)
gitlab-cli label list --project my-org/my-service
gitlab-cli label list --group my-org
gitlab-cli label create --project my-org/my-service -n bug -c "#FF0000" -d "버그"
gitlab-cli label update --project my-org/my-service bug --color "#CC0000"

# 저장소 파일 전체 내용 조회 (브랜치 또는 커밋 SHA 기준)
gitlab-cli file get --project my-org/my-service src/Foo.tsx
gitlab-cli file get --project my-org/my-service src/Foo.tsx --ref abc1234

# 댓글 조회/생성/수정
gitlab-cli comment list --project my-org/my-service 42
gitlab-cli comment create --project my-org/my-service 42 -b "LGTM"
gitlab-cli comment update --project my-org/my-service 42 <note-id> -b "수정된 내용"

# MR 인라인 코드리뷰 댓글 목록 조회 (해결 여부 포함)
gitlab-cli discussion list --project my-org/my-service 42

# MR diff 특정 줄에 인라인 코드리뷰 댓글 게시
gitlab-cli discussion create --project my-org/my-service 42 \
  --file src/main/java/com/example/Foo.java --line 87 \
  -b "에러 처리가 없습니다"

# 인라인 댓글 해결 처리 / 취소
gitlab-cli discussion resolve --project my-org/my-service 42 <discussion-id>
gitlab-cli discussion resolve --project my-org/my-service 42 <discussion-id> --unresolve
```

### git credential helper

`git clone`·`push`가 프로필 토큰으로 인증되게 한다. `get`은 요청 host(포트 포함)와 같은 host의 프로필 토큰을 `username=oauth2`·`password=<token>`으로 내고(활성 프로필 우선, 아니면 이름 순 첫째), 맞는 프로필·토큰이 없으면 아무것도 내지 않는다. `store`·`erase`는 아무것도 하지 않는다. 출력은 git 규약 그대로라 `--agent` 봉투를 타지 않는다.

```bash
git config --global credential.https://gitlab.example.com.helper '!gitlab-cli credential'
```

## ⚠️ 삭제·수정 제약 안내

`gitlab-cli`는 삭제(Delete) 기능을 제공하지 않는다 — 내부적으로 사용하는 `go-integrations-sdk/pkg/gitlab`이 삭제 미제공 정책을 따르기 때문이다. 댓글(`comment delete`)·인라인 댓글(`discussion delete`)·이슈(`issue delete`)·마일스톤(`milestone delete`)·릴리스(`release delete`) 삭제 커맨드는 커맨드 자체가 존재하지 않는다(`comment`/`discussion`은 과거에는 확인 프롬프트와 함께 제공했으나 완전히 제거했고, 나머지는 SDK가 처음부터 제공하지 않아 애초에 만들지 않았다). 마일스톤을 닫으려면 `milestone update --state close`를 사용한다. 예외 하나: `pipeline schedule update --unset-var KEY`는 스케줄 자체가 아니라 스케줄 설정 한 항목(변수)을 떼는 것이라 제공한다 — `view`로 값을 보고 `--var`로 다시 붙일 수 있다.

`mr delete`/`project delete`/`group delete`는 SDK와 무관하게 애초에 항상 거부하도록 설계됐다(저장소·MR이 통째로 사라지는 되돌릴 수 없는 작업이라 이 CLI에서 의도적으로 막아둔 것). 실행 전 반드시 아래 표로 위험도를 확인한다.

| 커맨드 | 되돌릴 수 있는가 | 확인 프롬프트 | 위험 범위 |
|---|---|---|---|
| `mr close` / `mr reopen` | ✅ 가능 (서로 되돌릴 수 있음) | 없음 | 삭제가 아니라 상태 변경일 뿐 |
| `mr approve` | 해당 없음(승인 취소는 SDK 미제공) | 없음 | 파괴적이지 않은 긍정적 액션 |
| `mr merge` | ✅ 가능 — 이력을 지우지 않으므로 `git revert`로 되돌린다. `--remove-source-branch`로 병합 후 소스 브랜치를 지워도 막지 않는다(병합된 브랜치라 커밋은 대상 브랜치에 남는다) | **있음**(`--yes`·`--agent`로 skip) | 대상 브랜치에 커밋이 더해진다 |
| `pipeline retry` / `pipeline cancel`, `pipeline job retry` / `pipeline job cancel` / `pipeline job play` | ✅ 가능 (재시도로 취소를, 취소로 실행 중인 재시도를 되돌릴 수 있음) | 없음 | 실행 상태를 바꿀 뿐 데이터가 사라지지 않음 |
| `pipeline create` | ⚠️ 부분적 — `pipeline cancel`로 멈출 수 있지만 이미 끝난 배포 job의 효과는 되돌릴 수 없음 | **있음**(`--yes`·`--agent`로 skip) | ref의 `.gitlab-ci.yml` 전체가 돈다 — 배포 job이 있으면 배포가 일어난다 |
| `pipeline schedule run` | ⚠️ 부분적 — `pipeline cancel`로 멈출 수 있지만 이미 끝난 배포 job의 효과는 되돌릴 수 없음 | **있음**(`--yes`·`--agent`로 skip) | 스케줄 ref의 `.gitlab-ci.yml`이 스케줄 입력·변수로 돈다 — 배포 job이 있으면 배포가 일어난다 |
| `pipeline schedule create` / `update`, `project ci update` | ✅ 가능 (이전 값으로 다시 수정) | 없음 | 스케줄·CI 설정 변경일 뿐 — 스케줄 변수는 지우지 못하므로 웹 UI에서 지운다 |
| `project trigger create`, `project variable set` | ⚠️ 부분적 — 변수는 이전 값으로 다시 `set`할 수 있지만 이 CLI에는 삭제가 없다(트리거 토큰·변수 삭제는 웹 UI) | 없음 | 마스킹 변수·토큰 값은 되살릴 근거가 없어 삭제·수정 명령을 만들지 않았다. 값은 출력하지 않는다 |
| `project` / `group` / `instance variable protect` | ✅ 가능 (`--off`로 되돌림) | 없음 | Protected를 켜면 보호되지 않은 브랜치·태그의 파이프라인이 그 변수를 못 받는다 |
| `project protected-tag add` | ⚠️ 부분적 — 해제 명령이 없어 GitLab 웹 UI에서 푼다 | 없음 | 그 패턴의 태그를 만들 수 있는 사람이 줄어든다 |
| `issue close` / `issue reopen` | ✅ 가능 (서로 되돌릴 수 있음) | 없음 | 삭제가 아니라 상태 변경일 뿐 |
| `discussion resolve` / `--unresolve` | ✅ 가능 | 없음 | 삭제가 아니라 해결 상태 토글일 뿐 |
| `release create` | ⚠️ 부분적 — 릴리스 자체는 재실행으로 덮어쓸 수 없지만, tag가 없던 경우 자동 생성된 태그는 이 CLI로 지울 수 없음 | 없음 | 존재하지 않는 tag를 지정하면 `--ref` 기준으로 **태그를 자동 생성**하는 부작용이 있다(GitLab API 자체 동작). 이미 있는 tag를 지정하면 이 부작용이 없다 |
| `commit status set` | ✅ 가능 (같은 name/context로 재호출하면 덮어씀) | 없음 | 외부 상태 표시만 바뀔 뿐 커밋·코드에는 영향 없음 |
| `mr delete` | — | 해당 없음 | **기본으로 막는다 — 허용 목록에 있으면 확인 뒤 실행한다.** 대부분의 경우 목적은 `mr close`(닫기, 다시 열 수 있음)로 충분하다. 정말 삭제가 필요하면 GitLab 웹 UI에서 직접 삭제해야 한다 |
| `label delete` | — | 해당 없음 | **기본으로 막는다 — 허용 목록에 있으면 확인 뒤 실행한다.** 그 라벨이 붙어 있던 모든 이슈·MR에서 연결이 되돌릴 수 없이 사라지는 작업이라 이 CLI에서 실행 자체를 막아뒀다. GitLab 웹 UI에서 직접 삭제해야 한다 |
| `project delete` | — | 해당 없음 | **기본으로 막는다 — 허용 목록에 있으면 확인 뒤 실행한다.** 저장소·이슈·위키·CI 설정이 통째로 사라지는 작업이라 이 CLI에서 실행 자체를 막아뒀다. GitLab 웹 UI(Settings > General > Advanced)에서 직접 삭제해야 한다 |
| `group delete` | — | 해당 없음 | **기본으로 막는다 — 허용 목록에 있으면 확인 뒤 실행한다.** 그룹에 속한 모든 프로젝트·하위 그룹이 함께 사라지는 작업이라 이 CLI에서 실행 자체를 막아뒀다. GitLab 웹 UI(Settings > General > Advanced)에서 직접 삭제해야 한다 |

`mr delete`/`project delete`/`group delete`는 에이전트 모드 여부와 무관하게 기본으로 막힌다. 여는 방법은 플래그·환경변수가 아니라 사람이 `~/.config/hive-cli/allow.yaml`에 명령 경로를 넣는 것뿐이다(예: `github-cli:` 아래 `- repo delete`). 열려도 확인 프롬프트가 있다(`--yes`·`--agent`면 생략).

`--debug`는 요청과 응답 본문을 stderr에 찍되, 접속 토큰과 응답의 `token`·`*_token` 칸, CI 변수의 `value`는 `[REDACTED]`로 가린다. 변수·트리거·예약 파이프라인 응답을 JSON으로 풀 수 없으면 본문을 찍지 않는다.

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

## Agent Skill

`skills/gitlab-cli/SKILL.md`로 [Agent Skills](https://agentskills.io) 오픈 스펙을 따르는 Skill을 제공한다(Claude Code 등에서 사용). gitlab-cli는 전역 설치형이라, 다른 프로젝트에서 작업할 때도 자동 인식되게 하려면 Claude Code의 개인 스킬 디렉터리에 연결한다.

```bash
ln -s "$(pwd)/skills/gitlab-cli" ~/.claude/skills/gitlab-cli
```
