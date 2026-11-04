# drive 커맨드 추가 (go-integrations-sdk 드라이브 API 연동)

## 배경

사용자가 두레이 드라이브 연동을 SDK·CLI·MCP 세 저장소 모두에 요청(2026-09-08)해, `go-integrations-sdk`의 `pkg/dooray`에 드라이브 API가 먼저 추가됐다(`go-integrations-sdk/docs/tasks/20260908-dooray-drive-sdk.md`). 이 문서는 그 SDK를 소비하는 이 저장소(CLI) 쪽 작업이다.

로컬 개발 중에는 SDK가 아직 버전 태그(`pkg/dooray/vX.Y.Z`)를 발행하지 않아, 형제 디렉터리 오버레이용 `go.work`(커밋 안 함, `.gitignore`에 추가)로 `../go-integrations-sdk/pkg/dooray`를 로컬 경로로 참조해 개발·검증했다. **SDK가 실제로 태그를 찍기 전까지 `go.mod`의 `require gitlab.frefins.link/sk.choi/go-integrations-sdk/pkg/dooray`는 여전히 이전 버전(v0.3.0)을 가리킨다** — 태그 발행 후 `go get .../pkg/dooray@vX.Y.Z`로 갱신해야 실제로 동작한다.

## 범위 — 추가한 커맨드

`internal/cli/drive`(+ `file`/`folder`/`sharedlink` 하위 패키지), `root.go`에 등록.

| 커맨드 | SDK 메서드 |
|---|---|
| `drive list` | `ListDrives` |
| `drive get <drive-id>` | `GetDrive` |
| `drive changes <drive-id>` | `GetDriveChanges` |
| `drive file list` | `ListDriveFiles` |
| `drive file get <file-id>` | `GetFileMeta` |
| `drive file upload <local-file>` | `UploadFile` |
| `drive file download <file-id>` | `DownloadFile` |
| `drive file update <file-id> <local-file>` | `UpdateFileContent` |
| `drive file rename <file-id>` | `RenameFile` |
| `drive file copy <file-id>` | `CopyFile` |
| `drive file move <file-id>` | `MoveFile` |
| `drive folder create <parent-folder-id>` | `CreateFolder` |
| `drive shared-link create <file-id>` | `CreateSharedLink` |
| `drive shared-link list <file-id>` | `ListSharedLinks` |
| `drive shared-link get <file-id> <link-id>` | `GetSharedLink` |
| `drive shared-link update <file-id> <link-id>` | `UpdateSharedLink` |

파일 영구삭제·공유링크 삭제는 SDK가 제공하지 않아 커맨드 자체를 두지 않았다(스텁도 아님 — `post comment delete` 등이 2026-07-09 제거된 것과 동일 판단).

## 설계 결정

- **driveID 해석 경로를 세 갈래로 나눴다** — 상세 근거는 `docs/design.md`의 "비자명한 설계 결정"(2026-09-08 항목)에 기록. 요약: 이미 있는 파일을 다루는 명령은 `GetFileMeta(fileID)`로 driveID를 자동 조회해 `--project`조차 필요 없고(`wiki comment`와 동일 패턴), 새 파일/폴더를 만드는 명령(`file list`/`file upload`/`folder create`)만 `--drive-id` 또는 `--project`를 요구한다.
- **`cache.json`의 `ProjectEntry`에 `driveId` 추가**(`internal/cache/cache.go`, `SetProject` 시그니처 변경) — `wikiId`와 나란히 캐싱해 `cliutil.ResolveProject`가 그대로 재사용된다. `cliutil.ResolveDriveID`(신규, `resolve.go`)가 `--drive-id` 우선, 없으면 `--project` 경유로 폴백한다.
- **`dooray.fileHost` 설정을 그대로 통과만 시킨다** — `drive file upload/download/update` 3개 커맨드만 `cfg.Dooray.FileHost`가 설정된 경우에 한해 `client.SetFileHost(...)`를 호출한다. 기본값(SDK가 host에서 자동 유도)이면 아무 것도 안 해도 된다.

## 라이브 테스트 결과 (2026-09-08, 실 Dooray 토큰·DEV 프로젝트 대상)

SDK(`go-integrations-sdk`)가 로컬 `go.work` 오버레이로 연결된 상태에서 이 CLI 바이너리로 직접 검증했다. 상세 원인·수정 내용은 `go-integrations-sdk/docs/tasks/20260908-dooray-drive-sdk.md`의 "라이브 테스트 결과" 참고(다른 저장소).

- **읽기 커맨드는 전부 정상 동작 확인**: `drive list`(개인/프로젝트), `drive get`(멤버 목록 포함), `drive changes`, `drive file list`(`--drive-id`/`--project` 둘 다), `drive file get`, `drive shared-link list`(빈 목록).
- **`drive file download`에서 SDK 버그 발견·수정**: `DownloadFile`이 `file-api.dooray.com`을 부르는 경로에 실제로 필요한 `/downloads` 세그먼트가 빠져 있어 항상 404였다(`UploadFile`/`UpdateFileContent`도 `/uploads` 세그먼트 누락으로 동일 문제). SDK를 고친 뒤 실제 파일(2.2MB PDF) 다운로드로 재현·확인했다.
- **`--project` 드라이브 해석에서 CLI 자체 버그는 아니지만 실사용 문제 발견**: 드라이브 커맨드 도입 이전에 캐싱된 `cache.json` 항목(예: 기존 `DEV`)엔 `driveId`가 없어 "프로젝트에 드라이브가 없습니다" 오류가 났다 — `--refresh`로 우회 확인. README에 안내 추가.
- **쓰기 커맨드(`drive file upload`/`update`/`rename`/`copy`/`move`, `drive folder create`, `drive shared-link create`/`update`)는 아직 라이브 테스트 전** — 실 Dooray 테넌트에 데이터를 남기는 작업이라, 삭제 기능이 없어 되돌릴 수 없다는 이유로 사용자가 지금은 보류하기로 결정했다(2026-09-08). 재개 시점은 사용자가 정한다.

## `pkg/dooray` 의존성 갱신 + CI 복구 (2026-09-09)

위 라이브 테스트 이후 `go-integrations-sdk`가 `pkg/dooray/v0.7.0`을 발행해(사용자 승인) `go.mod`를 갱신하려던 중, 이 드라이브 작업과 무관한 기존 문제를 발견했다: `go.mod`가 `v0.3.0`에 멈춰 있는데 코드는 이미 2026-07-26 커밋부터 그 이후 버전(v0.4.0~v0.6.0)의 `Milestone`/`PostUserInput`/`ParentPostID` 등을 쓰고 있어, **원격 `main`의 CI가 2026-08-22부터 계속 실패 중**이었다. `go get .../pkg/dooray@v0.7.0` + `go mod tidy`로 한 번에 갱신해 공백을 해소하고, 로컬 `go.work` 오버레이도 제거했다. GitLab 파이프라인(#6608) `success` 확인 — 상세는 `changelog/20260909.md` 참고.

## 작업 순서

- [x] `.gitignore`에 로컬 오버레이용 `go.work`/`go.work.sum` 추가
- [x] `internal/cache/cache.go`: `ProjectEntry.DriveID`, `SetProject` 시그니처 변경
- [x] `internal/cli/cliutil/resolve.go`: `ResolveProject`/`ResolveWikiHomePage`에 `DriveID` 반영, `ResolveDriveID` 신설
- [x] `internal/config/config.go`: `DoorayConfig.FileHost` 추가
- [x] `internal/cli/drive`(+`file`/`folder`/`sharedlink`) 16개 커맨드 구현, `root.go` 등록
- [x] `go build`/`go vet`/`gofmt` 통과, `--help` 트리 스모크 테스트, 설정 누락 시 에이전트 모드 에러 봉투 확인
- [x] `README.md`(config 표, 커맨드 표, 사용 예시, 삭제·수정 제약 표), `docs/design.md`(컴포넌트 상태, config 스키마, 삭제·수정 제약, 현재 구현 한계, 비자명한 설계 결정) 갱신
- [x] 실 Dooray 토큰으로 라이브 테스트(읽기 전용) — 위 "라이브 테스트 결과" 참고. SDK 버그 발견 계기가 됨
- [ ] 실 Dooray 토큰으로 쓰기 커맨드 라이브 테스트 — **사용자 보류 결정**, 재개 시점 미정
- [x] `pkg/dooray/v0.7.0` 태그 발행 후 `go.mod` 갱신, 로컬 오버레이 `go.work` 제거하고 빌드 재확인 — 위 "의존성 갱신 + CI 복구" 참고
