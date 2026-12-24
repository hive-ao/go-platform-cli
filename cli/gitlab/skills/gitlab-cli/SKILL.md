---
name: gitlab-cli
description: Use when the user needs to manage self-hosted GitLab (REST API v4) projects, groups, merge requests, issues, labels, pipelines, milestones, releases, commits, or inline code review comments from the command line — e.g. creating an MR with reviewers, searching issues/MRs/commits, tracking time on an issue, reporting a commit status from CI, browsing a repo's file tree, creating a release, investigating and retrying a failed pipeline job, running a manual (when: manual) job, or posting an AI code review with inline comments. Invokes gitlab-cli in --agent mode for JSON output. project delete, group delete, mr delete, and label delete always refuse execution (use mr close / milestone update --state close instead of delete); mr merge is irreversible (GitLab has no un-merge API) and prompts for confirmation unless --yes is passed; release create auto-creates the tag as a side effect if it doesn't already exist.
---

# gitlab-cli

Self-hosted GitLab(REST API v4)의 프로젝트·그룹·MR·이슈·라벨·파이프라인·댓글을 다루는 CLI.

## 사전 확인

```bash
which gitlab-cli
```

설정 파일 `~/.gitlab-cli/config.yaml`이 없으면 `./build.sh` 최초 실행 시 자동 생성되거나, `config.yaml.example`을 복사해 GitLab 호스트 URL·Personal Access Token을 채운다. 토큰이 없다고 하면 직접 발급하려 하지 말고 README.md의 "Personal Access Token 발급" 절차(웹 UI에서 사람이 직접 발급, 필요 스코프 표 포함)를 안내한다 — 이 CLI/SDK엔 토큰 발급 기능이 없다.

대상 프로젝트는 매 커맨드에 `--project group/project` 또는 `GITLAB_CLI_PROJECT` 환경변수로 지정한다.

## 항상 `--agent` 플래그를 쓴다

`output.format` 설정과 무관하게 항상 JSON을 강제하고, 확인 프롬프트·`$EDITOR` 호출을 생략한다.

## 커맨드

| 커맨드 | 설명 |
|---|---|
| `project list [group]` / `project view <group/project>` | 프로젝트 조회 |
| `project create <name>` / `project update <group/project>` | 생성/수정(protected_branches·webhooks·variables 함께 적용, `--group`으로 이동) |
| `project archive <group/project>` / `project unarchive <group/project>` | 아카이브(읽기 전용, 데이터 유지)/해제 — 삭제 대신 쓴다 |
| `project ci view <group/project>` / `project ci update <group/project> [--pipeline-variables-minimum-override-role no_one_allowed\|developer\|maintainer\|owner] [--ci-config-path] [--build-timeout] [--default-git-depth]` | CI/CD 설정 조회/수정 — 준 플래그만 바뀐다. 잘못된 role은 API 호출 전에 오류 |
| `project trigger list <group/project>` / `project trigger create <group/project> --description <d> --out <파일>` | 트리거 토큰 조회(뒤 4자리만)/생성. 토큰은 `--out` 파일(0600, 기존 파일 거부)로만 받는다 — `--agent`에서 `--out` 없으면 호출 전 오류. 수정·삭제 없음 |
| `project variable list <group/project>` / `project variable set <group/project> <KEY> (--value <v>\|--value-file <파일\|->) [--masked] [--protected] [--raw] [--type env_var\|file] [--environment-scope *]` | CI 변수 조회/등록(있으면 수정). 값은 출력에 나오지 않는다. 비밀 값은 `--value-file -`(stdin)로 넘긴다. 삭제 없음 |
| `project variable protect <group/project> <KEY>` / `group variable list <group>` / `group variable protect <group> <KEY>` / `instance variable list` / `instance variable protect <KEY>` | 그룹·인스턴스 변수 조회(값 제외)와 Protected 바꾸기. `protect`는 `protected`만 보낸다(`--off`로 끈다). 같은 KEY가 여러 scope면 `--environment-scope`(project·group). 인스턴스는 관리자 토큰. 설정 변경이므로 사용자가 요청할 때만 |
| `project protected-tag list <group/project>` / `project protected-tag add <group/project> <패턴> --create-level no_one\|developer\|maintainer` | 보호 태그 조회/추가. 있는 규칙은 바꾸지 않는다. 해제 없음 |
| `group list [--search]` / `group create <name> [--parent]` / `group update <group>` | 그룹 조회/생성/수정 |
| `mr list [--project\|--group]` / `mr view <iid>` | MR 조회 |
| `mr diff <iid>` | MR 변경 코드(diff) — **AI 코드리뷰용** |
| `mr create [--assignee a,b] [--reviewer c,d] [--milestone-id]` | MR 생성 (담당자·리뷰어 다중 지정) |
| `mr update <iid>` | MR 수정 (담당자·리뷰어·라벨·마일스톤 등) |
| `mr close/reopen <iid>` | MR 상태 변경(삭제 아님) |
| `mr approve <iid> [--sha]` | 승인 |
| `mr merge <iid> [--squash] [--remove-source-branch]` | 병합(기본 fast-forward, `git revert`로 되돌린다) — `--remove-source-branch`로 병합 후 소스 브랜치 삭제(허용 목록 없이 된다), 확인 프롬프트(`--yes`로 skip) |
| `mr time get/estimate/spend/reset-estimate/reset-spend <iid>` | MR 시간 추적 |
| `mr events <iid> [--type label\|state\|milestone]` | MR 라벨/상태/마일스톤 변경 이력(read-only) |
| `pipeline list [--status]` / `pipeline view <id>` | 파이프라인 조회 |
| `pipeline create --ref <branch\|tag> [--var KEY=VALUE] [--input KEY=VALUE] [--input-json KEY=<JSON>]` | 새 파이프라인 실행(`--input`은 spec:inputs 문자열, `--input-json`은 true·3·["a"] 같은 형 그대로, 같은 키 중복·잘못된 JSON은 호출 전 오류) — 결과의 id·status·url로 이어서 추적. 배포 job이 돌 수 있어 사람 모드는 확인 프롬프트(`--yes`로 skip) |
| `pipeline schedule list` / `view <id>` / `create --ref --cron --description [--input K=V] [--var K=V]` / `update <id> [같은 플래그] [--unset-var KEY]` | 스케줄 조회·생성·수정(inputs·변수 포함). `--unset-var`는 스케줄 변수 떼기(없는 키는 오류, `--var`로 되붙임). 스케줄 삭제는 없음 |
| `pipeline schedule run <id>` | 스케줄 즉시 실행 — 배포 job이 돌 수 있어 사람 모드는 확인 프롬프트(`--yes`로 skip) |
| `pipeline retry <id>` / `pipeline cancel <id>` | 파이프라인 내 job 전체 재시도/취소 |
| `pipeline job view <job-id>` / `pipeline job list <pipeline-id>` | job 조회 |
| `pipeline job retry/cancel <job-id>` | job 재시도/취소 — 서로 되돌릴 수 있어 확인 프롬프트 없음 |
| `pipeline job play <job-id>` | manual job(`when: manual`) 실행 |
| `pipeline job trace <job-id>` | job 로그(trace) 원문 조회 |
| `issue list [--project\|--group]` / `issue view <iid>` | 이슈 조회 |
| `issue create` / `issue update <iid>` | 이슈 생성/수정 |
| `issue close/reopen <iid>` | 이슈 상태 변경 |
| `issue comment list/create/update` | 이슈 댓글 |
| `issue time get/estimate/spend/reset-estimate/reset-spend <iid>` | 이슈 시간 추적 |
| `issue events <iid> [--type label\|state\|milestone]` | 이슈 라벨/상태/마일스톤 변경 이력(read-only) |
| `milestone list/view/create/update` | 마일스톤 조회/생성/수정 (`update --state close`로 닫기) |
| `search issues/mrs/commits/projects <query> [--project\|--group]` | 전역/그룹/프로젝트 범위 검색 (커밋은 전역 미지원) |
| `commit list [--ref] [--path] [--author]` / `commit view <sha>` | 커밋 목록/상세 |
| `commit compare <from> <to>` | 두 ref 비교 (커밋·diff) |
| `commit comment list/create <sha>` | 커밋 댓글 (`--path`/`--line` 지정 시 인라인) |
| `commit status list <sha>` / `commit status set <sha> --state` | 커밋 상태(CI 연동용) 조회/보고 |
| `release list/view/create/update` | 릴리스 조회/생성/수정 — **`create`는 tag 없으면 자동 생성** |
| `file get <path> [--ref]` | 파일 전체 내용 조회 |
| `file tree [--path] [--ref] [--recursive]` | 저장소 디렉토리/파일 목록 조회 |
| `label list [--project\|--group]` / `label view/create/update` | 라벨 조회/생성/수정 |
| `comment list/create/update <mr-iid>` | MR 대화형 댓글 |
| `discussion list <mr-iid>` | 인라인 코드리뷰 댓글(해결 여부 포함) |
| `discussion create <mr-iid> --file --line --body` | diff 특정 줄에 인라인 댓글 |
| `discussion resolve <mr-iid> <discussion-id> [--unresolve]` | 인라인 댓글 해결/취소 |
| `credential <get\|store\|erase>` | git credential helper — 직접 부르지 않고 git이 부른다. 등록: `git config --global credential.https://<호스트>.helper '!gitlab-cli credential'` |

## 기본으로 막힌 커맨드 (허용 목록)

아래 커맨드는 되돌릴 수 없어 기본으로 막혀 있다. 막히면 `not_allowed`/거부 메시지가 「어느 파일에 무엇을 넣으면 열리는지」를 알려 준다. **에이전트는 허용 목록 파일(`~/.config/hive-cli/allow.yaml`)을 직접 고치지 않는다** — 막힌 이유와 메시지를 사용자에게 그대로 전하고, 열지는 사람이 정한다. 사람이 `gitlab-cli:` 아래에 명령 경로를 넣으면 그 명령만 열린다.

옛 설명(그 전에는 항상 거부):

| 커맨드 | 이유 |
|---|---|
| `mr delete` | 대부분 `mr close`(닫기, 다시 열 수 있음)로 충분. 정말 삭제가 필요하면 GitLab 웹 UI에서 직접 |
| `label delete` | 그 라벨이 붙은 모든 이슈·MR에서 연결이 되돌릴 수 없이 사라짐. GitLab 웹 UI에서 직접 |
| `project delete` | 저장소·이슈·위키·CI 설정이 통째로 사라짐. GitLab 웹 UI(Settings > General > Advanced)에서 직접 |
| `group delete` | 그룹의 모든 프로젝트·하위 그룹이 함께 사라짐. GitLab 웹 UI에서 직접 |

(`comment delete`/`discussion delete`/`issue delete`/`milestone delete`/`release delete`는 커맨드 자체가 없다 — SDK가 삭제를 지원하지 않는다.)

## 종료 코드

`0`=성공, `2`=인증 오류, `3`=권한 없음, `4`=리소스 없음, `5`=입력 오류, `6`=네트워크 오류.

## JSON 계약

성공/오류 구조는 `docs/design.md#ai-에이전트-모드` 참고. 기본형은 `{ "status": "success", "data": {...} }` / `{ "status": "error", "error": { "code": ..., "message": ... } }`.

## 대표 워크플로우 — AI 코드리뷰

```bash
# 1. MR 변경 코드 조회 (diff_refs + 파일별 diff 포함)
gitlab-cli mr diff --project my-org/my-service 42 --agent

# 2. 필요 시 파일 전체 내용 조회 (diff_refs.head_sha를 --ref로 활용)
gitlab-cli file get --project my-org/my-service src/Foo.tsx --ref <head_sha> --agent

# 3. 특정 줄에 인라인 댓글 게시
gitlab-cli discussion create --project my-org/my-service 42 \
  --file src/Foo.tsx --line 87 -b "리뷰 내용" --agent

# 4. 인라인 댓글 목록 확인 후 해결 처리
gitlab-cli discussion list --project my-org/my-service 42 --agent
gitlab-cli discussion resolve --project my-org/my-service 42 <discussion-id> --agent
```

## 대표 워크플로우 — 실패한 파이프라인 조사·복구

```bash
# 1. 파이프라인 내 job 목록에서 실패한 job을 찾는다
gitlab-cli pipeline job list --project my-org/my-service 12345 --agent

# 2. 실패 로그를 확인한다
gitlab-cli pipeline job trace --project my-org/my-service 67890 --agent

# 3. 원인이 일시적이고 사용자가 복구를 요청한 경우에만 재시도한다
gitlab-cli pipeline job retry --project my-org/my-service 67890 --agent
#   또는 파이프라인 내 실패/취소된 job 전체를 한 번에: pipeline retry <pipeline-id>

# 4. job이 manual(when: manual) 상태라 대기 중이면 실행한다
gitlab-cli pipeline job play --project my-org/my-service 67890 --agent
```

취소(`pipeline job cancel`/`pipeline cancel`)는 실행 중인 작업을 중단하므로 사용자의 요청이나 명확한 복구 절차가 있을 때만 호출한다. `pipeline job play`는 대상 job이 실제로 manual 상태일 때만 성공한다.
