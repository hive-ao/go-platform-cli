# 릴리스에 패키지(tar.gz·deb·rpm·brew formula)와 CLI별 빌드 대상을 더한다

목적: CLI 릴리스 한 번이 실행 파일 4개만이 아니라 **tar.gz·deb·rpm·Homebrew formula·SHA256SUMS**까지 같은 Release에 올리게 한다. 맥 전용 CLI는 darwin만 빌드한다.
구조·결정: [docs/design.md](../design.md) 「결정」의 태그·Actions 줄. 이 문서는 그 위에서 할 일만 적는다.
선후: 배포 할일 #f3ea4988(6개 비서 앱 CLI 배포)이 이 문서의 결과를 쓴다. 이 일은 주제 브랜치 `hive/topic/ffdc6ed0`과 상관없이 `develop`에서 한다. 6개 CLI 코드가 `develop`에 올라오기를 기다리지 않는다.

## 요구 원문 (사람, 12-10 — 주제 #ffdc6ed0)

- 「brew 와 같은 저장소 패키지도 제공한다. 하이브 베타 … 다양한 저장소 패키지 공간 … 참고해서」
- 결정 bb52f444 「한다」: 6개 서비스를 SDK·CLI·MCP·카탈로그·배포까지 한꺼번에.

## 지금 (`57b449c` 기준, 실측)

- `publish-one.sh`는 `build.sh`가 만든 `<bin>-<os>-<arch>` 4개만 Release에 올린다. tar.gz·deb·rpm·formula는 없다.
- `build.sh`는 대상을 `darwin·linux × arm64·amd64` 4개로 고정한다. `plan.sh complete()`(REPAIR_CHECK)도 자산 4개를 기대한다.
- 맥 전용 CLI를 표현할 길이 없다. 주제 브랜치의 `apple-cli`(osascript)는 빌드 태그가 없어 linux도 빌드된다. 그래서 그대로 두면 리눅스용 자산이 올라간다. 하이브 초안 #e8182c8b(이 PC용 자산이 없으면 설치를 막는다)는 apple-cli 자산이 darwin만이라는 전제에 기댄다.
- 참고 구현: 하이브 저장소 `scripts/release/build-artifacts.sh`·`brew-formula.sh`·`packaging/homebrew/hive.rb.tmpl`·`packaging/nfpm/nfpm.yaml`, 문서 `docs/install.md` 「만드는 쪽」.

## 결정 (계획자 판단, 사람이 뒤집으면 바꾼다)

1. **CLI별 빌드 대상은 `clis.tsv`의 선택 5번째 열 `targets`로 둔다.** 값은 쉼표로 가른 `os/arch`이다(예: `darwin/arm64,darwin/amd64`). 열이 없거나 비면 지금처럼 4개다. 지금 `develop`의 18행은 고치지 않는다. 주제 브랜치가 행을 더하는 자리와 겹쳐 충돌하지 않게 하려는 것이다. 이 열을 처음 쓰는 apple 행은 배포 할일 #f3ea4988이 병합 뒤에 채운다.
2. **자산 이름** — 하이브 길을 따른다. `<ver>`는 `v`를 뗀 버전이다.
   - 실행 파일 `<bin>-<os>-<arch>`는 그대로 둔다. 하이브 노드·설치기가 이 이름으로 받는다.
   - `<bin>-v<ver>-<os>-<arch>.tar.gz`: 안에는 `<bin>` 한 파일만 든다(+`LICENSE`).
   - linux 대상만 `<bin>_<ver>_<amd64|arm64>.deb`와 `<bin>-<ver>-1.<x86_64|aarch64>.rpm`을 만든다(nfpm). 설치 위치는 `/usr/bin/<bin>`이고 의존성은 없다.
   - `<bin>.rb`: Homebrew formula다. 클래스 이름은 bin을 CamelCase로 바꾼 것이다(`aws-ro-cli` → `AwsRoCli`). 대상별 tar.gz 주소·sha256을 넣고, 대상에 linux가 없으면 `on_linux`를 빼고 `depends_on :macos`를 둔다. `test do`는 `--help`를 돌린다.
   - `SHA256SUMS`: 그 Release의 tar.gz·deb·rpm·실행 파일 줄을 담는다.
3. **formula 이름 = 바이너리 이름**(`brew install hive-ao/tap/brave-cli`). `git`·`docker`·`aws`·`terraform`은 homebrew-core 이름과 겹치기 때문이다. 탭 이름까지 붙여 깔아서 core와 섞이지 않는다.
4. **탭(`hive-ao/homebrew-tap`)에 올리는 일은 Actions가 하지 않는다.** 다른 저장소에 쓸 토큰 시크릿이 새로 필요하고, Actions는 배포 때만 최소로 쓴다는 결정(사람 2026-11-05)과도 맞지 않는다. 대신 **로컬 스크립트 `scripts/release/tap-sync.sh <CLI…>`**를 둔다. 각 CLI의 최신 Release에서 `<bin>.rb`를 받아 탭 클론(인자나 환경 변수로 받은 경로, 기본 `../homebrew-tap`)의 `Formula/<bin>.rb`에 쓰고 커밋한다. **push는 하지 않는다**. 부른 쪽이 정한다.
5. **nfpm은 버전을 고정해 받는다.** Actions에서는 이미 설치된 Go로 `go install github.com/goreleaser/nfpm/v2/cmd/nfpm@<고정 버전>`. 로컬은 같은 버전을 쓴다(`make nfpm-install` 같은 진입점 하나). 버전은 스크립트 변수 하나에 둔다.
6. **REPAIR_CHECK 기준을 넓힌다.** `complete()`는 그 CLI의 `targets`로 기대 자산 목록(실행 파일·tar.gz·deb·rpm·formula·SHA256SUMS)을 만든다. 하나라도 없으면 덜 끝난 릴리스로 보고 그 태그로 다시 올린다. 지금 있는 18개 CLI의 옛 Release(패키지 없음)를 이 규칙이 모두 다시 빌드하면 안 된다. 그래서 **기준은 그 태그의 Release가 만들어진 방식에 맞춘다**. 예를 들어 패키지 자산이 하나도 없는 옛 Release는 실행 파일만 본다. 정확한 판정 방법은 작업자가 정한다. 다만 아래 완료 기준의 "옛 Release를 다시 빌드하지 않는다"를 지킨다.
7. 패키징은 **모든 CLI**에 적용한다. 지금 있는 18개는 다음 릴리스 때 패키지가 붙는다. 그 18개를 탭에 올리는 일은 이번 범위가 아니다.

## 작업

1. `scripts/release/clis.tsv` 머리 주석에 `targets` 열 설명을 더한다(행은 고치지 않는다).
2. `scripts/release/build.sh` — `targets` 열을 읽어 그 대상만 빌드한다.
3. `scripts/release/package.sh <CLI> <version> <dist>` (새 파일) — 결정 2. `publish-one.sh`가 빌드 다음에 부른다. 주소 바탕은 환경 변수로 바꿀 수 있게 한다(기본 `https://github.com/<self_repo>/releases/download/<tag>`). 로컬 `file://` 시험에 쓴다.
4. `packaging/homebrew/formula.rb.tmpl`·`packaging/nfpm/nfpm.yaml.tmpl` (새 파일) — CLI 하나에 매이지 않게 bin·버전·설명을 채워 쓴다. 설명 한 줄은 그 CLI의 `README.md` 첫 줄이나 `clis.tsv`에 열을 더하지 않는 다른 길로 얻는다(작업자 판단).
5. `scripts/release/plan.sh` — 결정 1(builds 매트릭스가 targets를 따른다)·결정 6.
6. `scripts/release/tap-sync.sh` (새 파일) — 결정 4.
7. `.github/workflows/release.yml` — nfpm 설치 단계를 넣는다. 머리 주석의 구조 설명에 패키지를 한 줄 더한다.
8. `scripts/release/plan_test.sh` — targets 열이 없으면 4개, darwin만이면 2개인 경우와 결정 6의 옛 Release 판정을 시험한다.
9. 루트 `README.md`에 설치 길(brew·deb·rpm·tar.gz) 한 단락을 둔다. 실제 CLI 이름 대신 `<bin>` 꼴로 쓴다. `CHANGELOG.md`·`changelog/` 항목도 쓴다.

## 완료 기준

- `scripts/release/plan_test.sh`가 통과한다. 새 경우(targets 없음·darwin만·옛 Release 판정)가 들어 있다.
- 로컬에서 지금 있는 CLI 하나(`github`)를 시험 버전(`0.0.0-test`)으로 `build.sh` → `package.sh`에 넣으면 `dist`에 실행 파일 4개·tar.gz 4개·deb 2개·rpm 2개·`github-cli.rb`·`SHA256SUMS`가 생긴다. `shasum -a 256 -c SHA256SUMS`가 통과한다.
- `tar -tvf`(bsdtar)로 deb·rpm을 열었을 때 `usr/bin/github-cli`가 들어 있다.
- 시험용 `clis.tsv` 행에 `targets`를 `darwin/arm64,darwin/amd64`로 주면 실행 파일·tar.gz가 darwin 2개만 생기고 deb·rpm은 없다. formula에는 `on_linux`가 없다.
- 로컬 탭(`brew tap-new --no-git <이름>/local`)에 `file://` 주소로 만든 `github-cli.rb`를 넣는다. 그러면 `brew install <이름>/local/github-cli` → `github-cli --help` → `brew uninstall` → `brew untap`이 이 맥에서 오류 없이 돈다.
- `REPAIR_CHECK=1 scripts/release/plan.sh`를 지금 원격 상태(18개 CLI의 옛 Release)에 돌리면 다시 빌드할 대상이 0이다.
- `actionlint`가 `release.yml`에 오류 없이 통과한다. `make build vet test`가 통과한다.
- 컨테이너 설치 시험(apt·dnf)은 이번 범위가 아니다. 도커 구동은 사람이 시킬 때만 한다.

## 범위 밖

- 탭 push, 6개 CLI 실제 릴리스: 배포 할일 #f3ea4988이 한다.
- `main` push·버전 올리기: 이 일은 `develop` 커밋까지만 한다.
- apt·rpm 저장소 호스팅(서명 키 운영): 하이브와 같이 파일 내려받기로 대신한다.

## 결과 (12-10, #1c3cf1b5 `f76c258`)

- 완료 기준 전부 실측 통과(plan_test 43·package_test 33·tap-sync_test 18, github 0.0.0-test 패키지·`shasum -c`·bsdtar·brew 로컬 탭 설치, `REPAIR_CHECK=1` 다시 빌드 0, actionlint, `make build vet test`).
- 정한 것은 [docs/design.md](../design.md) 「결정」에 옮겼다(nfpm `v2.46.3` 고정, formula 설명 출처, tap-sync는 정식 태그만).
- 남은 것: Actions에서 nfpm 설치 단계의 실제 실행은 첫 릴리스 때 본다. 탭 push·6개 CLI 실제 릴리스는 #f3ea4988. apt·dnf 컨테이너 설치 시험은 하지 않았다(범위 밖).
