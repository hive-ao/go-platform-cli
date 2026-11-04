# 공개 릴리스 — main 머지 때 자동 태그 + garble 빌드본을 hive-ao/hive-releases에 `sonar-cli/vX.Y.Z`로

묶음 「MCP 공개 릴리스」(원문 go-mcp-server #ff610c25). 공통 규칙은 go-mcp-server 작업 계획
`/Volumes/Develop/workspace/devtools/go-mcp-server/docs/tasks/20261104-public-release.md`(커밋 c0e01698, 브랜치 feat/kafka-mcp-profile — 체크아웃에 없으면 `git show c0e01698:docs/tasks/20261104-public-release.md`) 「결정」1~8이다. 여기는 이 저장소에서만 참인 것만 적는다.

요구(사람 11-04, 그대로): "액션스로 자동으로 릴리즈로 올라가게 할거지?" · "mcp cli 도 난독화해야한다." · "자동화하거나 너가해야지 내가 어째매번하냐"

## 지금 (2026-11-04 조사)

- `.github/workflows/ci.yml` 하나: `build`(모든 push·PR, vet·test·build) + `release`(태그 `v*` push 때 `go build -ldflags="-s -w"` 4개 → `gh release create --generate-notes`). 비공개 SDK는 `SDK_GITHUB_TOKEN` + `GOPRIVATE=github.com/hive-ao/*`.
- 자산 4개: `sonar-cli-darwin-arm64` · `sonar-cli-darwin-amd64` · `sonar-cli-linux-arm64` · `sonar-cli-linux-amd64`. 진입점 `./cmd/`.
- 최신 태그 `v0.1.1` = `origin/main` HEAD `7ad9d0a`. `go.mod` `go 1.25.0`.
- 변수 `PUBLIC_RELEASE_REPO`는 들어가 있고, 시크릿 `HIVE_RELEASES_TOKEN`은 사람이 넣었다(첫 실행으로 확인).
- 출력 구조체: `cliutil` 봉투(`successEnvelope`·`Meta`·`errorEnvelope`)와 `project`·`coverage` 결과는 `json` 태그가 있다. `rule`·`qualitygate`·`issue`·`measure` 결과는 SDK 타입을 **포인터로 임베드**한 것(`*sonarqube.Rule` 등) — JSON 이름은 SDK `pkg/sonarqube@v0.1.0` 구조체 태그가 정한다.

## 결정 (계획자 판단)

1. go-mcp-server #1dbb54b3 커밋의 `release.yml`·`scripts/release/check-strings.sh`를 **CLI 하나짜리로 줄여** 옮긴다. 다른 점만:
   - 공개 태그 접두어 `sonar-cli` → `sonar-cli/vX.Y.Z`, `--latest=false`. 자산 이름은 위 4개 그대로.
   - 릴리스 대상 경로: `cmd/**` · `internal/**` · `go.mod` · `go.sum`. 그 밖(`docs/**`·`*.md`·`changelog/**`·`.github/**`·`scripts/release/**`·`build.sh`·`config.yaml.example`)만 바뀌면 notice 후 종료.
   - 비공개 SDK 인증 스텝(`SDK_GITHUB_TOKEN` insteadOf)과 `GOPRIVATE`를 release.yml에도 둔다 — garble 빌드도 SDK를 받는다.
2. `ci.yml`의 `release` 잡과 `tags: ["v*"]` 트리거를 지운다. `build` 잡은 그대로.
3. 계약 대조(공통 결정 8의 CLI 쪽): 네트워크 없이 `--agent` JSON을 내는 명령을 일반·garble linux-amd64 빌드본으로 돌려 stdout과 종료 코드를 `diff`한다. 후보 — 빈 설정 경로(`--config <없는 파일>`)에서 `--agent --url https://sonarcloud.io --type cloud project list`(organization 없음 → `invalid_argument`, 종료 3). 고르는 것은 작업자 판단, 스크립트는 `scripts/release/` 아래 하나로 둔다(워크플로에 인라인하지 않는다).
4. 임베드한 SDK 타입의 필드에 `json` 태그가 빠진 것이 있는지 SDK v0.1.0 소스로 확인한다. 빠진 것이 있으면 이 저장소에서 고치지 않고(SDK 저장소 몫) 완료 메모에 필드 목록을 적는다 — 계획자가 SDK 쪽 할일로 넘긴다.

## 소유 파일

`.github/workflows/release.yml`(새) · `.github/workflows/ci.yml` · `scripts/release/check-strings.sh`(새) · `scripts/release/` 아래 JSON 대조 스크립트(새) · `CHANGELOG.md` · `changelog/20261104.md`(새)

## 완료 기준

- 로컬: `check-strings.sh`가 내장 키 패턴 하나를 심은 가짜 파일에서 실패하고 정상 빌드본에서 통과한다.
- 로컬: garble v0.16.0(Go 1.26.x)로 linux-amd64를 빌드해 대조 스크립트가 일반 빌드본과 같은 출력으로 통과한다. 완료 메모에 garble 빌드 시간.
- `go vet ./... && go test ./...` 통과, actionlint(있으면)로 워크플로 문법.
- 브랜치 `ci/public-release`에 커밋 `ci: …` 후 push. 머지(PR)·첫 실제 실행은 계획자가 잇는다.

## 범위 밖

- 사람 — main 머지(PR). 첫 실제 실행 run id 확인과 `RELEASE_DENY_PATTERNS` 값 넣기는 계획자.
- 하이브 쪽 설치(#cf80cef5)·hive-node-packages(#1920e992).

## 진행 상태

- [ ] #747403aa 작업자 — release.yml·ci.yml·점검 스크립트 (선행 go-mcp-server #1dbb54b3)
- [ ] 계획자 — 머지 뒤 첫 실행 확인, go-mcp-server 계획자에 스레드 알림
