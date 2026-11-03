# 공개 릴리스 — main 머지 때 자동 태그 + garble 빌드본을 hive-releases에 `cloudflare-cli/vX.Y.Z`로

묶음 「MCP 공개 릴리스」(원문 go-mcp-server #ff610c25)의 이 저장소 몫. 묶음 공통 규칙은
`/Volumes/Develop/workspace/devtools/go-mcp-server` 커밋 `c0e01698`의 `docs/tasks/20261104-public-release.md`
「결정」1~10이다(`git -C /Volumes/Develop/workspace/devtools/go-mcp-server show c0e01698:docs/tasks/20261104-public-release.md`).
이 문서는 그것과 **다른 점만** 적는다.

요구(사람 11-04, 그대로): "액션스로 자동으로 릴리즈로 올라가게 할거지?" · "mcp cli 도 난독화해야한다." · "자동화하거나 너가해야지 내가 어째매번하냐"

## 지금 (2026-11-04 조사)

- `.github/workflows/ci.yml` 하나: `build`(모든 push·PR, `SDK_GITHUB_TOKEN`으로 비공개 모듈) + `release`(태그 `v*` push 때 `go build -ldflags="-s -w"` darwin·linux × arm64·amd64 → `gh release create --generate-notes`).
- 자산 4개: `cloudflare-cli-{darwin,linux}-{arm64,amd64}`. 진입점 `./cmd/`. 최신 태그 `v0.1.1`(main `c58f91f`).
- `go.mod`은 `go 1.25.0` — garble용 setup-go `1.26.x`가 더 높으므로 문제없다.
- `docs/`·`scripts/`는 없었다(이 문서가 첫 파일).
- 변수 `PUBLIC_RELEASE_REPO=hive-ao/hive-releases`는 있고 시크릿 `HIVE_RELEASES_TOKEN`은 사람이 넣었다.
- JSON 출력: `--agent`(항상 JSON) / `--json`. 성공 봉투 `internal/cli/cliutil/result.go`, 오류 봉투 `internal/cli/cliutil/error.go` — 둘 다 `json` 태그가 있다. 성공 `data`의 항목은 `go-integrations-sdk/pkg/cloudflare`의 구조체다(이 저장소 밖).

## 결정 (계획자 판단)

1. 공통 결정 1~8을 그대로 따른다. 다른 값:
   - 공개 태그 `cloudflare-cli/vX.Y.Z`, 자산 이름은 지금 그대로, `--latest=false`.
   - 릴리스 대상 경로: `cmd/**`·`internal/**`·`go.mod`·`go.sum`. 그 밖(`docs/**`·`*.md`·`changelog/**`·`.github/**`·`scripts/release/**`·`build.sh`·`config.yaml.example`)만 바뀌었으면 notice 후 종료.
   - 비공개 Release 빌드 명령은 지금 ci.yml release 잡과 같은 4개(darwin은 CGO 기본, linux는 `CGO_ENABLED=0`). garble 빌드는 4개 모두 `CGO_ENABLED=0`.
2. **본뜰 것은 go-mcp-server #1dbb54b3이 커밋한 `release.yml`·`scripts/release/check-strings.sh`** — 그 할일 완료 메모의 커밋에서 가져와 CLI 하나짜리로 줄인다. `check-strings.sh`는 내용을 바꾸지 않고 그대로 복사한다(13개 CLI가 같은 스크립트를 쓴다).
3. **계약 대조(결정 8의 CLI 몫)**: 네트워크 없이 JSON이 나오는 경로는 인증 오류 봉투다 — 빈 `HOME`·`CLOUDFLARE_CLI_API_TOKEN` 없이 `zone list --agent`류를 돌리면 `{"status":"error","error":{"code":"auth",…}}`가 나온다. 일반·garble linux-amd64 빌드본으로 이것을 돌려 `diff`한다(명령 선택은 작업자가 코드로 확정). 성공 봉투의 `data` 구조체는 SDK 소유라 이 저장소에서 대조하지 않는다 — 대신 `internal/` 안 출력 구조체에 `json` 태그 없는 필드가 없는지 확인하고, 있으면 태그를 단다.
4. 대조 스크립트는 `scripts/release/json-diff.sh`(이름은 작업자 판단)로 두고 워크플로에서 부른다 — 로컬에서도 돈다.
5. 브랜치: `ci/public-release`(origin/main `c58f91f`에서 땄다, 이 문서가 첫 커밋). 작업자는 이 브랜치에 이어 커밋하고 push한다. PR·머지는 하지 않는다.

## 소유 파일

`.github/workflows/release.yml`(새) · `.github/workflows/ci.yml`(release 잡·`tags` 트리거 삭제) · `scripts/release/check-strings.sh`(새, 복사) · `scripts/release/json-diff.sh`(새) · `CHANGELOG.md` · `changelog/20261104.md`(새) · 필요하면 `internal/**`의 출력 구조체(json 태그만)

## 완료 기준

로컬에서 되는 것까지:
- `check-strings.sh`가 내장 패턴 하나를 심은 가짜 파일에서 실패하고, 실제 garble 빌드본에서 통과한다.
- 로컬 일반·garble linux-amd64 빌드본의 JSON 출력이 대조 스크립트로 같다.
- `go vet ./...`·`go test ./...` 통과, `actionlint`가 있으면 워크플로 문법 통과.
- `ci/public-release` push. 완료 메모에 커밋 해시와 로컬 garble 빌드 시간.
- 끝나면 go-mcp-server 원문 #ff610c25 쪽에 `hivectl todo thread ff610c25 "…"`로 알린다.

## 계획자 몫 (작업자 할일 아님)

- PR·머지(사람 결정) → 첫 실제 실행 run id로 「main 머지 → `v0.2.0`(또는 patch) 태그·비공개 Release·hive-releases `cloudflare-cli/vX.Y.Z`(Latest 아님)」 확인, 문서만 바뀐 머지에서 notice로 끝나는지 확인.
- 첫 실행 통과 뒤 `RELEASE_DENY_PATTERNS` 변수(묶음 공통).

## 진행 상태

- [ ] 작업 — 할일 #7c708183
- [ ] PR·머지·첫 실행 확인 (계획자)
