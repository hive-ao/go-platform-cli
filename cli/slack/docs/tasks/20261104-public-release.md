# slack-cli 공개 릴리스 — main 머지 때 자동 태그 + garble 빌드본을 hive-ao/hive-releases에

묶음 「MCP 공개 릴리스」(5a18883d)의 go-slack-cli 몫. 공통 규칙은 go-mcp-server 작업 계획
`/Volumes/Develop/workspace/devtools/go-mcp-server/docs/tasks/20261104-public-release.md`(커밋 c0e0169) 「결정」1~10이 정본이고, 이 문서는 이 저장소의 차이만 적는다.

요구(사람 11-04, 원문 #ff610c25): "액션스로 자동으로 릴리즈로 올라가게 할거지?" · "mcp cli 도 난독화해야한다." · "자동화하거나 너가해야지 내가 어째매번하냐"
사전 결정(사람 11-04, 원문 #ff610c25): 승인.
선행: go-mcp-server #1dbb54b3 — 그 커밋의 `release.yml`·`scripts/release/check-strings.sh`를 본떠 CLI 하나짜리로 줄인다.

## 조사 (2026-11-04)

- 지금 릴리스: `.github/workflows/ci.yml` 하나. `build`(모든 브랜치 push·PR, `go vet`·`go test`·`go build`) + `release`(태그 `v*` push 때 darwin·linux × arm64·amd64, linux만 `CGO_ENABLED=0`, `-ldflags="-s -w"`, `gh release create --generate-notes`). 트리거에 `tags: ["v*"]`.
- 자산 이름: `slack-cli-darwin-arm64` · `slack-cli-darwin-amd64` · `slack-cli-linux-arm64` · `slack-cli-linux-amd64`. 진입점 `./cmd/`. 최신 태그 `v0.2.0`.
- 비공개 모듈: `github.com/hive-ao/go-integrations-sdk/pkg/slack`. CI는 `GOPRIVATE: github.com/hive-ao/*` + `SDK_GITHUB_TOKEN` insteadOf로 받는다(`go.work`는 `.gitignore`라 CI에 없다). release.yml도 같은 인증 단계가 필요하다.
- `go.mod` `go 1.25.0` — garble v0.16.0용 `1.26.x`가 더 높으므로 문제없다.
- 네트워크 없이 JSON이 나오는 명령: `config profile list --json`(임시 `HOME`에 `~/.slack-cli/config.yaml`을 두면 Slack 호출 없이 돈다), `--agent` 모드의 오류 봉투(`{"status":"error","error":{code,message}}`, 예: 토큰 없이 조회 명령). 출력 구조체(`cliutil` 봉투·`Meta`·`config` 프로필 항목)는 전부 `json` 태그가 있다 — 출력이 SDK 타입을 그대로 내는 명령은 네트워크가 필요해 대조 대상이 아니다.
- 🔴 `xoxb-...` 문자열이 플래그 도움말·프롬프트(`internal/cli/config/init.go`)와 SDK `client.go`에 있다. 공통 내장 패턴 `xox[abprs]-`는 일반 빌드에서 이것에 걸린다. 점검 대상은 garble(`-literals`) 빌드본이라 대개 가려지지만 보장은 없다.

## 결정 (계획자 판단)

1. 공통 결정 1~8을 그대로 따른다. 접두어 `slack-cli` → 공개 태그 `slack-cli/vX.Y.Z`, 자산 이름 지금 그대로, `--latest=false`. 변수 `PUBLIC_RELEASE_REPO`는 이미 있고 시크릿 `HIVE_RELEASES_TOKEN`은 사람이 넣었다.
2. 릴리스 대상 경로: `cmd/**`·`internal/**`·`go.mod`·`go.sum`. 그 밖(`docs/**`·`*.md`·`changelog/**`·`.github/**`·`scripts/**`·`build.sh`·`config.yaml.example`)만 바뀌면 notice 후 종료.
3. ci.yml: `release` 잡과 `tags: ["v*"]`를 지운다. `build` 잡은 그대로.
4. 비공개 모듈 인증 단계(`SDK_GITHUB_TOKEN` insteadOf)를 release.yml 잡에도 넣는다. garble이 비공개 SDK까지 난독화하는지는 기본값(`GOGARBLE` 미설정)을 따른다.
5. JSON 대조: linux-amd64 일반·garble 빌드본으로 ① `config profile list --json`(임시 HOME, 가짜 토큰이 아닌 프로필 이름만 든 설정) ② `--agent` 오류 봉투 하나를 돌려 `diff`. 스크립트는 `scripts/release/` 아래(이름은 작업자 판단), 워크플로 단계로 넣는다.
6. `xox` 패턴: garble 빌드본이 `xoxb-...` 자리표시자에 걸리면 내장 패턴을 실제 토큰 꼴(예: `xox[abprs]-[0-9]+-`)로 좁힌다 — 자리표시자를 지우지 않는다. 좁혔으면 완료 메모와 go-mcp-server 계획자 스레드(#ff610c25)에 알린다(다른 CLI 12개도 같은 스크립트를 쓴다).

## 소유 파일

`.github/workflows/release.yml`(새) · `.github/workflows/ci.yml` · `scripts/release/check-strings.sh`(새) · `scripts/release/` JSON 대조 스크립트(새) · `CHANGELOG.md` · `changelog/20261104.md`

## 완료 기준

- 로컬: `check-strings.sh`가 내장 패턴 하나를 심은 가짜 파일에서 실패하고, 로컬 garble 빌드본 4개에서는 통과한다.
- 로컬: JSON 대조 스크립트가 일반·garble linux-amd64(또는 로컬 아키텍처) 빌드본에서 통과한다.
- `go vet ./...`·`go test ./...` 통과, actionlint(있으면) 통과.
- 브랜치 `ci/public-release` push. 머지(PR)는 하지 않는다.
- 완료 메모에 로컬 garble 빌드 시간, `xox` 패턴을 좁혔는지.

## 계획자 몫 (작업자 할일 아님)

- 머지 뒤 첫 실제 실행의 run id·잡 시간 확인 → `slack-cli/vX.Y.Z` Release가 Latest가 아닌지 확인.
- 문서만 바뀐 머지에서 notice로 끝나는지 확인.
- 끝나면 go-mcp-server 계획자에게 `todo thread`로 알린다.

## 진행 상태

- [x] release.yml·ci.yml·점검 스크립트 (작업자, 8f5e39c — 태그는 빌드·점검 통과 뒤에 단다, xox 패턴 그대로)
- [x] 머지·첫 실행 확인 (계획자) — PR #5 머지 055ccf3. push 실행 41683815188은 v0.2.0 이후 코드 변경 없음 notice로 종료(문서만 머지 기준 확인). workflow_dispatch 실행 41684308965 success, 잡 약 9분 — v0.2.1 · 비공개 Release · hive-releases slack-cli/v0.2.1
