# 공개 릴리스 — main 머지 때 자동 태그 + garble 빌드본을 hive-ao/hive-releases에 `quality-cli/vX.Y.Z`로

묶음 「MCP 공개 릴리스」(원문 go-mcp-server #ff610c25)의 이 저장소 몫. 할일 #6aada2cc.

요구(사람 11-04, 원문 그대로): "액션스로 자동으로 릴리즈로 올라가게 할거지?" · "mcp cli 도 난독화해야한다." · "자동화하거나 너가해야지 내가 어째매번하냐"
사전 결정(사람 11-04, 원문 #ff610c25): 승인.

## 공통 규칙 (go-mcp-server 작업 계획 「결정」1~8 요약)

원본: go-mcp-server `docs/tasks/20261104-public-release.md` — 그 저장소의 커밋 `086abd5`(브랜치 `feat/kafka-mcp-profile`)에만 있다. 읽으려면 `git -C /Volumes/Develop/workspace/devtools/go-mcp-server show 086abd5:docs/tasks/20261104-public-release.md`.

1. 새 `.github/workflows/release.yml` 한 파일 — `on: push: branches: [main]` + `workflow_dispatch`, `concurrency: { group: release, cancel-in-progress: false }`, `permissions: contents: write`. 한 잡에서 「버전 계산 → 태그 push(`GITHUB_TOKEN`) → 일반 빌드·비공개 Release → garble 빌드 → 문자열 점검 → JSON 대조 → 공개 Release」.
2. `ci.yml`의 `release` 잡과 `tags: ["v*"]` 트리거를 지운다. `build` 잡은 그대로.
3. 버전: `git describe --tags --abbrev=0 --match 'v[0-9]*'`(지금 `v0.1.2`)부터 HEAD까지. 릴리스 대상 변경이 없으면 notice 후 종료(스텝에서 계산). `--no-merges` 제목에 `feat`(`feat:`·`feat(…):`·`feat!:`)가 있으면 minor, 아니면 patch. `workflow_dispatch`: HEAD에 `v*` 태그가 있으면 그 태그로 빌드·업로드만 다시(`gh release upload --clobber`), 없으면 경로 필터 없이 규칙대로 태그.
4. 비공개 Release는 지금처럼 일반 빌드(`go build -ldflags="-s -w"`), 자산 이름 그대로, `--generate-notes`.
5. 공개 Release: `gh release create quality-cli/vX.Y.Z … --repo "$PUBLIC_RELEASE_REPO" --target main --latest=false --notes "go-quality-cli vX.Y.Z"`. 버전에 `-`가 있으면 `--prerelease`. 변수 `PUBLIC_RELEASE_REPO`가 없으면 notice 후 건너뜀, 있는데 시크릿 `HIVE_RELEASES_TOKEN`이 없으면 실패.
6. garble: 상단 `env: GARBLE_VERSION: v0.16.0`, `go install mvdan.cc/garble@$GARBLE_VERSION`, setup-go `go-version: '1.26.x'`(잡 전체), `CGO_ENABLED=0 garble -literals build -trimpath -ldflags "-s -w"`.
7. 문자열 점검 `scripts/release/check-strings.sh <파일…>` — garble 빌드본 전부, 걸리면 잡 실패(공개·비공개 모두 안 올림). 내장 패턴 `AKIA[0-9A-Z]{16}` · `-----BEGIN [A-Z ]*PRIVATE KEY-----` · `gh[pousr]_[A-Za-z0-9]{36}` · `github_pat_` · `glpat-` · `xox[abprs]-` + 저장소 변수 `RELEASE_DENY_PATTERNS`(ERE, 선택). 사내 주소는 코드에 적지 않는다.
8. 계약 대조: 네트워크 없이 JSON을 내는 명령을 일반·garble 빌드본(linux-amd64)으로 돌려 `diff`.

## 이 저장소 (조사 2026-11-04)

- `ci.yml`: `build`(vet·test·build) + `release`(태그 `v*`, darwin·linux × arm64·amd64, 자산 `quality-cli-<os>-<arch>`, `./cmd/`). 비공개 모듈 `github.com/hive-ao/go-integrations-sdk/pkg/coverage v0.1.0`을 `SDK_GITHUB_TOKEN`으로 받는다. `go.work`는 `.gitignore` — CI는 go.mod만 본다.
- 태그 `v0.1.0`~`v0.1.2`. `develop` 브랜치 없음 — 작업 브랜치에서 PR로 `main`에 머지해 왔다(PR #1).
- 네트워크를 안 쓰는 CLI다(로컬 보고서만 읽는다). JSON 출력은 `--agent`/`--json`(`internal/cli/cliutil/agent.go`), 출력 구조체 대부분은 SDK `pkg/coverage`(`Summary`·`FileSummary`·`ChangesResult` 등)에 있다.
- 시크릿 `HIVE_RELEASES_TOKEN`·변수 `PUBLIC_RELEASE_REPO`는 이미 들어가 있다(넣은 쪽 기록 — 실제는 첫 실행이 확인).

## 결정 (계획자 판단)

- 공개 태그 접두어 `quality-cli`, 자산 이름 지금 그대로 4개.
- 릴리스 대상 경로: `cmd/**` · `internal/**` · `go.mod` · `go.sum`. 그 밖(`docs/**`·`*.md`·`changelog/**`·`.github/**`·`scripts/release/**`·`build.sh`)만 바뀌었으면 notice 후 종료.
- JSON 대조 명령: 저장소에 넣는 작은 고정 보고서(`scripts/release/testdata/` 아래, 형식은 작업자가 고른다)로 `quality-cli --agent coverage summary --report <고정 보고서>`를 돌리고, 없는 보고서 경로로 오류 봉투(`not_found`)도 함께 돌린다. `coverage uncovered`는 git 상태에 기대므로 넣지 않는다. 대조 스크립트 이름·형태는 작업자 판단(go-mcp-server #1dbb54b3 것을 본뜬다).
- json 태그 점검: 이 저장소 출력 타입에 태그 없는 필드가 있으면 태그를 단다. SDK 타입에 있으면 SDK는 고치지 않고(범위 밖) 완료 메모에 적는다 — JSON 대조가 통과하면 막지 않는다.
- 작업 브랜치 `ci/public-release`(origin/main에서, 이 문서 커밋이 첫 커밋).

## 소유 파일

`.github/workflows/release.yml`(새) · `.github/workflows/ci.yml` · `scripts/release/check-strings.sh`(새) · `scripts/release/` 대조 스크립트·`testdata/`(새) · 출력 타입에 json 태그가 필요하면 `internal/cli/**` · `CHANGELOG.md` · `changelog/20261104.md`.

## 완료 기준

- 로컬: 내장 패턴 하나를 심은 가짜 바이너리에서 `check-strings.sh`가 실패하고 깨끗한 빌드본에서 통과한다.
- 로컬: 일반·garble 빌드본(가능한 플랫폼)의 JSON 대조가 같다. `go vet`·`go test ./...` 통과.
- release.yml을 `actionlint`가 있으면 돌린다(없으면 생략하고 메모에 적는다).
- 커밋 → `ci/public-release` push. 머지·첫 실제 실행은 계획자가 잇는다.
- 끝나면 `hivectl todo thread ff610c25 "<커밋·브랜치·특이사항>"`로 go-mcp-server 계획자에게 알린다.

## 계획자 몫 (작업자 할일 아님)

- PR 머지 결정 → 첫 실제 실행 run id·잡 시간 확인 → go-mcp-server 작업 계획 「진행 상태」에 알림.
- `RELEASE_DENY_PATTERNS`는 묶음 계획자(go-mcp-server)가 넣는다.

## 진행 상태

- [x] #6aada2cc 워크플로·스크립트 — 6df9e42 (release.yml · check-strings.sh · json-diff.sh, actionlint 미설치로 생략)
- [x] PR #2 머지 — 090e8b7, push 실행 release 41688193565 success(대상 변경 없음 → notice)
- [x] 첫 실제 릴리스 — workflow_dispatch 실행 41734972748 success(2026-11-04). 태그 `v0.1.3`(090e8b7) · hive-releases 태그 `quality-cli/v0.1.3` 생성 확인. main이 보호 브랜치라 하이브 run-request(흐름 노드 8cd4a2c1)는 거절되고, 사람이 `github-cli workflow run release.yml --repo hive-ao/go-quality-cli --ref main`으로 열었다 — 다음 수동 릴리스도 같은 경로다
