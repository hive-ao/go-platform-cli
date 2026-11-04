# 공개 릴리스 — main 머지 때 자동 태그 + garble 빌드본을 hive-ao/hive-releases에

묶음 「MCP 공개 릴리스」(원문 go-mcp-server #ff610c25)의 go-grafana-cli 몫. 공통 규칙은 go-mcp-server 작업 계획
`/Volumes/Develop/workspace/devtools/go-mcp-server/docs/tasks/20261104-public-release.md`(커밋 c0e01698) 「결정」1~10이고, 이 문서는 이 저장소에서만 참인 것만 적는다.

요구(사람 11-04, 그대로): "액션스로 자동으로 릴리즈로 올라가게 할거지?" · "mcp cli 도 난독화해야한다." · "자동화하거나 너가해야지 내가 어째매번하냐"
사전 결정(사람 11-04, 원문 #ff610c25): 승인.

## 지금 (2026-11-04 조사)

- 릴리스는 `.github/workflows/ci.yml` 하나 — `build`(모든 push·PR, `go vet`·`go test`·`go build`) + `release`(태그 `v*` push 때 `go build -ldflags="-s -w" ./cmd/`, darwin·linux × arm64·amd64, `gh release create --generate-notes`).
- 자산 4개: `grafana-cli-darwin-arm64` · `grafana-cli-darwin-amd64` · `grafana-cli-linux-arm64` · `grafana-cli-linux-amd64`. linux는 `CGO_ENABLED=0`.
- 비공개 모듈 `github.com/hive-ao/go-integrations-sdk`를 `SDK_GITHUB_TOKEN`으로 받는다(`GOPRIVATE: github.com/hive-ao/*`). `go.work`는 gitignore라 CI는 `go.mod`만 본다.
- `go.mod`의 go는 1.25.0 — garble v0.16.0은 Go 1.26 이상이라 release.yml은 setup-go `1.26.x`로 고정한다(공통 결정 6).
- 최신 태그 `v0.2.0`. `v0.2.0..origin/main`은 `skills/grafana-cli/SKILL.md` 문서 커밋 하나뿐이다.
- 변수 `PUBLIC_RELEASE_REPO`(=hive-ao/hive-releases)는 들어 있고 시크릿 `HIVE_RELEASES_TOKEN`은 사람이 넣었다.
- `scripts/` 디렉터리는 없다.

## 결정 (계획자 판단)

1. 공통 결정 1~8을 그대로 따르되 형태는 선행 go-mcp-server #1dbb54b3 커밋의 `release.yml`·`scripts/release/check-strings.sh`를 본떠 CLI 하나짜리로 줄인다(MCP 13개 루프·tools/list 대조는 없다).
2. 공개 태그 접두어 `grafana-cli` → `grafana-cli/vX.Y.Z`. 자산 이름은 지금 그대로. `--latest=false`.
3. **릴리스 대상 경로**: `cmd/**` · `internal/**` · `go.mod` · `go.sum`. 그 밖(`docs/**`·`*.md`·`changelog/**`·`skills/**`·`.github/**`·`scripts/release/**`·`build.sh`·`config.yaml.example`)만 바뀌었으면 notice 후 종료.
   - `skills/**`는 SKILL 문서라 바이너리에 안 들어간다. `build.sh`는 로컬 설치 스크립트다.
4. **계약 대조(공통 결정 8, CLI 쪽)**: 네트워크 없이 JSON을 내는 명령을 일반·garble linux-amd64 빌드본으로 돌려 `diff`. 후보 — 임시 설정 파일을 준 `config profile list --agent`, 주소·토큰이 빈 설정으로 조회 명령을 돌린 「설정 필요」 오류 봉투(`internal/cli/cliutil/error.go`). 무엇을 쓸지는 작업자가 코드에서 고른다. `internal/cli/**`·`internal/output`의 출력 구조체에 `json` 태그 없는 필드가 있으면 태그를 단다(garble이 필드 이름을 바꿔도 출력이 같도록).
5. 대조 스크립트는 `scripts/release/` 아래 하나(이름은 작업자 판단) — 워크플로가 부르고 로컬에서도 돈다.
6. 첫 실제 실행: 머지 뒤 `workflow_dispatch`로 연다 — HEAD에 태그가 없으니 경로 필터를 건너뛰고 patch → `v0.2.1`(공통 결정 3).
7. 브랜치 `ci/public-release`(origin/main에서 땄다, 이 문서 커밋이 첫 커밋). 작업자는 이 브랜치에 이어 커밋하고 push한다. 머지(PR)는 하지 않는다.

## 소유 파일

`.github/workflows/release.yml`(새) · `.github/workflows/ci.yml`(release 잡·`tags` 트리거 삭제) · `scripts/release/check-strings.sh`(새) · `scripts/release/` 대조 스크립트(새) · 필요하면 `internal/**` 출력 구조체의 `json` 태그 · `CHANGELOG.md` · `changelog/20261104.md`

## 완료 기준

로컬에서:
- `check-strings.sh`가 내장 키 패턴 하나를 심은 가짜 파일에서 실패하고, 실제 garble 빌드본에서 통과한다.
- 대조 스크립트가 로컬 일반·garble 빌드본에서 통과한다.
- `go vet ./...`·`go test ./...` 통과, actionlint가 있으면 두 워크플로 통과.
- 완료 메모에 로컬 garble 빌드 시간.
- 커밋 → `ci/public-release` push.

머지 뒤(계획자가 잇는다): 첫 실행 run id로 `v0.2.1` 태그·비공개 Release·hive-releases `grafana-cli/v0.2.1`(Latest 아님) 확인, 잡 시간 기록.

## 계획자 몫

- 작업자 완료 뒤 PR·머지는 사람 결정으로 올린다 → 머지되면 `workflow_dispatch` 첫 실행.
- 결과를 go-mcp-server 계획자에게 원문 #ff610c25 스레드로 알린다.

## 진행 상태

- [ ] 구현 할일 #a9537981 (선행 go-mcp-server #1dbb54b3)
- [ ] 머지·첫 실행
