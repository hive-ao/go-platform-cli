# main 머지 때 자동 태그 + garble 빌드본을 hive-ao/hive-releases에 `git-cli/vX.Y.Z`로

공통 규칙: go-mcp-server 작업 계획 `docs/tasks/20261104-public-release.md`(커밋 c0e01698, `/Volumes/Develop/workspace/devtools/go-mcp-server`) 「결정」1~10. 이 문서는 go-git-cli에만 해당하는 값과 차이만 적는다.

요구(사람 11-04, 원문 #ff610c25): "액션스로 자동으로 릴리즈로 올라가게 할거지?" · "mcp cli 도 난독화해야한다." · "자동화하거나 너가해야지 내가 어째매번하냐"
사전 결정(사람 11-04): 승인. 묶음 「MCP 공개 릴리스」, 선행 go-mcp-server #1dbb54b3.

## 조사 (2026-11-04)

- 지금 릴리스: `.github/workflows/ci.yml`의 `build`(모든 push) + `release`(태그 `v*` push, darwin·linux × arm64·amd64 일반 빌드, 자산 `git-cli-<os>-<arch>` 4개, `gh release create --generate-notes`).
- 최신 태그 `v0.1.2` = origin/main HEAD(ef737d1). go.mod `go 1.26.2` — garble v0.16.0 요구(Go 1.26 이상)를 이미 맞는다.
- 빌드 진입점 `./cmd/` 하나. 소스 `cmd/`·`internal/`, 비공개 모듈 의존 없음(`SDK_GITHUB_TOKEN` 불필요).
- JSON 출력 구조체: `runner.RepoResult`·`runner.CloneResult`·`cliutil` 봉투들. `config`·`registry`의 yaml 구조체는 출력이 아니다.
- `fix/git-file-target`(서브모듈 `.git` 파일 인정, push됨)은 아직 main에 없다 — 이 작업과 파일이 겹치지 않는다.

## 결정 (계획자 판단 — 공통 규칙에 대한 이 저장소 값)

1. 브랜치 `ci/public-release`(origin/main에서 분기, 이 계획 커밋이 첫 커밋). 머지는 계획자가 잇는다.
2. 공개 태그 접두어 `git-cli` → `git-cli/vX.Y.Z`. 자산 이름 지금 그대로(`git-cli-darwin-arm64`·`-darwin-amd64`·`-linux-arm64`·`-linux-amd64`).
3. 릴리스 대상 경로: `cmd/**`·`internal/**`·`go.mod`·`go.sum`. 그 밖(`docs/**`·`*.md`·`changelog/**`·`skills/**`·`.github/**`·`scripts/**`·`build.sh`·`config-fe.yaml`)만 바뀌었으면 notice 후 종료.
4. 첫 실행: 워크플로만 머지되면 3번에 걸려 끝나고, HEAD에 `v0.1.2`가 있으므로 `workflow_dispatch`가 v0.1.2로 빌드·업로드만 다시 해 공개 `git-cli/v0.1.2`가 생긴다(공통 3번 규칙 그대로).
5. CLI 계약 대조(공통 8번): 네트워크 없이 같은 입력에 같은 JSON이 나오는 명령으로 일반·garble 빌드본(linux-amd64)을 돌려 `diff`. 후보 — 임시 `git init` 저장소에 `--agent --path <그 경로> status --porcelain`(성공 봉투), 없는 경로에 `--agent --path <없는 경로> status`(오류 봉투). 무엇을 쓸지는 작업자가 코드에서 정한다. 출력 구조체에 `json` 태그 없는 필드가 있으면 태그를 단다.
6. `build.sh`(로컬 설치)는 바꾸지 않는다 — 일반 빌드 그대로.

## 범위 (소유 파일)

`.github/workflows/release.yml`(새) · `.github/workflows/ci.yml`(release 잡·`tags` 트리거 삭제, `build` 그대로) · `scripts/release/check-strings.sh`(새, go-mcp-server 것을 그대로 가져온다) · `scripts/release/` 아래 JSON 대조 스크립트(새, 이름은 작업자) · `CHANGELOG.md` · `changelog/20261104.md`.

## 완료 기준

- 로컬: `check-strings.sh`가 내장 패턴 하나를 심은 가짜 파일에서 실패하고 깨끗한 빌드본에서 통과. 로컬 일반·garble 빌드본으로 5번 대조가 통과. `go vet ./...`·`go test ./...`. actionlint가 있으면 워크플로 문법.
- 브랜치 `ci/public-release` push. PR·머지·첫 실제 실행은 하지 않는다(계획자 몫).
- (머지 뒤, 계획자) 공통 「완료 기준」 — 첫 실제 실행의 run id, 공개 `git-cli/vX.Y.Z`가 Latest 아님, 잡 시간.

## 체크리스트

- [ ] release.yml · ci.yml 정리
- [ ] check-strings.sh · JSON 대조 스크립트
- [ ] 로컬 확인 · 변경 로그 · push
- [ ] (계획자) PR·머지·첫 실행 확인
