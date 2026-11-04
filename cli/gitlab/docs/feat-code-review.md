# 기능 문서 — AI 코드리뷰 (`mr diff` + `discussion create`)

## 🎯 Why

터미널(또는 Claude Code 같은 AI 에이전트)에서 GitLab MR의 변경 코드를 읽고, 특정 줄에 인라인 코드리뷰 댓글을 달 수 있도록 한다.

- **문제**: 기존 `comment create`는 GitLab Notes API 기반으로 MR 전체에 달리는 일반 댓글만 지원했다. 코드리뷰에서 유용한 "특정 줄에 달린 인라인 댓글"은 지원하지 않았다.
- **선택 이유**: GitLab Discussions API를 사용하면 MR diff 화면의 해당 줄 옆에 댓글이 표시된다. 사람이 웹 UI에서 줄 번호 옆 `+` 버튼을 눌러 다는 것과 완전히 동일한 형태다.
- **로컬 코드 불필요**: GitLab API만으로 diff 조회와 댓글 게시가 모두 가능하다. 로컬에 저장소를 clone하거나 브랜치를 checkout할 필요 없이 `--project`와 MR IID만 있으면 된다.

## 🧠 Brain Dump

### 전체 흐름

```
1. gitlab-cli mr diff --project org/repo 42 --agent
   └─ GitLab GET /projects/:id/merge_requests/:iid/changes
        └─ diff_refs(sha 3개) + 파일별 unified diff 반환

2. (Claude가 diff를 읽고 리뷰)

3. gitlab-cli discussion create --project org/repo 42 \
     --file path/to/file.java --line 87 -b "댓글 내용" --agent
   └─ GitLab GET /projects/:id/merge_requests/:iid (diff_refs 자동 조회)
   └─ GitLab POST /projects/:id/merge_requests/:iid/discussions
        └─ position(sha 3개 + 파일 경로 + 줄 번호) + body 전송
```

### GitLab Discussions API의 `position`

인라인 댓글을 달려면 GitLab에 아래 세 sha와 파일·줄 정보를 함께 전달해야 한다.

| 필드 | 의미 |
|---|---|
| `base_sha` | MR의 공통 조상 커밋 sha |
| `start_sha` | 대상 브랜치(target branch)의 최신 커밋 sha |
| `head_sha` | 소스 브랜치(source branch)의 최신 커밋 sha |
| `new_path` | 댓글 달 파일 경로 (변경 후 기준) |
| `new_line` | 새 코드 기준 줄 번호 (추가·수정된 줄) |
| `old_path` | 파일명 변경 시 변경 전 경로 (`--old-file` 플래그) |
| `old_line` | 삭제된 줄에 달 때 사용 (`--old-line` 플래그) |

`diff_refs`(sha 3개)는 `discussion create` 내부에서 MR을 한 번 더 조회해 자동으로 채운다. 사용자나 에이전트가 sha를 직접 입력하지 않아도 된다.

### `comment` vs `discussion` 구분

| | `comment create` | `discussion create` |
|---|---|---|
| API | Notes API | Discussions API |
| 표시 위치 | MR 전체 댓글 탭 | diff 화면의 해당 줄 옆 |
| 필수 정보 | body | body + file + line |
| `$EDITOR` 지원 | 있음 (일반 모드) | 없음 (항상 `--body` 필수) |

`discussion create`는 `$EDITOR`를 지원하지 않는다. 인라인 댓글은 파일·줄 번호와 함께 구조화된 입력이 필요하고, 코드리뷰 자동화(에이전트)가 주 사용 시나리오이기 때문이다.

### go-gitlab v0.108.0 주의사항

- `MergeRequest.DiffRefs`는 struct 값 타입(nil 불가) → `BaseSha == ""`로 "커밋 없는 MR" 여부 판별
- `CreateMergeRequestDiscussionOptions.Position`은 `*PositionOptions` 타입 → `*NotePosition`과 혼동 주의 (후자는 Note 읽기용)
- `PositionOptions`의 모든 필드는 `*string`/`*int` 포인터 → `gitlab.Ptr()`로 감싸서 전달

## 🔥 Priority To Do

- [x] API 레이어: `GetMergeRequestDiffs()` 추가 (`internal/api/mr.go`)
- [x] CLI 레이어: `mr diff <iid>` 커맨드 신설 (`internal/cli/mr/diff.go`)
- [x] API 레이어: `CreateDiscussion()` 신설 (`internal/api/discussion.go`)
- [x] CLI 레이어: `discussion create <iid>` 커맨드 신설 (`internal/cli/discussion/`)
- [x] 루트 커맨드에 `discussion` 등록 (`internal/cli/root.go`)
- [x] 실 GitLab 인스턴스에서 동작 검증
- [x] API 레이어: `DeleteDiscussion()` 신설 (`internal/api/discussion.go`)
- [x] CLI 레이어: `discussion delete <iid> <discussion-id>` 커맨드 신설 (`internal/cli/discussion/delete.go`)

## 🛠 Task Breakdown

### `mr diff` — MR 변경 코드 조회

go-gitlab의 `MergeRequests.GetMergeRequestChanges()`를 호출해 변경 파일 목록과 unified diff를 가져온다. 응답에 포함된 `DiffRefs`(sha 3개)도 함께 반환한다.

출력 포맷:
- **human 모드**: `--- old_path / +++ new_path` 헤더 + unified diff 텍스트
- **JSON/에이전트 모드**: `diff_refs` 객체 + `changes` 배열 (구조화 출력 — Claude가 파싱하기 적합)

### `discussion delete` — 인라인 코드리뷰 댓글 삭제

`GetMergeRequestDiscussion()`으로 discussion을 조회해 첫 번째 note ID를 얻은 뒤 `DeleteMergeRequestDiscussionNote()`를 호출한다. note가 1개인 discussion은 이 호출로 discussion 자체가 삭제된다.

플래그:

| 플래그 | 설명 | 필수 |
|---|---|---|
| `--yes` | 확인 프롬프트 건너뜀 | - |

에이전트 모드에서는 `--yes` 없이도 프롬프트 없이 바로 삭제한다.

### `discussion create` — 인라인 코드리뷰 댓글 게시

내부에서 두 번의 GitLab API를 순서대로 호출한다.

1. `GetMergeRequest()` → `diff_refs` 자동 조회
2. `Discussions.CreateMergeRequestDiscussion()` → `PositionOptions`에 sha 3개 + 파일·줄 정보 채워서 전송

플래그:

| 플래그 | 설명 | 필수 |
|---|---|---|
| `--file` / `-f` | 댓글 달 파일 경로 (new_path 기준) | ✓ |
| `--line` / `-l` | 새 코드 기준 줄 번호 | ✓ |
| `--body` / `-b` | 댓글 내용 | ✓ |
| `--old-file` | 파일명 변경 시 old_path | - |
| `--old-line` | 삭제된 줄에 달 때 old_line | - |

## 📝 Notes

- **줄 번호는 새 파일 기준**: `--line`은 변경 후 파일의 줄 번호다. 추가된 줄(`+`)이나 변경되지 않은 컨텍스트 줄에 달 수 있다. 삭제된 줄(`-`)에 달려면 `--old-line`을 사용한다.
- **`mr diff`의 `diff_refs`를 `discussion create`에서 재사용하지 않음**: `discussion create`가 내부에서 직접 MR을 조회하므로 `mr diff` 출력의 `diff_refs`를 별도로 파싱해 플래그로 넘길 필요가 없다. 에이전트 입장에서 두 커맨드가 독립적으로 호출 가능하다.
- **파일명이 바뀐 경우**: `--file`에는 변경 후 경로(`new_path`)를 넣고, `--old-file`에 변경 전 경로(`old_path`)를 명시해야 한다. 생략 시 `old_path == new_path`로 처리한다.
- **커밋이 없는 MR**: `diff_refs.base_sha`가 빈 문자열이면 에러를 반환한다. 소스 브랜치에 아직 커밋이 없는 상태다.
