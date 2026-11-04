# Changelog

## 2026-11-04

- 릴리스 문자열 점검(`check-strings.sh`) 결함 수정: SIGPIPE로 키를 놓치던 fail-open 제거, 걸린 값 로그 노출 제거, 없는 파일 거부.
- 릴리스 자동화: `main` 머지 때 자동 태그 + 비공개 Release + garble 빌드본 공개 릴리스(`dooray-cli/vX.Y.Z`) — `.github/workflows/release.yml`. 상세는 `changelog/20261104.md`.

## 2026-10-08

- `member search` 신설(일반 토큰, `--name`/`--email`/`--user-code`) — 이름으로 organizationMemberId를 찾아 DM 대상을 특정할 수 있게 함. `messenger channel members`에 이름·이메일 열 추가, `messenger channel list --with-names`로 direct 채널 상대 이름 표시. 상세는 `changelog/20261008.md`.

## 2026-09-09

- `pkg/dooray` 의존성을 `v0.3.0` → `v0.7.0`으로 갱신(`go.mod`/`go.sum`). 이 버전이 오래 방치돼 있던 탓에 원격 CI가 2026-08-22부터 계속 실패 중이었던 것을 발견해 함께 복구했다(GitLab 파이프라인 재확인, 통과). 상세 내용은 `changelog/20260909.md` 참고.

## 2026-09-08

- `drive` 커맨드 신설(`drive`/`drive file`/`drive folder`/`drive shared-link`, 16개) — 드라이브·파일 조회, 업로드·다운로드·버전갱신, 폴더 생성, 복사·이동, 공유링크 생성·조회·수정. 영구삭제·공유링크 삭제는 SDK 정책상 제공하지 않아 커맨드 자체를 두지 않았다.
- 이미 있는 파일을 다루는 명령(`file get/download/update/rename/copy/move`, `shared-link *`)은 `--project` 없이 file-id만으로 동작 — `wiki comment`와 동일하게 파일 메타 조회로 드라이브ID를 자동 해석한다.
- `dooray.fileHost` 설정 추가(선택) — 드라이브 파일 업로드/다운로드/버전갱신 전용 호스트를 오버라이드할 때만 필요.
- SDK(`go-integrations-sdk`)가 아직 실 토큰으로 검증되지 않아 이 CLI도 동일하게 미검증 상태. 상세 내용은 `changelog/20260908.md` 참고.

## 2026-07-26

- 업무 생성·수정에 담당자·참조자·만기일·단계·태그·우선순위 플래그 추가
- 업무 목록 필터 전체 확장, `post children` 하위 업무 조회 추가
- `member project-list` 담당자 후보 조회와 `milestone` 단계 관리 명령 추가
- 첨부파일·템플릿·프로젝트 이동·상하위 관계 변경은 제외

## 2026-07-16

- `workflow list` 커맨드 신설 — `post workflow --workflow-id`에 넘길 ID를 조회할 방법이 없던 공백을 메웠다(SDK `pkg/dooray v0.3.0`의 `ListWorkflows` 반영)
- `README.md`에 "별칭과 실제ID" 절 추가 — GitLab/GitHub 브랜치명이 Dooray 별칭 기준으로 만들어져 별칭→실제ID 변환이 필요하다는 배경 기록

## 2026-07-13

- GitLab CI에 `publish` 스테이지 추가 — 태그 push 시 GitLab Package Registry에 바이너리를 발행해 `dooray-mcp`가 소스 체크아웃 없이 받아 쓸 수 있게 함(`go-github-cli`에 먼저 적용한 패턴과 동일)

## 2026-07-09

- `internal/dooray`를 제거하고 외부 SDK(`go-integrations-sdk/pkg/dooray`)로 전환
- SDK 삭제 미제공 정책에 따라 `post comment delete`/`wiki delete`/`wiki comment delete` 커맨드 제거
- `.gitlab-ci.yml` 신규 작성 (private module 인증 포함)

## 2026-07-08

- `--project`/`project get`이 프로젝트 code뿐 아니라 실제 project id도 받도록 수정 (`dooray.FindProject`)
- 메신저 `send`/`dm` 응답의 `result.id`가 JSON 숫자로 오는 경우 파싱 실패하던 버그 수정 (`flexID`)

## 2026-07-04

- Cobra + AI 에이전트 모드(`--agent`)로 전면 전환, 기존 4개 명령을 `post create`/`post update`/`wiki create`/`wiki update`로 재편
- 프로젝트/태그/업무/댓글/위키/메신저/회원/조직 신규 도메인 추가 (Admin API 지원 포함)
- 프로젝트·위키 조회용 임시 TTL 캐시 신설 (`internal/cache`, `--refresh`, `cache clear`)

## 2026-06-29

- `wiki-post` 커맨드: MD 파일로 두레이 위키 페이지 등록
- `wiki-put` 커맨드: MD 파일로 두레이 위키 페이지 수정
- 업무·위키 등록/수정 후 URL 링크 출력 (`config.yaml`에 `dooray.web` 설정 시)
- 레지스트리(`~/.config/dooray-cli/registry.json`): 등록 정보 저장, `put`/`wiki-put` 시 `--id` 자동 조회
- `-r` 플래그 및 `config.yaml dooray.registry` 로 레지스트리 위치 지정 가능
- 설정 파일 탐색에서 `./config.yaml` 제거 — `-c 플래그` → `~/.config/dooray-cli/config.yaml` 순으로 단순화
- 위키 페이지 생성 시 `parentPageId` 누락으로 인한 400 오류 수정 — `--parent` 생략 시 위키 홈 페이지 ID 자동 조회

## 2026-06-25

- `build.sh`: darwin arm64/amd64 동시 빌드, 현재 arch에 맞는 바이너리를 `/usr/local/bin/`에 설치 (sudo)
- `task.go`: 프로젝트 목록 API 엔드포인트 수정 (`/project/v1/projects?member=me`)
- `cmd/main.go`: `--id`에 Dooray post ID(15자 이상) 직접 지정 지원

## 2026-06-24

- 프로젝트 초기 구성
- `post` 커맨드: MD 파일로 두레이 업무 등록
- `put` 커맨드: MD 파일로 두레이 업무 수정
