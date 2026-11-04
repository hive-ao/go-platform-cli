# 공개 릴리스 — main 머지 때 자동 태그 + garble 빌드본을 hive-ao/hive-releases에 `gitlab-cli/vX.Y.Z`로

할일: #49ea6c83 (원문 #ff610c25, 묶음 「MCP 공개 릴리스」, 선행 go-mcp-server #1dbb54b3)
공통 계획(읽기만): `/Volumes/Develop/workspace/devtools/go-mcp-server/docs/tasks/20261104-public-release.md` — 「결정」1~8이 공통 규칙이다. 이 문서는 이 저장소에만 해당하는 차이만 적는다.

요구(사람 11-04, 원문 그대로):
- "액션스로 자동으로 릴리즈로 올라가게 할거지?"
- "mcp cli 도 난독화해야한다."
- "자동화하거나 너가해야지 내가 어째매번하냐"

## 조사 (2026-11-04)

- `.github/workflows/ci.yml` 하나에 잡이 둘이다. `build`는 모든 push·PR에서 vet·test·build를 돌린다. `release`는 태그 `v*` push 때 `./cmd/`를 darwin·linux × arm64·amd64로 `-ldflags="-s -w"` 빌드하고, `gh release create --generate-notes`로 올린다.
- 자산 이름은 `gitlab-cli-<os>-<arch>` 4개다. 최신 태그는 v0.9.0(e794cc8)이다.
- 비공개 모듈은 `SDK_GITHUB_TOKEN`으로 `github.com/hive-ao/*`를 받는다(`GOPRIVATE`). `go.mod`의 go 버전은 `1.25.0`이다(garble 잡은 `1.26.x`를 쓴다).
- 네트워크 없이 JSON을 내는 명령으로 `config profile list`(`internal/cli/config/config.go`)가 있다. 가짜 설정 파일을 주고 `--agent`로 돌리면 된다.
- `build.sh`는 로컬 설치용이라 이번 범위가 아니다.
- 변수 `PUBLIC_RELEASE_REPO`는 이미 있고, 시크릿 `HIVE_RELEASES_TOKEN`은 사람이 넣었다. 들어갔는지는 첫 실행으로 확인한다.

## 결정 (계획자 판단)

1. 공통 결정 1~8을 그대로 따른다. go-mcp-server #1dbb54b3가 커밋한 `release.yml`·`scripts/release/check-strings.sh`를 본떠 CLI 하나짜리로 줄인다. 먼저 그 커밋을 읽는다(`git -C /Volumes/Develop/workspace/devtools/go-mcp-server log --oneline -- .github/workflows/release.yml`).
2. 공개 태그 접두어는 `gitlab-cli`이고 태그는 `gitlab-cli/vX.Y.Z`다. 자산 이름은 지금 그대로 두고 `--latest=false`로 올린다.
3. 빌드 대상은 `./cmd/` 하나다. 릴리스 대상 경로는 `cmd/**`·`internal/**`·`go.mod`·`go.sum`이고, 그 밖(`docs/**`·`*.md`·`changelog/**`·`.github/**`·`scripts/release/**`·`skills/**`·`build.sh`)만 바뀌었으면 notice를 내고 끝낸다.
4. `ci.yml`의 `release` 잡과 `tags: ["v*"]` 트리거를 지운다. `build` 잡은 그대로 둔다.
5. 계약 대조는 linux-amd64 일반 빌드본과 garble 빌드본으로 같은 가짜 설정의 `config profile list --agent`(필요하면 `--json`)를 돌려 `diff`한다. 이 대조는 워크플로 단계로 넣는다. 출력 구조체 중 `json` 태그 없는 필드가 있으면 태그를 단다. 출력이 다르면 실패다.
6. 브랜치는 `ci/public-release`다. 계획자가 이 문서와 함께 이미 만들어 두었다(origin/main + 문서 커밋).

## 소유 파일

- `.github/workflows/release.yml` (새로 만든다)
- `.github/workflows/ci.yml` (release 잡·태그 트리거를 지운다)
- `scripts/release/check-strings.sh` (새로 만든다)
- `scripts/release/` 아래 JSON 대조 스크립트 (새로 만든다, 이름은 작업자가 정한다)
- 출력 구조체에 `json` 태그를 달 때만 그 `internal/**` 파일
- `CHANGELOG.md`·`changelog/20261104.md`

## 완료 기준

- `check-strings.sh`가 내장 패턴 하나를 심은 가짜 파일에서 실패하고, 깨끗한 파일에서 통과한다(로컬).
- 로컬에서 일반 빌드본과 garble v0.16.0 빌드본의 JSON 대조가 통과한다. 완료 메모에 로컬 garble 빌드 시간을 적는다.
- `go vet`·`go test`가 통과하고, actionlint가 있으면 워크플로 문법도 통과한다.
- `ci/public-release`를 origin에 push한다. PR·머지는 하지 않는다.
- 끝나면 #ff610c25 쪽(go-mcp-server 계획자)에 `todo thread`로 알린다.

## 계획자 몫

- [x] PR #11 → 머지 ee45d6a(2026-11-04). 머지 push의 release run 41688721089는 설계대로 건너뜀(notice: v0.9.0 이후 cmd/·internal/·go.mod·go.sum 변경 없음, 약 10초)
- [x] 첫 실제 게시 — 사람 결정 #965b64ea(채택). check-strings 수정 머지 뒤 main에서 workflow_dispatch run 41735680423 success(2026-11-04). 태그 v0.9.1(f3e09eb), https://github.com/hive-ao/go-gitlab-cli/releases/tag/v0.9.1, https://github.com/hive-ao/hive-releases/releases/tag/gitlab-cli/v0.9.1. check-strings 단계 통과 → 시크릿 `HIVE_RELEASES_TOKEN`이 들어간 것도 확인됨
- [x] 결과를 go-mcp-server 계획자에게 알린다(#a7beb4f1 스레드)

## 결함 — check-strings.sh가 fail-open (2026-11-04)

- 출처: go-mcp-server 계획자(#a7beb4f1에서 같은 결함을 고치는 중)와 이 저장소 작업자가 각각 재현했다. 계획자도 코드를 읽어 확인했다.
- 원인: 28행 `hit="$(strings -a "$f" | grep -E -m3 -- "$regex")"`. `set -o pipefail` 아래에서 `grep -m3`가 일찍 끝나면 `strings`가 SIGPIPE(141)로 끝나고, 파이프라인이 실패로 판정돼 `if`가 거짓이 된다. 출력이 큰 바이너리에서 키를 놓친다. 걸린 값을 `::error::` 로그에 그대로 찍는 것도 공개 로그에 비밀을 흘린다.
- 고칠 할일: #a7beb4f1(go-mcp-server 계획자가 이 경로에 등록, 사람 승인 요청 중). `grep -E -c`로 끝까지 읽어 건수만 보고, 걸린 값은 출력하지 않는다. 이 계획자가 쓴 #85b2a7ef는 중복이라 중단했다.
- [x] 해결 — #a7beb4f1 완료(a6d9651) → PR #12 CI 통과 → 머지 f3e09eb(2026-11-04, 사람 결정 #10c9a31a). 첫 workflow_dispatch는 이 머지 뒤에 돌렸다.
