# Dooray API 레퍼런스 (go-dooray-cli 기능 확장용)

원본 문서: `/Volumes/Develop/workspace/devtools/docs/apis/`
- `Dooray API.md` (전체, 5653줄)
- `Dooray API Summary.md` (요약본, 329줄 — 여기 없는 세부 요청/응답 예시는 원본 참고)
- `Dooray Messenger API.md` (메신저 전용, 408줄 — 원본의 발췌본과 동일)
- `Drooay Admin API.md` (관리자 전용 API — 이번 확장 범위 밖, 조직 멤버 CRUD·부서·이메일 등)

이 문서는 go-dooray-cli 신규 기능(`docs/work-*.md` 참고) 설계에 필요한 엔드포인트만 도메인별로 추려 정리한 것이다. 요청/응답 전체 스키마가 필요하면 원본 문서의 줄 번호를 따라간다.

---

## 공통

- 인증 헤더: `Authorization: dooray-api {TOKEN}`
- 공통 응답 포맷: `{ "header": { isSuccessful, resultCode, resultMessage }, "result": ... }`
- HTTP 상태: 200 성공 / 400 입력오류 / 401 인증실패 / 403 권한없음 / 404 없음 / 409 중복 / 429 rate limit / 500 서버오류
- Rate limit: Token Bucket, 1초마다 토큰 보충. 429 시 재시도 필요 → 목록성 API는 캐싱 고려 대상.
- 페이징: `page`(0-base, 기본 0), `size`(기본 20, 최대 100)

---

## 1. 회원 (Members) — `Dooray API.md:166-284`

| 메서드 | 경로 | 설명 | 비고 |
|---|---|---|---|
| GET | `/common/v1/members` | 멤버 검색 | **`externalEmailAddresses` 필수 파라미터** (문서에 명시, 없으면 400). `name`/`userCode`도 검색조건으로 나열되어 있으나 필수 여부 불명확 — 실사용 시 검증 필요 |
| GET | `/common/v1/members/{member-id}` | 멤버 상세 | |
| GET | `/common/v1/members/me` | 내 정보 | 토큰 소유자 |

⚠️ **제약**: `GET /common/v1/members`가 이메일 필수라 "조직 전체 멤버 목록"을 자유 조회하는 용도로 쓰기 어렵다. 프로젝트 소속 멤버만 필요하면 아래 `project members` API가 더 적합.

참고 — 프로젝트 멤버 (`Dooray API.md:1308-1418`):
| GET | `/project/v1/projects/{project-id}/members` | 프로젝트 멤버 목록 (`organizationMemberId`, `role`) |
| GET | `/project/v1/projects/{project-id}/members/{member-id}` | 프로젝트 멤버 상세 |

---

## 2. 프로젝트 (Projects) — `Dooray API.md:441-634`

| 메서드 | 경로 | 설명 |
|---|---|---|
| POST | `/project/v1/projects` | 프로젝트 생성 (`code`, `description`, `scope`, `projectCategoryId?`) |
| GET | `/project/v1/projects` | 목록 (`member=me`, `page`, `size`, `type`, `scope`, `state`) |
| GET | `/project/v1/projects/{project-id}` | 상세 |
| POST | `/project/v1/projects/is-creatable` | 생성 가능 여부(코드 중복/형식) 사전 확인 |

⚠️ **제약 (중요)**: 프로젝트 **수정 API가 존재하지 않는다.** `PUT /project/v1/projects/{project-id}`는 문서 전체에 없음. 카테고리(`Dooray API.md:403`), 워크플로우(`:635`), 태그(`:869`), 마일스톤(`:1082`), 멤버(`:1308`) 등 **하위 리소스는 개별 수정 가능**하지만 프로젝트 자체의 code/description/scope/category를 바꾸는 API는 없다.

---

## 3. 프로젝트 태그 (Tags) — `Dooray API.md:869-1081`

| 메서드 | 경로 | 설명 |
|---|---|---|
| POST | `/project/v1/projects/{project-id}/tags` | 태그 생성. `name`이 `"group:tag"` 형식이면 그룹 태그, 아니면 개별 태그 |
| GET | `/project/v1/projects/{project-id}/tags` | 태그 목록 (`tagGroup` 정보 포함) |
| GET | `/project/v1/projects/{project-id}/tags/{tag-id}` | 태그 상세 |
| PUT | `/project/v1/projects/{project-id}/tag-groups/{id}` | **태그 그룹의 `mandatory`/`selectOne` 속성만** 수정 |

⚠️ **제약 (중요)**: 태그 이름·색상 **수정 API 없음**, 태그 **삭제 API 없음**. PUT은 태그 자체가 아니라 "태그 그룹"의 필수/단일선택 속성만 바꾼다. 요청하신 "태그 생성, 수정, 삭제" 중 **생성만 API가 지원**한다.

---

## 4. 업무 / 포스트 (Posts) — `Dooray API.md:1805-2579`

| 메서드 | 경로 | 설명 |
|---|---|---|
| POST | `/project/v1/projects/{project-id}/posts` | 업무 등록 |
| GET | `/project/v1/projects/{project-id}/posts` | 업무 목록 (`postNumber`, 태그/워크플로 등 필터) |
| GET | `/project/v1/projects/{project-id}/posts/{post-id}` | 업무 상세 (body 포함) |
| GET | `/project/v1/posts/{post-id}` | projectId 없이 조회 |
| PUT | `/project/v1/projects/{project-id}/posts/{post-id}` | 업무 수정 |
| PUT | `.../posts/{post-id}/to/{organization-member-id}` | 담당자 지정 |
| POST | `.../posts/{post-id}/set-workflow` | 상태(워크플로) 변경 |
| POST | `.../posts/{post-id}/set-done` | 완료 처리 |
| POST | `.../posts/{post-id}/set-parent-post` | 상위 업무 지정 |
| POST | `.../posts/{post-id}/move` | 다른 프로젝트로 이동 |
| POST/GET/DELETE | `.../posts/{post-id}/files...` | 첨부파일 |

⚠️ **제약**: 업무 **삭제 API 없음** (`set-done`으로 완료 처리만 가능). "포스트 목록, 등록 수정 삭제" 중 **삭제는 API 미지원**.

### 업무 댓글 (Post Logs) — `Dooray API.md:2376-2579`

| 메서드 | 경로 | 설명 |
|---|---|---|
| POST | `.../posts/{post-id}/logs` | 댓글 등록 |
| GET | `.../posts/{post-id}/logs` | 댓글 목록 |
| GET | `.../posts/{post-id}/logs/{log-id}` | 댓글 상세 |
| PUT | `.../posts/{post-id}/logs/{log-id}` | 댓글 수정 |
| DELETE | `.../posts/{post-id}/logs/{log-id}` | 댓글 삭제 |

✅ 업무 댓글은 **CRUD 전부 지원**.

---

## 5. 위키 (Wiki) — `Dooray API.md:3819-4432`

| 메서드 | 경로 | 설명 |
|---|---|---|
| GET | `/wiki/v1/wikis` | 위키 목록 (`id`, `project.id`, `home.pageId`) |
| GET | `/wiki/v1/wikis/{wiki-id}/pages?parentPageId={id}` | 같은 depth 페이지 목록 (parentPageId 없으면 최상위) |
| GET | `/wiki/v1/wikis/{wiki-id}/pages/{page-id}` | 페이지 상세 (body 포함) |
| GET | `/wiki/v1/pages/{page-id}` | wiki-id 없이 조회 |
| POST | `/wiki/v1/wikis/{wiki-id}/pages` | 페이지 생성 (`parentPageId` 필수 — 루트는 wiki의 `home.pageId` 사용, 이미 코드 반영됨) |
| PUT | `.../pages/{page-id}` | 제목+본문 수정 |
| PUT | `.../pages/{page-id}/title` | 제목만 |
| PUT | `.../pages/{page-id}/content` | 본문만 |
| PUT | `.../pages/{page-id}/referrers` | 참조자 (override, null이면 전체삭제) |
| POST | `.../pages/{page-id}/move` | 페이지 이동 |
| DELETE | `.../pages/{page-id}` | 페이지 삭제 |

✅ 위키는 **목록/생성/수정/삭제 전부 지원**.

### 위키 댓글 — `Dooray API.md:4242-4432`

| 메서드 | 경로 | 설명 |
|---|---|---|
| POST/GET/PUT/DELETE | `.../pages/{page-id}/comments[/{comment-id}]` | 댓글 CRUD |

✅ 위키 댓글도 **CRUD 전부 지원** (`mimeType: text/x-markdown` 고정).

---

## 6. 메신저 (Messenger) — `Dooray Messenger API.md` 전체 (= `Dooray API.md:4708-5052`)

| 메서드 | 경로 | 설명 |
|---|---|---|
| POST | `/messenger/v1/channels/direct-send` | 1:1 DM (`text`, `organizationMemberId`) |
| GET | `/messenger/v1/channels` | 내가 속한 대화방 목록 (각 항목에 `users.participants` 포함 — 채널 멤버 목록은 이걸로 대체) |
| POST | `/messenger/v1/channels?idType={email\|member-id}` | 대화방 생성 (direct/private) |
| POST | `.../channels/{channel-id}/members/join` | 멤버 초대 |
| POST | `.../channels/{channel-id}/members/leave` | 멤버 제거 |
| POST | `.../channels/{channel-id}/logs` | 채널에 메시지 전송 |
| PUT | `.../channels/{channel-id}/logs/{log-id}` | 메시지 수정 |
| DELETE | `.../channels/{channel-id}/logs/{log-id}` | 메시지 삭제 |
| POST | `.../logs/{log-id}/reply` | 답장 |
| POST | `.../threads/create-and-send` | 쓰레드 메시지 전송 |

⚠️ **제약**:
- "메신저 사용자 목록"에 대응하는 **전용 API가 없다.** 조직 멤버는 위 §1의 `GET /common/v1/members`(이메일 필수)로만 조회 가능 — DM 대상 지정 시 이메일을 미리 알아야 `organizationMemberId`를 얻을 수 있다.
- "메신저 채널 사용자 목록"도 **전용 API가 없다.** `GET /messenger/v1/channels` 응답의 `users.participants` 필드에서 채널별로 추출해야 한다(내가 속한 채널만 조회 가능).

---

## 7. 이번 확장에서 API가 지원하지 않는 것 (요약)

| 요청 기능 | 상태 |
|---|---|
| 프로젝트 수정 | ❌ API 없음 |
| 태그 수정(이름/색상) | ❌ API 없음 (태그그룹 mandatory/selectOne만 가능) |
| 태그 삭제 | ❌ API 없음 |
| 포스트(업무) 삭제 | ❌ API 없음 (완료 처리만 가능) |
| 메신저 사용자 목록 (조직 전체) | ⚠️ 이메일 필수 검색만 가능, 자유 목록 조회 불가 |
| 메신저 채널 사용자 목록 | ⚠️ 전용 API 없음, 채널 목록 응답에서 파생 |

나머지(회원 조회, 프로젝트 목록/생성, 태그 생성/목록, 포스트 목록/등록/수정, 업무 댓글 CRUD, 위키 목록/등록/수정/삭제, 위키 댓글 CRUD, 메신저 DM/채널 전송)는 전부 지원된다.
