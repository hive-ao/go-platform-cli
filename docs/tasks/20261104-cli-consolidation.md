# 기존 go-*-cli 13개를 go-platform-cli로 옮기기

목적: 파편화된 CLI 저장소 13개를 이 저장소 한곳에 모아 관리한다. 옮겨진 옛 저장소는 사람이 보관(archive)으로 돌린다.
구조·결정: [docs/design.md](../design.md) — 이 문서는 그 위에서 할 일만 적는다.

## 전제

- 이 저장소는 비공개다(사람이 전환, 2026-11-04). 공개는 garble 난독화 빌드본만 공개 저장소 `hive-ao/hive-releases`의 Release로 올린다.
- 소비자는 바꾸지 않는다 — 바이너리 이름, 공개 자산 이름(`<태그접두>-{os}-{arch}`), 공개 태그(`<태그접두>/vX.Y.Z`)는 지금과 같다.
- 옛 저장소에서도 작업이 계속된다. 마지막에 옛 저장소 `main`을 다시 비교해 그 사이 변경을 더한다(아래 「마지막 동기화」).
- 커밋은 하되 push·태그·병합·Release 생성은 사람 허락을 받고 한다.

## 대상 (옛 저장소, 전부 비공개 `hive-ao/<이름>`, 조사 2026-11-04)

바이너리 이름·공개 태그 접두는 옛 `build.sh`·`release.yml`에서 그대로 읽었다. 「이어 올릴 버전」은 옛 비공개 태그와 hive-releases 공개 태그 중 높은 쪽 — 모노레포 첫 태그는 그보다 크다.

| 디렉터리 | 옛 저장소 | 바이너리 | 공개 태그 접두 | 옛 마지막 태그 | 공개 Release | 이어 올릴 버전 |
|---|---|---|---|---|---|---|
| `cli/aws` | go-aws-cli | `aws-ro-cli` | `aws-cli` | v0.3.0 | 없음 | 0.3.0 |
| `cli/cloudflare` | go-cloudflare-cli | `cloudflare-cli` | `cloudflare-cli` | v0.1.2 | v0.1.2 | 0.1.2 |
| `cli/dooray` | go-dooray-cli | `dooray-cli` | `dooray-cli` | v0.4.1 | v0.4.1 | 0.4.1 |
| `cli/ga4` | go-ga4-cli | `ga4-cli` | `ga4-cli` | v0.2.1 | v0.2.1 | 0.2.1 |
| `cli/git` | go-git-cli | `git-cli` | `git-cli` | v0.1.3 | v0.1.3 | 0.1.3 |
| `cli/github` | go-github-cli | `github-cli` | `github-cli` | v0.5.1 | v0.5.1 | 0.5.1 |
| `cli/gitlab` | go-gitlab-cli | `gitlab-cli` | `gitlab-cli` | v0.9.1 | v0.9.1 | 0.9.1 |
| `cli/grafana` | go-grafana-cli | `grafana-cli` | `grafana-cli` | v0.2.0 | 없음 | 0.2.0 |
| `cli/kafka` | go-kafka-cli | `kafka-cli` | `kafka-cli` | v0.2.1 | v0.2.1 | 0.2.1 |
| `cli/quality` | go-quality-cli | `quality-cli` | `quality-cli` | v0.1.3 | v0.1.3 | 0.1.3 |
| `cli/slack` | go-slack-cli | `slack-cli` | `slack-cli` | v0.2.1 | v0.2.1 | 0.2.1 |
| `cli/sonar` | go-sonar-cli | `sonar-cli` | `sonar-cli` | v0.1.2 | v0.1.2 | 0.1.2 |
| `cli/youtube` | go-youtube-cli | `youtube-cli` | `youtube-cli` | v0.1.2 | v0.1.2 | 0.1.2 |

- `aws`는 바이너리가 `aws-ro-cli`, 공개 태그 접두는 `aws-cli`다(옛 release.yml 그대로). 그래서 공개 자산 이름은 바이너리 이름을 따라 `aws-ro-cli-{os}-{arch}`다.
- `dooray`: 옮긴 뒤 옛 저장소가 v0.4.0(연결 프로필, 원래 미병합 브랜치 `feat/dooray-profile`)을 main에 병합하고 v0.4.1을 냈다(공개 Release 포함). 2026-11-04 동기화로 `3245316`까지 반영 — 첫 버전 0.4.2.
- `cloudflare`는 조사 도중 옛 저장소가 v0.1.2를 내고 공개 Release도 올렸다(`d71d081`, 옮긴 바로 그 커밋). 옛 저장소 릴리스가 계속 돌고 있으니 첫 실행 전에 이 표와 `clis.tsv` first를 다시 맞춘다 — 같은 공개 태그가 이미 있으면 `plan.sh`가 실패해서 막아 준다.
- `dooray-cli/v0.3.1`은 공개 태그에만 있다(옛 저장소에 그 태그가 없다). 이어 올릴 버전에는 영향이 없다.

대상 아님: go-mcp-server(공개 태그 `mcp/vX.Y.Z` 그대로 — 옛 저장소 이름을 가리키는 글만 4-1에서 고친다), go-integrations-sdk(그대로 두고 태그로 require).

## 1. 설계 문서 바로잡기 (첫 커밋)

- `docs/design.md`: 요구 인용을 사람 원문으로, 「사내 플랫폼 CLI」 삭제, 목적(모아 관리·옮긴 저장소 보관) 추가, origin 「비공개」.
- 이 계획 문서와 `docs/tasks/README.md` 한 줄.

## 2. CLI 하나씩 옮기기 (CLI당 커밋 하나)

- 옮기기 직전 옛 `main` 최신을 받는다. 이력을 살려 `git subtree add --prefix=cli/<x> https://github.com/hive-ao/go-<x>-cli main`.
  나중에 옛 저장소에 더 들어온 변경은 `scripts/migrate/sync-cli.sh`로 더한다(아래 「마지막 동기화」 — 이력을 다시 써서 subtree pull은 쓰지 않는다).
- subtree add가 병합 커밋을 만들므로 「CLI당 커밋 하나」는 subtree 병합 + 그 위 정리 커밋 하나(`feat: <x>-cli를 cli/<x>로 옮김`)다.
- 정리 커밋:
  - `go.mod` 모듈 경로 → `github.com/hive-ao/go-platform-cli/cli/<x>`, 그 경로를 쓰는 import 전부(기계 치환).
  - 루트 `go.work` `use`, `Makefile` `CLIS`, 루트 `README.md`·`docs/design.md` CLI 목록에 한 줄.
  - `cli/<x>/CHANGELOG.md`·`cli/<x>/changelog/` → 루트 `changelog/`로 합치고 항목 앞에 CLI 이름을 붙인다(`changelog/<날짜>.md`의 `## <x> — …`, `CHANGELOG.md`의 `- <x>: …`).
  - `cli/<x>/.github`·`.gitlab-ci.yml`은 지운다(3단계 통합 워크플로가 대신한다). `cli/<x>/scripts/release`는 루트 `scripts/release/` 하나로 모은다(3단계).
  - `cli/<x>/go.work`·`.gitignore`처럼 모듈 밖 저장소 파일은 지우고 루트 것으로 덮는다.
- 기능·출력은 바꾸지 않는다. 공통 헬퍼(`cliutil`·`output`)를 `pkg/`로 빼는 것은 이전이 다 끝난 뒤 별도 작업.
- Go 버전: 루트 `go.work`를 `go 1.26.2`로 올린다 — `go-git-cli`의 `go.mod`가 `go 1.26.2`라 그보다 낮은 `go.work`로는 워크스페이스가 그 모듈을 받지 않는다. 옛 CI도 1.26.x였다. 각 모듈 `go.mod`의 `go` 줄은 옛 값 그대로 둔다(옮기기만).
- CLI마다 확인: `make build vet test` · `GOWORK=off go build ./...` · 옛/새 바이너리의 `--help`(하위 명령 전부)와 접속 없이 되는 대표 명령의 `--agent`/JSON 출력이 같다 · 바이너리 이름이 같다.

## 3. 릴리스 워크플로 통합 (`.github/workflows/release.yml`·`ci.yml` 각 하나)

- 본뜬 것: 옛 `go-github-cli/.github/workflows/release.yml`(버전 계산 → 일반 빌드 → garble 빌드 → 문자열 점검 → 출력 대조 → 태그 → Release → 공개 업로드).
- CLI 목록·바이너리·공개 태그 접두·이어 올릴 버전·CLI별 금지 패턴은 `scripts/release/clis.tsv` 한 곳에 둔다.
- 트리거: `main` push(develop 병합), `workflow_dispatch`(CLI 이름 입력 — 변경 검사 없이 그 CLI를 강제 실행).
- 대상 고르기: `cli/<x>/`의 `cmd/`·`internal/`·`go.mod`·`go.sum`(그리고 그 CLI가 쓰는 `pkg/<y>/`)이 그 CLI의 마지막 태그 `cli/<x>/vX.Y.Z` 이후 바뀐 CLI만. 커밋 종류로 버전 올림(feat → minor, 그 밖 → patch). 문서·CI 파일만 바뀌면 건너뛴다.
- 태그: 비공개 `cli/<x>/vX.Y.Z`, 공개 `<태그접두>/vX.Y.Z`. 모노레포 태그가 아직 없으면 `clis.tsv`의 이어 올릴 버전에서 올린다. hive-releases에 같은 공개 태그가 이미 있으면 실패.
- 버전 기준은 `git describe`(HEAD에서 닿는 태그)가 아니라 그 CLI의 모든 태그 중 semver 최대값(`plan.sh`) — 옛 go-dooray-cli는 v0.4.0이 main 밖 브랜치에만 있어 describe가 v0.3.0을 잡고 v0.3.1을 내 버전이 역행했다. `plan_test.sh`가 확인한다.
- 옮기기 전(동기화 전) 옛 저장소에 main 밖 브랜치에만 있는 태그가 있는지 본다(`git tag --no-merged main`). 있으면 그 커밋이 main에 들어갔는지 확인한 뒤 옮긴다 — 2026-11-04 2차 동기화 때 13개 모두 없음.
- 빌드: CLI × os(darwin·linux) × arch(arm64·amd64) 매트릭스 잡 — 한 잡이 garble 빌드 하나만 한다. aws는 옛 go-aws-cli `ci/public-release`(`f4b9a4b`, 2026-11-04 성공)와 같은 자원 완화(`clis.tsv` heavy)로 전체 난독화 — 매트릭스만으로는 메모리 초과, 스왑·`-p=1`만으로는 디스크 초과였다(옛 실행 `1c6061e`·`0a01ea3`). 대상당 약 40분이라 비용이 크면 gogarble 열로 우리 코드만 난독화로 바꾼다.
- garble은 우리 코드만 난독화한다(사람 결정 2026-11-04: "aws sdk 를 왜 난독화하는 거지? 그건 우리깨아닌데") — `clis.tsv` gogarble `github.com/hive-ao/*`, heavy 끔. 첫 릴리스(전부 난독화로 돌던 중)는 그대로 끝내고 다음 릴리스부터 적용.
- 문자열 점검 `scripts/release/check-strings.sh`: 옛 저장소 판들(main과 미병합 `fix/check-strings*` 브랜치 — github·grafana·kafka·quality·slack·youtube)을 대조해 한 벌로. 끝까지 읽기(`grep -m` 금지), 값은 로그에 찍지 않고 파일·패턴 이름만, 없는/빈 파일 실패, 일반·garble 둘 다, 공통 + CLI별 패턴. `scripts/release/check-strings_test.sh`로 확인.
- 순서: 빌드·문자열 점검·출력 대조가 모두 통과한 뒤 태그 → 비공개 Release → 공개 Release(`--latest=false`).
- 설정: 변수 `PUBLIC_RELEASE_REPO=hive-ao/hive-releases`, 시크릿 `HIVE_RELEASES_TOKEN`·`SDK_GITHUB_TOKEN`. 변수가 없으면 공개 업로드는 notice 후 건너뛴다.
- `ci.yml`: 모듈 순회 build·vet·test(`make`), 릴리스 스크립트 테스트.
- 비용: 무료 플랜 비공개 저장소 Actions 월 2,000분. 매트릭스는 잡 수만큼 분이 는다 — 바뀐 CLI만 빌드한다. 첫 실행만 14개 CLI × 4 = 56잡이 돈다.

## 4. mariadb-cli 설치 경로

- 비공개가 되어 `go install`이 막힌다. 다른 CLI처럼 hive-releases 공개 Release(`mariadb-cli/vX.Y.Z`)로 받게 한다 — `cli/mariadb/README.md`.
- `hive-ao/hive-node-packages`의 `packages/mariadb-sql.json`도 고친다(별도 저장소·별도 커밋, push는 공개 Release가 생긴 뒤).

## 4-1. go-mcp-server 참조 바꾸기 (별도 저장소 `hive-ao/go-mcp-server`·별도 PR, 옛 저장소 보관 전)

- 기능은 안 깨진다 — MCP는 CLI를 공개 hive-releases의 `<x>-cli/vX.Y.Z` 태그·`<x>-cli-{os}-{arch}` 자산으로 받고(`services/*/build.sh`), go.mod로 CLI 저장소를 require하지 않는다. 그래서 「공개 태그·자산 이름은 그대로」가 깨지면 MCP 설치가 깨진다 — 반드시 지킨다.
- 바꿀 것은 옛 저장소 이름을 가리키는 글: `services/*/build.sh` 안내 문구·주석, `services/*/README.md`, `skills/*/SKILL.md`, `docs/design.md`, `docs/features/*.md`, 코드 주석(`services/github-mcp/internal/tools/delete.go`, `services/git-mcp/internal/tools/delete.go`·`args.go`). 이력성 문서(`docs/work-*`, `docs/tasks/*`, CHANGELOG)는 고치지 않는다.
- 기능 확인: 각 `services/*/build.sh`가 공개 hive-releases에서 CLI를 그대로 받는다(모노레포 첫 공개 Release 뒤 한 번).

## 5. 옛 저장소 정리 (보관 전)

- CLI마다 모노레포 워크플로로 첫 공개 Release(hive-releases `<태그접두>/vX.Y.Z`, 자산 4개)가 나왔는지 확인.
- 옛 `main`을 마지막으로 `scripts/migrate/sync-cli.sh`로 비교해 빠진 변경이 없는지 확인.
- 옛 `release.yml`을 끈다 · 옛 저장소 시크릿 `HIVE_RELEASES_TOKEN`·변수 `PUBLIC_RELEASE_REPO`를 지운다 · 옛 README 맨 위에 「go-platform-cli/cli/<x>로 옮겼다」 한 줄.

## 완료 기준

- 13개 모두: `cli/<x>/` 빌드·테스트 통과, 옛 바이너리와 출력이 같다, 모노레포 워크플로로 공개 Release가 나왔다.
- 옛 저장소 13개: release가 꺼졌고 키가 지워져 보관할 준비가 됐다.

## 사람만 할 것

- [x] go-platform-cli 비공개 전환(2026-11-04).
- [x] 시크릿 `HIVE_RELEASES_TOKEN`·`SDK_GITHUB_TOKEN`, 변수 `PUBLIC_RELEASE_REPO` 넣기(2026-11-04).
- [x] `develop` → `main` 병합 승인, 첫 실행 허락(2026-11-04, `main` push는 사람이 함).
- [ ] 하이브에서 MCP를 토큰 없이 설치해 보는 확인.
- [ ] 옛 저장소 13개 보관.

## 작업 범위(사람 결정 2026-11-04)

> "다른쪽에서 각 저장소 개발중이야 단 go-platform-cli 아닌 여기서만해. 그래서 최신 코드가 변경될수있어. 그건 마지막에 한번더 비교해서 더하는 것으로 한다. 현재 코드만 이전작업하면된다."

- 이 저장소만 고친다. 옛 저장소 13개·`hive-node-packages`는 건드리지 않는다 — 4단계의 `packages/mariadb-sql.json`, 5단계의 옛 저장소 정리는 이 작업 밖(사람 또는 다음 작업).
- 옛 저장소에 그 뒤 들어온 변경은 마지막에 한 번 비교해 더한다(아래 「마지막 동기화」).

## 커밋 작성자(사람 결정 2026-11-04)

> "클로드 코드 커밋은 존재하면안된다. 모든 커밋은 syaku@naver.com 이여야하고 커밋 코맨드에 클로드 코드 작성자를 남기지마라."

- 이력 전체(옮겨 온 옛 저장소 이력 포함 403개)의 작성자·커미터 이메일을 `syaku@naver.com`으로 맞추고, 메시지의 `Co-Authored-By: Claude…`·`Claude-Session:` 줄을 지웠다(git filter-branch, 트리는 그대로). 앞으로 커밋 메시지에 그런 줄을 넣지 않는다.
- 그래서 이 저장소의 옮긴 커밋은 옛 저장소 커밋과 해시가 달라 공통 조상이 없다 — `git subtree pull`은 쓰지 않는다.

## 마지막 동기화(첫 릴리스 전)

CLI마다(출처 커밋은 docs/design.md 「CLI 목록」):
1. `scripts/migrate/sync-cli.sh <x> <출처 커밋>` — 옛 저장소 `<출처 커밋>..main` diff를 `cli/<x>`에 3-way로 적용하고 옛 모듈 경로 import를 치환한다. 저장소 단위 파일은 빼고, 변경 로그·릴리스 스크립트 변경은 목록만 보인다.
2. 변경 로그는 루트 `CHANGELOG.md`·`changelog/`에 손으로 합친다(항목 앞에 `<x>`). 옛 릴리스 스크립트 변경은 루트 `scripts/release/`에 반영할지 본다.
3. `scripts/release/clis.tsv` first를 그때 옛 저장소 비공개 태그·hive-releases 공개 태그 중 높은 쪽의 patch+1로.
4. `make build vet test`, 옛/새 바이너리 비교 뒤 커밋 — 제목은 옛 커밋에 feat가 있으면 `feat: <x> 옛 저장소 변경 반영`, 없으면 `fix:`/`chore:`, 본문에 새 출처 커밋. docs/design.md 「CLI 목록」 출처 커밋도 고친다.
그 뒤 `scripts/migrate/`를 지운다.

## 진행 상태

- [x] 1. 설계 문서 바로잡기
- [x] 2. CLI 옮기기 — 13개 모두(커밋마다 옛 main 커밋 기록, docs/design.md 「CLI 목록」). 확인: `make build vet test` · `GOWORK=off go build` · 옛/새 바이너리 `--help` 전 하위 명령 동일 · 각 CLI 출력 대조 스크립트(옛 바이너리 ↔ 새 바이너리) 통과 · 바이너리 이름 동일
- [x] 3. 릴리스 워크플로 통합 — `.github/workflows/release.yml`·`ci.yml`, `scripts/release/`. 로컬 확인: actionlint·shellcheck, `check-strings_test.sh`(옛 판 2개는 실패함을 확인), `plan_test.sh`, 14개 CLI 일반 빌드 점검(오탐 없음), garble 빌드 + 점검 + 출력 대조. GitHub에서 실제로 돌려 보는 것은 시크릿·병합 뒤
- [x] 4. mariadb-cli 설치 경로 — `cli/mariadb/README.md`(이 저장소). `hive-node-packages`는 범위 밖
- [x] 마지막 동기화(위) — 끝(2026-11-04): 옛 13개 저장소 main 병합 중단·release 워크플로 끔(disabled_manually), go-dooray-cli 계획자 「정리 끝 — PR #7(02ee288)이 마지막」, 13개 main 모두 동기화 커밋 그대로. `scripts/migrate/` 지움. — 2026-11-04 2차: aws·dooray·git·github·gitlab·grafana·kafka·quality·slack·youtube 반영(옛 커밋은 docs/design.md 「CLI 목록」), first 다시 맞춤(aws 0.3.2·dooray 0.5.1·git 0.1.5·grafana 0.2.2). kafka 옛 저장소는 공용 워크플로 hive-ao/go-workflows(@v1.0.0)로 바꿨다 — 그 워크플로는 저장소 하나 = CLI 하나(태그 `v*`, 루트 `./cmd/`) 전제라 모노레포(태그 `cli/<x>/v*`, CLI 여럿 매트릭스)에는 그대로 쓸 수 없어 루트 release.yml을 유지한다. 1차: 13개 중 옮긴 뒤 바뀐 것은 dooray 하나(`d007f96..3245316`) — 반영함. 첫 릴리스 직전에 한 번 더 비교한다
- [x] 첫 릴리스(2026-11-04, `main` `fbb1b2a`, 실행 41807532341) — 빌드·점검·대조 56잡 모두 통과. 릴리스 잡 14개 중 7개 완료(cloudflare·ga4·git·gitlab·grafana·sonar·youtube: 태그·비공개·공개 Release 자산 4개). 나머지 7개는 GitHub 500·502·태그 push 실패로 멈춤(aws·github·kafka·quality: 태그만, dooray·mariadb: 태그·비공개 Release·공개 Release 일부, slack: 태그도 없음). 다음 `main` push 때 plan.sh 마무리 모드가 그 태그로 마저 올리고 slack은 첫 버전으로 낸다
  - 마무리 실행(41830359722, `main` `9597bb2`): plan.sh가 정확히 그 7개를 골라 36잡 모두 성공. 14개 모두 공개 Release 자산 4개 받아짐(hive-releases 내려받기 확인). 비공개 Release는 13개 정상, github(`cli/github/v0.5.2`)만 첫 실행 502 때 초안(draft)으로 남아 자산 4개가 초안에 있음 — 릴리스 잡이 초안을 정식으로 바꾸게 고쳤고 다음 `main` push 때 정리된다
  - 정리 실행(41841001126, `main` `5dc28a8`): github만 다시 빌드해 초안을 정식 Release로 바꿈 — 14개 모두 비공개 Release 정식·자산 4개, 공개 Release 자산 4개
- [x] 4-1. go-mcp-server 참조 바꾸기 — hive-ao/go-mcp-server#30 squash 병합(`68acf36`, 2026-11-04). 병합 전 MCP 4종(dooray·git·github·gitlab) build.sh 경로로 고정 버전·새 버전 CLI를 hive-releases에서 받아 실행 확인
- [x] hive-node-packages `mcp/*.json`의 `cli.repo` — 13개 모두 `hive-ao/hive-releases`(원격 확인, 2026-11-04)
- [ ] 5. 옛 저장소 정리 — 작업자 몫(2026-11-04 안내함): 옛 13개 저장소 시크릿 `HIVE_RELEASES_TOKEN`·변수 `PUBLIC_RELEASE_REPO` 삭제, README 맨 위 한 줄, 보관. release 워크플로는 이미 꺼짐
