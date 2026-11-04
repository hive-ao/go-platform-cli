# 공개 릴리스 — main 머지 때 자동 태그 + garble 빌드본을 hive-ao/hive-releases에 `youtube-cli/vX.Y.Z`로

묶음 「MCP 공개 릴리스」(5a18883d)의 이 저장소 몫. 공통 규칙은 묶음 작업 계획
`/Volumes/Develop/workspace/devtools/go-mcp-server/docs/tasks/20261104-public-release.md` 「결정」1~10이다 — 여기는 그 위에 이 저장소의 차이만 적는다.

요구(사람 11-04, 원문 #ff610c25): "액션스로 자동으로 릴리즈로 올라가게 할거지?" · "mcp cli 도 난독화해야한다." · "자동화하거나 너가해야지 내가 어째매번하냐"
사전 결정(사람 11-04): 승인. 할일: #749c0ed0 (선행 go-mcp-server #1dbb54b3).

## 조사 (2026-11-04)

- `.github/workflows/ci.yml` 하나: `build`(모든 push·PR, `go vet`·`go test`·`go build`) + `release`(태그 `v*`, darwin·linux × arm64·amd64, `-ldflags="-s -w"`, linux만 `CGO_ENABLED=0`, `gh release create --generate-notes`). 비공개 모듈은 `SDK_GITHUB_TOKEN`의 `insteadOf`로 받는다. `GOPRIVATE: github.com/hive-ao/*`.
- 자산 4개: `youtube-cli-{darwin,linux}-{arm64,amd64}`, 진입점 `./cmd/`. 최신 태그 `v0.1.1`(= origin/main 14f7df4).
- `go.mod`는 `go 1.25.0`. `go.work`(로컬 SDK `replace`)가 커밋돼 있지만 CI `build`는 그대로 통과한다(run 38943635819) — 빌드 방식은 지금 ci.yml을 그대로 쓴다.
- 저장소 변수 `PUBLIC_RELEASE_REPO=hive-ao/hive-releases` 있음(github-cli로 확인). 시크릿 `HIVE_RELEASES_TOKEN`은 사람이 넣었다(첫 실행으로 확인).
- 네트워크 없이 JSON을 내는 명령: `auth status --agent`(클라이언트 파일·토큰 존재만 본다, `statusResult` 구조체). 설정이 없는 빈 `HOME`에서 돌리면 결과가 결정적이다.

## 결정 (계획자 판단)

1. 묶음 결정 1~8을 그대로 따른다. go-mcp-server #1dbb54b3 커밋의 `release.yml`·`scripts/release/check-strings.sh`를 본떠 CLI 하나짜리로 줄인다(MCP `tools/list` 대조 스크립트는 가져오지 않는다).
2. 공개 태그 접두어 `youtube-cli` → `youtube-cli/vX.Y.Z`, 자산 이름 지금 그대로, `--latest=false`.
3. 릴리스 대상 경로: `cmd/**`·`internal/**`·`go.mod`·`go.sum`·`go.work*`. 그 밖(문서·`changelog/**`·`.github/**`·`scripts/release/**`·`build.sh`·`config.yaml.example`)만 바뀌었으면 notice 후 종료.
4. 계약 대조: 빈 `HOME`(임시 디렉터리)에서 linux-amd64 일반 빌드본과 garble 빌드본으로 `auth status --agent`를 돌려 `diff`. 작업자가 코드를 보고 오프라인 JSON 명령을 더 고르면 더해도 된다. 출력 구조체(`internal/cli/**`의 결과 struct)에 `json` 태그 없는 내보낸 필드가 있으면 태그를 단다.
5. ci.yml의 `release` 잡과 `tags: ["v*"]` 트리거는 지운다. `build` 잡은 그대로.
6. 브랜치: `ci/public-release`(origin/main에서 땄다, 이 문서가 첫 커밋). 머지(PR)는 하지 않는다.

소유 파일: `.github/workflows/release.yml`(새) · `.github/workflows/ci.yml` · `scripts/release/check-strings.sh`(새) · `scripts/release/` 아래 JSON 대조 스크립트(새, 이름은 작업자 판단) · 결과 struct `json` 태그(필요할 때만) · `CHANGELOG.md` · `changelog/20261104.md`.

## 완료 기준

로컬(작업자):
- `check-strings.sh`가 내장 패턴 하나를 심은 가짜 파일에서 실패하고, 실제 garble 빌드본에서 통과한다.
- JSON 대조 스크립트가 로컬 일반·garble 빌드본(linux-amd64 또는 로컬 아키텍처)에서 통과한다.
- `go build ./... && go vet ./... && gofmt -l . && go test ./...` 통과, actionlint(있으면) 통과.
- 브랜치 push. 완료 메모에 로컬 garble 빌드 시간.

머지 뒤(계획자):
- main 머지에 사람 손 없이 `v0.2.0`(또는 patch) 태그·비공개 Release(자산 4개)·hive-releases `youtube-cli/vX.Y.Z`(garble, Latest 아님)가 생긴다 — run id로 확인.
- 문서만 바뀐 머지에서는 태그·빌드가 생기지 않는다.
- go-mcp-server 계획자에게 `todo thread ff610c25`로 결과를 알린다.

## 진행 상태

- [x] 작업자: release.yml·check-strings·JSON 대조·ci.yml 정리, 브랜치 push (#749c0ed0, 커밋 2b42b03 — 로컬 garble 빌드 darwin-arm64 1개 30초, actionlint 미설치로 생략)
- [ ] 계획자: PR 머지 허락 → 첫 실제 실행 확인 → 묶음 계획자에게 알림
  - 🔴 이 PR은 `.github/`·`scripts/`·문서만 바꿔 머지 push로는 notice 후 끝난다(릴리스 대상 변경 없음). 첫 실행은 머지 뒤 `workflow_dispatch`(run-request)로 연다 → HEAD에 태그가 없으니 `v0.1.2`(feat 없음 → patch)를 단다.
