---
name: github-cli
description: Use when the user needs to manage public GitHub (github.com only, not Enterprise) repositories, issues, pull requests, inline code review comments, labels, workflow runs, or webhooks from the command line — e.g. creating a PR, posting an AI code review with inline comments, checking a failed Actions run, or reading a file at a specific ref. Invokes github-cli in --agent mode for JSON output. repo delete and label delete always refuse execution; pr merge (fast-forward by default, --delete-branch removes the head branch) prompts for confirmation unless --yes is passed.
---

# github-cli

공개 GitHub(github.com)의 저장소·이슈·PR·라벨·댓글·코드리뷰를 다루는 CLI. GitHub Enterprise는 대상이 아니다.

## 사전 확인

```bash
which github-cli
```

설정 파일 `~/.github-cli/config.yaml`이 없으면 `./build.sh` 최초 실행 시 자동 생성되거나, `config.yaml.example`을 복사해 Personal Access Token을 채운다. 토큰 대신 `github-cli auth login`(기기 코드)으로 로그인할 수도 있다 — 사람이 브라우저에서 코드를 넣어 승인해야 한다. 지금 무엇으로 인증하는지는 `github-cli --agent auth status`로 본다.

대상 저장소는 매 커맨드에 `--repo owner/repo` 또는 `GITHUB_CLI_REPO` 환경변수로 지정한다.

## 항상 `--agent` 플래그를 쓴다

`output.format` 설정과 무관하게 항상 JSON을 강제하고, 확인 프롬프트·`$EDITOR` 호출을 생략한다.

## 커맨드

| 커맨드 | 설명 |
|---|---|
| `auth status` | 토큰·클라이언트 출처와 내장 클라이언트 준비 여부(네트워크 없음, 토큰 값은 안 보인다) |
| `auth login [--scopes] [--client-id\|--builtin-client] [--no-browser]` / `auth logout` | 기기 코드 로그인 / 로그인 토큰 파일 삭제 |
| `auth export` / `auth refresh` | 지금 토큰 내보내기 / 한 번 갱신해 새 쌍 내기 — **비밀 값이 출력된다**. 사용자가 시킬 때만 부르고 대화·로그에 옮기지 않는다 |
| `repo list [--org\|--user]` / `repo view <owner/repo>` | 저장소 조회 |
| `repo create <name>` / `repo update <owner/repo>` | 저장소 생성/수정(webhooks·protected_branches·secrets 함께 적용) |
| `repo archive <owner/repo>` | 저장소 아카이브(읽기 전용). 해제는 API가 지원하지 않아 GitHub 웹(Settings > Danger Zone)에서 사람이 한다 |
| `issue list --repo` / `issue view <number>` | 이슈 조회 |
| `issue create` / `issue update <number>` | 이슈 생성/수정 |
| `issue close/reopen <number>` | 이슈 상태 변경 |
| `issue comment list/create/update <issue-number>` | 이슈 댓글 |
| `pr list --repo` / `pr view <number>` | PR 조회 |
| `pr diff <number>` | PR 변경 파일 + unified diff — **AI 코드리뷰용** |
| `pr create` / `pr update <number>` | PR 생성/수정 |
| `pr close/reopen <number>` | PR 상태 변경(삭제 아님) |
| `pr merge <number> [--merge-method] [--delete-branch]` | 병합(기본 fast-forward, `git revert`로 되돌린다) — `--delete-branch`로 병합 후 head 브랜치 삭제(같은 저장소 브랜치만, 포크 PR이면 병합 전에 실패), 확인 프롬프트(`--yes`로 skip) |
| `pr comment list/create/update <pr-number>` | PR 대화형 댓글 |
| `pr review list <pr-number>` | 인라인 코드리뷰 댓글 목록 |
| `pr review create <pr-number> --event --comment path:line:body` | 리뷰 제출(인라인 댓글 반복 지정) |
| `workflow list` / `run list [--status]` / `run view <id>` / `run jobs <id>` / `run job <job-id>` | Actions 조회 |
| `workflow run <file\|id> --ref <branch\|tag> [--input KEY=VALUE]` | 워크플로우 수동 실행(workflow_dispatch) — 확인 프롬프트(`--yes`·`--agent`면 생략). 결과에 run ID가 없으니 `run list --branch <ref> --event workflow_dispatch`로 찾는다 |
| `workflow enable\|disable <file\|id>` | 워크플로우 활성화/비활성화(서로 되돌려 프롬프트 없음) |
| `variable list` / `variable get <name>` / `variable set <name> --value <v>` | 저장소 Actions 변수 조회·설정(없으면 생성) |
| `variable delete <name>` | 변수 삭제 — 확인 프롬프트(`--yes`·`--agent`면 생략), 결과의 `value`로 `variable set`하면 되살린다 |
| `actions permission view` / `actions permission update [--enabled] [--allowed-actions all\|local_only\|selected] [--github-owned-allowed] [--verified-allowed] [--patterns-allowed P] [--default-workflow-permissions read\|write] [--can-approve-pull-request-reviews]` | Actions 권한 조회·수정 — 지정한 플래그가 속한 API만 호출, 프롬프트 없음 |
| `label list/view/create/update` | 라벨 조회/생성/수정 |
| `webhook apply [--url]` | config의 `repo.webhooks` 또는 단일 webhook을 선언적으로 등록 |
| `file get <path> [--ref]` | 파일 전체 내용 조회 |
| `release list [--limit]` / `release view <tag>` | Release 목록·상세(본문·자산) 조회 |
| `release create <tag> [파일…] [--title --notes\|--notes-file --generate-notes --target --draft --prerelease --latest]` | Release를 만들고 파일을 자산으로 올림 |
| `release edit <tag> [--notes\|--notes-file --title --draft=true\|false --latest true\|false\|legacy]` | 기존 Release의 본문·제목·초안 여부·Latest 표시를 바꾼다(준 것만, 본문은 통째로 교체). 초안 흐름: `create --draft 파일…`(또는 `upload`)로 다 올린 뒤 `edit <tag> --draft=false --latest true` |
| `release upload <tag> <파일…> [--clobber]` | 기존 Release(초안 포함, 태그로 못 찾으면 초안 목록에서 찾음)에 자산 추가. 큰 파일도 견디게 파일 크기에 맞춘 올리기 시간 상한을 쓴다. 같은 이름이 있으면 거부, `--clobber`(바꾸기)는 **기본으로 막힘** — 허용 목록 `release upload --clobber` |
| `secret list [--env]` | Actions 시크릿 이름·만든/바꾼 시각(값은 API로 읽을 수 없다). 설정·삭제는 없다 |
| `api <경로> [-f k=v] [--paginate]` | REST API를 **GET으로만** 부른다(`{owner}`·`{repo}`는 `--repo`). 쓰기 메서드 없음 |
| `credential <get\|store\|erase>` | git credential helper — `get`이 요청 host와 같은 프로필의 토큰을 username/password로 출력, `store`·`erase`는 무동작. 등록: `git config --global credential.https://github.com.helper '!github-cli credential'` |

## 기본으로 막힌 커맨드 (허용 목록)

아래 커맨드는 되돌릴 수 없어 기본으로 막혀 있다. 막히면 `not_allowed`/거부 메시지가 「어느 파일에 무엇을 넣으면 열리는지」를 알려 준다. **에이전트는 허용 목록 파일(`~/.config/hive-cli/allow.yaml`)을 직접 고치지 않는다** — 막힌 이유와 메시지를 사용자에게 그대로 전하고, 열지는 사람이 정한다. 사람이 `github-cli:` 아래에 명령 경로를 넣으면 그 명령만 열린다.

막힌 커맨드: `repo delete`·`label delete`·`variable delete`·`repo archive`·`release upload --clobber`.

옛 설명(그 전에는 항상 거부):

| 커맨드 | 이유 |
|---|---|
| `repo delete` | 저장소·이슈·PR·Actions·Release가 통째로 사라지는 되돌릴 수 없는 작업. GitHub 웹 UI(Settings > Danger Zone)에서 직접 삭제해야 한다 |
| `label delete` | 그 라벨이 붙은 모든 이슈·PR에서 연결이 되돌릴 수 없이 사라짐. GitHub 웹 UI(Issues > Labels)에서 직접 삭제해야 한다 |

(`pr delete`/`issue delete`/`issue comment delete`/`pr comment delete`는 커맨드 자체가 없다 — GitHub API에 해당 개념이 없거나 SDK가 제공하지 않는다.)

## 종료 코드

`0`=성공, `2`=인증 오류, `3`=권한 없음, `4`=리소스 없음, `5`=입력 오류, `6`=네트워크 오류.

## JSON 계약

성공/오류 구조는 `docs/design.md#ai-에이전트-모드` 참고. 기본형은 `{ "status": "success", "data": {...} }` / `{ "status": "error", "error": { "code": ..., "message": ... } }`.

## 대표 워크플로우 — AI 코드리뷰

```bash
# 1. PR 변경 파일·diff 조회
github-cli pr diff --repo my-org/my-service 42 --agent

# 2. 필요 시 파일 전체 내용 조회
github-cli file get --repo my-org/my-service src/Foo.tsx --agent

# 3. 리뷰 후 인라인 댓글과 함께 제출
github-cli pr review create --repo my-org/my-service 42 \
  --event COMMENT \
  --comment "src/Foo.tsx:87:에러 처리가 없습니다" --agent

# 4. 인라인 댓글 목록 확인
github-cli pr review list --repo my-org/my-service 42 --agent
```

리뷰 스레드 해결(`discussion resolve` 대응 기능)은 아직 없다 — GitHub가 REST가 아닌 GraphQL로만 지원.
