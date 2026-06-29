# go-dooray-cli 설계 문서

## 운영 환경·제약

- 로컬에서 직접 실행하는 CLI 도구 (서버·데몬 없음)
- AI가 문서를 작성하고 두레이에 등록·수정하는 용도로 주로 사용
- Dooray REST API 호출 후 결과(ID, 링크)를 stdout 출력
- 기능이 지속적으로 추가될 예정 → 서브커맨드 구조로 확장 가능하게 설계

---

## CLI 인터페이스

```
dooray-cli [-c config.yaml] [-r registry.json] <command> [flags] <args>
```

| 커맨드 | 플래그 | 인수 | 설명 |
|---|---|---|---|
| `post` | `--project <코드>` | `<md 파일>` | 두레이 업무 등록 |
| `put` | `--project <코드>` `[--id <번호\|ID>]` | `<md 파일>` | 두레이 업무 수정 |
| `wiki-post` | `--project <코드>` `[--parent <pageId>]` | `<md 파일>` | 두레이 위키 페이지 등록 |
| `wiki-put` | `--project <코드>` `[--id <pageId>]` | `<md 파일>` | 두레이 위키 페이지 수정 |

```bash
dooray-cli post      --project DEV docs/feat-login.md
dooray-cli put       --project DEV docs/feat-login.md          # --id 생략: 레지스트리 자동 조회
dooray-cli put       --project DEV --id 42 docs/feat-login.md
dooray-cli wiki-post --project DEV docs/feat-login.md
dooray-cli wiki-post --project DEV --parent 3521165468947041024 docs/feat-login.md
dooray-cli wiki-put  --project DEV docs/feat-login.md          # --id 생략: 레지스트리 자동 조회
dooray-cli -c /path/to/config.yaml post --project DEV docs/feat-login.md
dooray-cli -r /path/to/registry.json post --project DEV docs/feat-login.md
```

---

## 컴포넌트 역할

| 패키지 | 역할 | 상태 |
|---|---|---|
| `cmd/main.go` | 플래그 파싱, 서브커맨드 분기 | 완료 |
| `internal/config` | YAML 로드, 필수값 검증 | 완료 |
| `internal/dooray` (task.go) | 프로젝트·업무 API HTTP 클라이언트 | 완료 |
| `internal/dooray` (wiki.go) | 위키 API HTTP 클라이언트 | 완료 |
| `internal/mdparse` | MD 파일 → subject + body 추출 | 완료 |
| `internal/registry` | 등록 이력 JSON 저장·조회 | 완료 |

---

## 데이터 흐름

### 업무 등록 (post)

```
md 파일
  └─ mdparse → subject (첫 번째 # 제목)
             → body    (파일 전체 내용)
                 │
--project DEV    │
  └─ GET /project/v1/projects?member=me
     → code == "DEV" 인 프로젝트 찾기
     → projectID ──────────────────────┐
                                       ↓
                                 dooray.Client
                                   POST .../posts  →  postID
                                       │
                                       ↓
                                 stdout: postID
                                         + URL (web 설정 시)
```

### 업무 수정 (put)

```
--id 42  →  FetchPostByNumber(projectID, "42")  →  postID, taskNumber
--id {15자+}  →  postID 직접 사용
         →  UpdatePost(projectID, postID, subject, body)
         →  stdout: taskNumber + URL (web 설정 시)
```

### 위키 페이지 등록 (wiki-post)

```
md 파일
  └─ mdparse → subject, body
                 │
--project DEV    │
  └─ GET /project/v1/projects?member=me
     → code == "DEV" 인 프로젝트 찾기
     → wikiID (wiki.id 필드) ──────────┐
                                       ↓
[--parent pageId]              dooray.Client
                                 POST /wiki/v1/wikis/{wikiId}/pages
                                       │
                                       ↓
                                 stdout: pageID
                                         + URL (web 설정 시)
```

### 위키 페이지 수정 (wiki-put)

```
--id pageId
--project DEV  →  wikiID 조회 (프로젝트 목록 API)
               →  PUT /wiki/v1/wikis/{wikiId}/pages/{pageId}
               →  stdout: pageId + URL (web 설정 시)
```

---

## MD 파싱 규칙

- 첫 번째 `# 제목` 줄 → task/wiki subject (앞의 `# ` 제거)
- 파일 전체 내용 → body (`mimeType: text/x-markdown`)
- `#` 제목이 없으면 파일명(확장자 제외)을 subject로 사용

---

## 설정 파일

파일명: `config.yaml` / 예제: `config.yaml.example`

탐색 순서: `--config 플래그` → `./config.yaml` → `~/.config/dooray-cli/config.yaml`

```yaml
dooray:
  host: https://api.dooray.com          # API 엔드포인트 (필수)
  token: "tenantId:apiToken"            # 인증 토큰 (필수)
  web: https://xxx.dooray.com           # 웹 UI 베이스 URL (선택, 링크 출력용)
  registry: /path/to/registry.json      # 레지스트리 파일 경로 (선택, 기본: ~/.config/dooray-cli/registry.json)
```

- `web` 미설정 시 등록·수정 결과로 ID만 출력, 설정 시 ID + URL 출력
- `registry` 미설정 시 `~/.config/dooray-cli/registry.json` 사용
- `-r 플래그` > `config.yaml registry` > 기본값 순으로 우선순위 적용
- 프로젝트 코드 → ID 매핑은 저장하지 않는다. 실행 시 API로 조회한다.

---

## 레지스트리

`post`/`wiki-post` 실행 시 결과를 JSON에 기록한다. `put`/`wiki-put` 에서 `--id` 생략 시 여기서 조회한다.

```json
{
  "tasks": {
    "DEV:docs/feat-login.md": { "postId": "...", "registeredAt": "..." }
  },
  "wikis": {
    "DEV:docs/feat-login.md": { "wikiId": "...", "pageId": "...", "registeredAt": "..." }
  }
}
```

키 형식: `프로젝트코드:파일경로` — 동일 파일을 다른 프로젝트에 등록해도 충돌 없음.

---

## 링크 출력 형식

| 커맨드 | 출력 |
|---|---|
| `post` | `{postId}` / `{web}/task/{postId}` |
| `put` | `{taskNumber}` / `{web}/task/{postId}` |
| `wiki-post` | `{pageId}` / `{web}/wiki/{wikiId}/{pageId}` |
| `wiki-put` | `{pageId}` / `{web}/wiki/{wikiId}/{pageId}` |

---

## Dooray API

- 인증: `Authorization: dooray-api <token>` 헤더
- 프로젝트 목록: `GET /project/v1/projects?member=me&size=100&page=N`
- 업무 등록: `POST /project/v1/projects/{projectId}/posts`
- 업무 수정: `PUT  /project/v1/projects/{projectId}/posts/{postId}`
- 번호로 조회: `GET  /project/v1/projects/{projectId}/posts?postNumberFrom=N&postNumberTo=N`
- 위키 페이지 등록: `POST /wiki/v1/wikis/{wikiId}/pages`
- 위키 페이지 수정: `PUT  /wiki/v1/wikis/{wikiId}/pages/{pageId}`

---

## 현재 구현 한계

- `post` / `put` / `wiki-post` / `wiki-put` 네 커맨드만 지원
- 업무 담당자(to/cc), 태그, 마일스톤 설정 미지원
- 위키 첨부 파일 업로드 미지원
- 프로젝트 목록 캐시 없음 — 실행마다 API 조회
- 오류 시 stderr 출력 후 exit 1, 재시도 로직 없음
