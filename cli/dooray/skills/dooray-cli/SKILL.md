---
name: dooray-cli
description: Use when the user needs to read or write Dooray data — projects, tags, posts (tasks), wiki pages, drive files, workflow states, comments, messenger messages, or member/organization info — from the command line, e.g. creating a task from a spec file, updating a wiki page, uploading/downloading a drive file, changing a task's workflow status, or looking up a colleague's Dooray member info. Invokes the dooray-cli binary in --agent mode for JSON output. project update, tag update, tag delete, and post delete always refuse execution — Dooray has no such API endpoint. Drive file/shared-link permanent delete isn't provided at all (no command).
---

# dooray-cli

Dooray REST API로 프로젝트·태그·업무(포스트)·위키·드라이브·메신저·회원·조직을 조회·등록·수정하는 CLI.

## 사전 확인

```bash
which dooray-cli
```

설정 파일은 `~/.config/dooray-cli/config.yaml`. 없으면 `config.yaml.example`을 복사해 `dooray.host`/`dooray.token`을 채워야 한다(대화형 `config init` 커맨드는 없다 — README "설정" 참고).

Admin API 전용 커맨드(`member list`/`member get`/`organization list`)는 `dooray.adminToken`이 별도로 필요하다. `member me`는 일반 토큰으로 충분.

## 항상 `--agent` 플래그를 쓴다

`--agent`를 켜면 확인 프롬프트 없이 항상 JSON을 출력한다.

## 별칭 → 실제ID 변환

업무는 `--project`에 프로젝트 코드(예: `DEV`) 또는 ID를, 업무 번호는 `"DEV/42"`의 `42`처럼 사람이 읽는 별칭을 그대로 넘기면 CLI가 내부에서 실제ID로 변환한다. 브랜치명/커밋 메시지에서 `DEV-42` 같은 별칭을 뽑아 그대로 넘겨도 된다.

## 커맨드

| 커맨드 | 설명 |
|---|---|
| `project list` / `project get <code\|id>` | 프로젝트 조회 |
| `project create --code ...` | 프로젝트 생성 |
| `tag list` / `tag get <tag-id>` | 태그 조회 (`--project`) |
| `tag create --project --name ...` | 태그 생성 |
| `tag group update <group-id>` | 태그 그룹 mandatory/select-one 변경 |
| `workflow list --project` | 워크플로(상태) 목록 — `post workflow`에 넘길 ID 조회용 |
| `milestone list/get/create/update --project` | 단계(마일스톤) 조회·생성·수정 |
| `post list --project [...]` | 작성자·담당자·참조자·태그·워크플로·단계·기간별 업무 목록 |
| `post get <number\|id> --project` | 업무 상세(본문 포함) |
| `post children <number\|id> --project` | 직접 하위 업무 조회 |
| `post create <md-file> --project [--subject] [--assignee] [--cc] [--milestone-id]` | 담당자·참조자·단계를 포함한 업무 등록 |
| `post update <md-file> --project [--subject] [--id] [--assignee] [--cc] [--milestone-id]` | 업무 수정. 목록 옵션은 전달하면 전체 교체 |
| `post tag set <number\|id> --project --tag ...` | 태그 지정 — **기존 태그 전체 교체**(기존 것도 다시 나열해야 유지됨) |
| `post workflow <number\|id> --project --workflow-id` | 상태 변경 |
| `post done <number\|id> --project` | 완료 처리 |
| `post comment list/get/create/update` | 업무 댓글 |
| `wiki list --project [--parent]` / `wiki get <page-id>` | 위키 조회(`get`은 `--project` 불필요) |
| `wiki create <md-file> --project [--subject] [--parent] [--referrer …]` | 위키 등록. `--referrer`는 organizationMemberId 또는 이메일(반복 가능). 이메일이 없거나 여러 명이면 실패 |
| `wiki update <md-file> --project [--subject] [--id] [--referrer …]` | 위키 수정. `--id` 생략 시 레지스트리 자동 조회. `--referrer`를 주면 참조자 목록을 통째로 교체, 생략하면 기존 참조자 유지 |
| `wiki comment list/get/create/update` | 위키 댓글(`--project` 불필요) |
| `drive list` / `drive get <drive-id>` | 드라이브 조회(`--project` 불필요) |
| `drive changes <drive-id>` | 드라이브 파일 변경사항 커서 조회(폴링용) |
| `drive file list [--drive-id\|--project] [--parent]` | 드라이브 파일/폴더 목록 |
| `drive file get <file-id>` | 파일 메타 조회(drive-id 불필요) |
| `drive file upload [--drive-id\|--project] [--parent] <local-file>` | 파일 업로드 |
| `drive file download <file-id> --output <path>` | 파일 다운로드(drive-id 불필요) |
| `drive file update <file-id> <local-file>` | 새 버전 업로드(drive-id 불필요) |
| `drive file rename <file-id> --name` | 이름 변경(drive-id 불필요) |
| `drive file copy <file-id> --dest-folder-id [--dest-drive-id]` | 파일 복사(drive-id 불필요) |
| `drive file move <file-id> --dest-folder-id` | 파일 이동. `trash`는 휴지통 이동일 뿐 영구삭제 아님(drive-id 불필요) |
| `drive folder create <parent-folder-id> [--drive-id\|--project] --name` | 폴더 생성 |
| `drive shared-link create <file-id> --expires-at [--scope]` | 공유링크 생성 |
| `drive shared-link list/get/update <file-id> [<link-id>]` | 공유링크 조회·수정(drive-id 불필요) |
| `messenger send --channel --text` / `messenger dm --to --text` | 메신저 전송 |
| `messenger channel list [--with-names]` / `messenger channel members <channel-id>` | 채널 조회(`--with-names`: direct 채널 상대 이름, members: 이름·이메일 포함) |
| `member me` | 내 정보(일반 토큰) |
| `member project-list --project` | 담당자 후보와 organization member ID 조회 |
| `member search --name\|--email\|--user-code` | 이름 등으로 구성원 검색 → ID (일반 토큰, 동명이인이면 여러 명) |
| `member list` / `member get <id>` | 회원 조회(**Admin API 토큰 필요**) |
| `organization list` | 하위 조직 조회(**Admin API 토큰 필요**) |
| `cache clear` | 로컬 캐시 초기화(서버 데이터 무관) |

## 항상 거부되는 커맨드

| 커맨드 | 이유 |
|---|---|
| `project update` | Dooray REST API에 프로젝트 수정 엔드포인트 없음 |
| `tag update` | Dooray REST API에 태그 이름·색상 수정 엔드포인트 없음 |
| `tag delete` | Dooray REST API에 태그 삭제 엔드포인트 없음 |
| `post delete` | Dooray REST API에 업무 삭제 엔드포인트 없음(`post done`으로 완료 처리만 가능) |

드라이브 파일 영구삭제·공유링크 삭제는 위 표와 다르다 — Dooray API는 지원하지만 SDK가 정책상 제공하지 않아 **커맨드 자체가 없다**(거부 스텁도 아님). 휴지통으로 옮기려면 `drive file move --dest-folder-id trash`(삭제가 아니라 되돌릴 수 있는 이동)를 쓴다.

## 종료 코드

`0`=성공, `2`=인증 오류, `3`=권한 없음, `4`=리소스 없음, `5`=입력 오류, `6`=네트워크 오류, `7`=충돌, `8`=rate limit.

## JSON 계약

```json
// 성공
{ "status": "success", "data": { }, "meta": { "total": 42, "page": 0, "per_page": 20 } }

// 오류
{ "status": "error", "error": { "code": 404, "message": "project \"DEV2\" not found" } }
```

## 웹 링크

`post list`·`post get`·`post create`·`post update`·`wiki create`·`wiki update` 답의 `url`이 웹 주소다(업무는 `postId`도 온다). 주소를 직접 만들지 말고 `url`을 그대로 쓴다. `url`이 없으면 회사 웹 주소를 못 찾은 것이니 링크 없이 답한다(설정의 `web`을 적으면 나온다).

## 대표 워크플로우 — 스펙 문서로 업무 등록 후 상태 관리

```bash
dooray-cli member project-list --project DEV --agent            # 담당자 ID 확인
dooray-cli milestone list --project DEV --agent                 # 단계 ID 확인
dooray-cli post create --project DEV --assignee <member-id> --milestone-id <id> docs/feat-login.md --agent
dooray-cli workflow list --project DEV --agent                 # workflow-id 확인
dooray-cli post workflow 42 --project DEV --workflow-id <id> --agent
dooray-cli post comment create 42 --project DEV --body "확인했습니다" --agent
```

상위·하위 관계는 `post get`과 `post children`으로 조회만 한다. 첨부파일
목록·다운로드, 업무 템플릿, 프로젝트 간 이동, 관계 설정·변경은 지원하지
않는다.
