# go-dooray-cli 설계 문서

## 운영 환경·제약

- 로컬에서 직접 실행하는 CLI 도구 (서버·데몬 없음)
- Dooray REST API 호출 후 결과를 stdout 출력
- 기능이 지속적으로 추가될 예정 → 서브커맨드 구조로 확장 가능하게 설계

---

## CLI 인터페이스

```
go-dooray-cli [-c config.yaml] <command> [flags] <args>
```

| 커맨드 | 플래그 | 인수 | 설명 |
|---|---|---|---|
| `post` | `--project <코드>` | `<md 파일>` | 두레이 업무 등록 |
| `put` | `--project <코드>` `--id <번호>` | `<md 파일>` | 두레이 업무 수정 |

```bash
go-dooray-cli post --project DEV docs/feat-login.md
go-dooray-cli put  --project DEV --id 42 docs/feat-login.md
go-dooray-cli -c /path/to/config.yaml post --project DEV docs/feat-login.md
```

---

## 컴포넌트 역할

| 패키지 | 역할 | 상태 |
|---|---|---|
| `cmd/main.go` | 플래그 파싱, 서브커맨드 분기 | 완료 |
| `internal/config` | YAML 로드, 필수값 검증 | 완료 |
| `internal/dooray` | Dooray API HTTP 클라이언트 | 완료 |
| `internal/mdparse` | MD 파일 → subject + body 추출 | 완료 |

---

## 데이터 흐름

```
md 파일
  └─ mdparse → subject (첫 번째 # 제목)
             → body    (파일 전체 내용)
                 │
--project DEV    │
  └─ GET /project/v1/member/projects
     → code == "DEV" 인 프로젝트 찾기
     → projectID ──────────────────────┐
                                       ↓
                                 dooray.Client
                                   POST .../posts        (post 커맨드)
                                   PUT  .../posts/{id}  (put 커맨드)
                                       │
                                       ↓
                                 stdout: 업무 번호 출력 (예: DEV/42)
```

### put 커맨드 업무 수정 흐름

`--id` 는 업무 번호(예: `42`). Dooray API는 내부 post ID 필요하므로 수정 전 번호 → ID 조회가 선행된다.

```
--id 42  →  FetchPostByNumber(projectID, "42")  →  postID
         →  UpdatePost(projectID, postID, subject, body)
```

---

## MD 파싱 규칙

- 첫 번째 `# 제목` 줄 → task subject (앞의 `# ` 제거)
- 파일 전체 내용 → task body (`mimeType: text/x-markdown`)
- `#` 제목이 없으면 파일명(확장자 제외)을 subject 로 사용

---

## 설정 파일

파일명: `config.yaml` / 예제: `config.yaml.example`

탐색 순서: `--config 플래그` → `./config.yaml` → `~/.config/dooray-cli/config.yaml`

프로젝트 코드 → ID 매핑은 저장하지 않는다. 실행 시 API 로 조회한다.

```yaml
dooray:
  host: https://xxx.dooray.com
  token: "tenantId:apiToken"
```

---

## Dooray API

- 인증: `Authorization: dooray-api <token>` 헤더
- 프로젝트 목록: `GET /project/v1/member/projects?size=100&page=N`
- 업무 등록: `POST /project/v1/projects/{projectId}/posts`
- 업무 수정: `PUT  /project/v1/projects/{projectId}/posts/{postId}`
- 번호로 조회: `GET  /project/v1/projects/{projectId}/posts?postNumberFrom=N&postNumberTo=N`

---

## 현재 구현 한계

- `post` / `put` 두 커맨드만 지원 (기능 추가 예정)
- 업무 담당자(to/cc), 태그, 마일스톤 설정 미지원
- 프로젝트 목록 캐시 없음 — 실행마다 API 조회
- 오류 시 stderr 출력 후 exit 1, 재시도 로직 없음
