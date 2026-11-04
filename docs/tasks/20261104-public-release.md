# 공개 릴리스 — main 머지 때 자동 태그 + garble 빌드본을 hive-ao/hive-releases에 `ga4-cli/vX.Y.Z`로

묶음 「MCP 공개 릴리스」(원문 #ff610c25)의 go-ga4-cli 몫. **공통 규칙은 묶음 계획을 따른다** — 이 문서는 이 저장소에서 다른 것만 적는다.

- 묶음 계획(읽기만): `/Volumes/Develop/workspace/devtools/go-mcp-server/docs/tasks/20261104-public-release.md` (go-mcp-server 커밋 c0e01698) — 「결정」1~10.
- 본뜰 것: go-mcp-server 할일 #1dbb54b3이 만든 `.github/workflows/release.yml`·`scripts/release/check-strings.sh`(그 할일 완료 커밋). MCP 13개를 CLI 하나로 줄인다.

요구(사람 11-04, 원문 그대로): "액션스로 자동으로 릴리즈로 올라가게 할거지?" · "mcp cli 도 난독화해야한다." · "자동화하거나 너가해야지 내가 어째매번하냐"

## 조사 (2026-11-04)

- 지금 `.github/workflows/ci.yml`: `build`(모든 push·PR, `go vet`·`go test`·`go build`) + `release`(태그 `v*`, `go build -ldflags="-s -w" ./cmd/`, darwin·linux × arm64·amd64, `gh release create --generate-notes`). 비공개 모듈 인증 `SDK_GITHUB_TOKEN`, `GOPRIVATE: github.com/hive-ao/*`, `go-version-file: go.mod`(go 1.25.0). 묶음 계획의 원형과 같다.
- 자산 이름: `ga4-cli-darwin-arm64` · `ga4-cli-darwin-amd64` · `ga4-cli-linux-arm64` · `ga4-cli-linux-amd64` — 그대로 쓴다.
- 최신 태그 `v0.2.0`이 `origin/main` HEAD(e918d98)에 있다 → 워크플로 머지 뒤 첫 `workflow_dispatch`는 「HEAD에 태그가 이미 있음」 갈래(그 태그로 빌드·업로드만, 비공개 Release는 이미 있음 → 공개 `ga4-cli/v0.2.0`만 새로 생김)로 돈다. 단 워크플로 머지 커밋 자체가 HEAD가 되면 태그가 HEAD에 없다 — 그때는 「릴리스 대상 변경 없음」으로 끝나야 정상이고, dispatch는 경로 필터를 건너뛰어 `v0.2.1`을 단다(묶음 결정 3). 어느 갈래로 갈지는 첫 실행 때 계획자가 본다.
- `go.work`(`use .` + `replace …/pkg/ga4 v0.0.0 => ../go-integrations-sdk/pkg/ga4`)가 추적된다. go.mod는 `pkg/ga4 v0.1.0`을 요구하므로 replace는 걸리지 않고 지금 CI도 그대로 돈다 — 손대지 않는다.
- 네트워크 없이 JSON을 내는 경로(계약 대조 후보): `config profile list --agent`(`internal/cli/config/config.go` `profileRow`), 설정·자격증명이 없을 때의 오류 봉투(`internal/cli/cliutil/error.go` `errorEnvelope`). 성공 봉투는 `internal/cli/cliutil/agent.go`.
- 🔴 garble은 의존 모듈도 난독화한다 — `json` 태그 없는 필드는 이름이 바뀌어 **JSON 출력과 GA4 응답 디코드가 조용히 깨진다**. 확인 대상: `internal/**`의 출력 구조체 + SDK `go-integrations-sdk/pkg/ga4@v0.1.0`의 응답 디코드 구조체(옵션 구조체 `CredentialsFile`·`HTTPClient`·`Endpoint`, 필터 `Dimension`·`Op`·`Value`, 오류 `StatusCode`·`Message`는 태그가 없지만 직렬화되지 않으면 무관).

## 결정 (계획자 판단)

1. 묶음 결정 1~8을 그대로 따른다. 공개 태그 접두어 `ga4-cli`(→ `ga4-cli/vX.Y.Z`), `--latest=false`, 자산 이름 그대로. 변수 `PUBLIC_RELEASE_REPO`는 이미 있고 시크릿 `HIVE_RELEASES_TOKEN`은 사람이 넣었다.
2. 빌드 대상은 `./cmd/` 하나(바이너리 `ga4-cli`).
3. 릴리스 대상 경로: `cmd/**` · `internal/**` · `go.mod` · `go.sum` · `go.work*`. 그 밖(`docs/**`·`*.md`·`changelog/**`·`.github/**`·`scripts/release/**`·`build.sh`·`config.yaml.example`)만 바뀌면 notice 후 종료.
4. 계약 대조: 일반·garble linux-amd64 빌드본으로 위 「네트워크 없이 JSON을 내는 경로」를 빈 `HOME`(필요하면 `config.yaml.example`을 넣은 임시 `HOME`)에서 돌려 `diff`. 명령 고르기·스크립트 이름은 작업자 판단. SDK 응답 구조체에 태그 없는 디코드 필드가 있으면 이 저장소에서 고칠 수 없으니 고치지 말고 완료 메모에 적는다(계획자가 SDK 계획자에게 넘긴다). `internal/**`에 있으면 태그를 단다.
5. `ci.yml`의 `release` 잡과 `tags: ["v*"]` 트리거는 지운다. `build` 잡은 그대로.

## 소유 파일

`.github/workflows/release.yml`(새) · `.github/workflows/ci.yml` · `scripts/release/check-strings.sh`(새, go-mcp-server 것 복사) · `scripts/release/` 아래 JSON 대조 스크립트(새) · `internal/**`(json 태그 보강이 필요할 때만) · `CHANGELOG.md` · `changelog/20261104.md`

## 완료 기준

작업자 몫(로컬에서 되는 것까지):
- `check-strings.sh`가 내장 패턴 하나를 심은 가짜 파일에서 실패하고, 실제 garble 빌드본 4개에서 통과한다.
- JSON 대조 스크립트가 로컬 일반·garble 빌드본에서 통과한다.
- `go vet ./...`·`go test ./...` 통과, actionlint(있으면) 통과.
- 브랜치 `ci/public-release` push. 머지(PR)는 하지 않는다. 완료 메모에 로컬 garble 빌드 시간.

계획자 몫(머지 뒤): 첫 실제 실행 run id로 비공개 `vX.Y.Z`·공개 `ga4-cli/vX.Y.Z`(Latest 아님) 확인 · 문서만 바뀐 머지가 notice로 끝나는지 확인 · go-mcp-server 계획자(#ff610c25)에 todo thread로 알림.

## 진행 상태

- [x] 작업자 할일 #2f358e72 — release.yml·check-strings·JSON 대조·ci.yml 정리 (fabe75b). SDK·internal 출력 구조체 json 태그 전부 있음.
- [ ] #1148f386 — check-strings.sh fail-open(`grep -m3` + pipefail → SIGPIPE로 통과)·걸린 값 로그 노출 수정. go-mcp-server 고친 본(origin/main 7ae981e)과 같은 형태로, 같은 브랜치에서.
- [ ] 머지 → 첫 실행 확인(계획자) — #1148f386 뒤에.

참고(11-04, go-mcp-server 계획자): 원본 go-mcp-server 첫 `workflow_dispatch` run 41684009867 성공 → `v0.10.1`·hive-releases `mcp/v0.10.1`. `HIVE_RELEASES_TOKEN`·`SDK_GITHUB_TOKEN` 동작 확인. 같은 형태로 먼저 끝난 CLI: `github-cli/v0.5.1`·`kafka-cli/v0.2.1`·`slack-cli/v0.2.1`. Latest 여부·잡 시간은 그쪽도 미확인 — 첫 실행 때 `github-cli`로 본다.
