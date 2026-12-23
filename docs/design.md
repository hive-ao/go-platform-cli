# go-platform-cli 설계 문서

## 개요

CLI(`mariadb-cli` 등)를 한 저장소에서 Go 멀티 모듈로 만든다. CLI 하나가 모듈 하나이고 바이너리 하나다.

목적: 파편화된 CLI를 한곳에 모아 관리한다. 옮긴 저장소는 보관한다.

요구(사람 결정 2026-10-22, 그대로): "새로운 cli 부터 만들어보자. 개발시 기준 참고 프로젝트는 go-*-cli 와 go-integrations-sdk 이다."

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 저장소 모듈 경로 | `github.com/hive-ao/go-platform-cli` — 기존 CLI·SDK가 모두 `github.com/hive-ao/<저장소>`다 |
| CLI 모듈 경로 | `github.com/hive-ao/go-platform-cli/cli/<이름>` |
| 언어 | Go — `go.work`는 1.26.2, 각 모듈 `go.mod`는 옛 저장소 값(1.25.0, `cli/git`만 1.26.2). CI·릴리스는 1.26.x. Cobra + pflag |
| API 클라이언트 | 이 저장소 `pkg/<이름>`, 또는 이미 태그가 있는 `go-integrations-sdk`의 `pkg/<이름>` |
| 브랜치·원격 | `develop`에서 개발, `main`은 병합 전용. origin `https://github.com/hive-ao/go-platform-cli` (비공개) |

## 구조

```
go-platform-cli/
├── cli/
│   └── <이름>/                 CLI 하나 = 모듈 하나 = 바이너리 하나
│       ├── go.mod             module github.com/hive-ao/go-platform-cli/cli/<이름>
│       ├── cmd/main.go        os.Exit(cli.Execute())만
│       ├── internal/cli/      root.go · <도메인>/ · cliutil/
│       ├── internal/output/   (필요할 때) 표·JSON 출력
│       ├── internal/config/   (필요할 때) 설정·환경변수 해석
│       ├── build.sh           ./dist 빌드 + ~/.local/bin 설치(scripts/install-bin.sh: 임시 이름 복사 후 mv -f, 설치 뒤 --help 실행 확인) — cli/<이름>에서 실행(개발용)
│       ├── README.md          그 CLI의 사용법
│       └── docs/design.md     그 CLI의 명령·출력 계약·결정
├── pkg/                       독립 모듈들
│   ├── agent/                 --agent JSON 봉투(성공·오류)·Meta
│   ├── guard/                 되돌릴 수 없는 명령의 허용 목록(~/.config/hive-cli/allow.yaml)
│   ├── rawapi/                범용 호출 `api` 명령 공용 — 메서드 게이트·값 노출 경로·경로 검사
│   ├── output/                표·JSON·YAML 출력
│   ├── google/                구글 API 클라이언트(OAuth·지메일·챗·캘린더·드라이브·킵·문서·시트·슬라이드·할일·연락처·설문지·미트·서치콘솔)
│   ├── openmeteo/             Open-Meteo 날씨 API 클라이언트(예보·지오코딩·대기질·아카이브, 키 없음)
│   └── <이름>/                 새 CLI가 쓰는 API 클라이언트
├── .github/workflows/         ci.yml(수동 실행 — 모듈 순회 build·vet·test) · release.yml(잡 하나, 바뀐 CLI만 태그·Release)
├── scripts/release/           clis.tsv(CLI 목록·빌드 대상) · plan.sh(대상·버전) · publish.sh → publish-one.sh(CLI마다 릴리스)
│                              · build.sh(targets 대상 교차 빌드) · package.sh(tar.gz·deb·rpm·formula·SHA256SUMS)
│                              · tap-sync.sh(탭 클론에 formula 커밋, 로컬 전용) · lib.sh · *_test.sh
├── packaging/                 homebrew/formula.rb.tmpl · nfpm/nfpm.yaml.tmpl — package.sh가 CLI마다 채운다
├── docs/                      저장소 전체 설계·작업 계획
├── go.work / go.work.sum      모든 cli/*·pkg/* 를 use
├── Makefile                   모듈 순회 build·vet·test·tidy
├── CHANGELOG.md · changelog/  저장소 하나의 변경 로그(항목 앞에 CLI 이름)
└── README.md                  CLI 목록과 개발 방법
```

## 결정

| 결정 | 이유 |
|---|---|
| CLI는 `cli/<이름>/`에 둔다(`go-monorepo.md`의 `services/` 대신) | 배포 단위가 서버 프로세스가 아니라 CLI 바이너리다. `cmd/<이름>`은 각 모듈 안의 `cmd/`와 겹쳐 쓰지 않는다 |
| 디렉터리 이름은 대상 이름(`mariadb`), 바이너리 이름은 기존대로 `<이름>-cli`(`mariadb-cli`) | 하이브 노드·스킬이 바이너리 이름으로 부른다. 저장소를 옮겨도 소비자는 바뀌지 않는다 |
| 이미 태그가 있는 `go-integrations-sdk` 패키지는 그 태그로 `require`해 쓴다 | 다른 CLI·서버가 이미 그 태그를 소비한다. 같은 클라이언트를 두 벌 두지 않는다 |
| 새 CLI가 쓰는 새 클라이언트는 이 저장소 `pkg/<이름>/`(독립 모듈 `github.com/hive-ao/go-platform-cli/pkg/<이름>`)에 둔다 | 사람 답(결정 #45a12f7f): "go-integrations-sdk 가 아닌 …go-platform-cli 여기다", SDK 태그는 만들지 않는다. 태그 없는 SDK 패키지는 저장소 밖 `replace`로만 물려 공개 저장소에서 `go install`이 안 된다 |
| `cli/<이름>`이 `pkg/<이름>`을 쓸 때는 `require … v0.0.0` + `replace … => ../../pkg/<이름>`(`go.mod`), `go.work`에 둘 다 `use` | `go-monorepo.md` 「로컬 모듈 참조」 — `GOWORK=off`에서도 빌드되게 |
| CLI 공통 부품은 `pkg/output`(표·JSON·YAML)·`pkg/agent`(--agent 봉투·Meta)·`pkg/guard`(허용 목록)로 뺐다(2026-11-04). 오류 분류·종료 코드는 CLI마다 계약이 달라(숫자 HTTP 코드·문자열 코드, quality의 `"ok"` 봉투) CLI에 남긴다 | 14개 CLI가 같은 코드를 복사해 쓰고 있었다. 빼면서 출력은 한 글자도 바꾸지 않았다(바꾸기 전·뒤 바이너리의 `--help` 전 명령·출력 대조 동일) |
| **되돌릴 수 없는 명령은 기본으로 막고, 사람이 허용 목록에 넣은 것만 연다** — 삭제·파괴, API로 풀 수 없는 아카이브, 초기화(reset), 강제·삭제 push, 값까지 지우는 변수 떼기(앞으로: terraform apply/destroy, docker rm·prune, HTTP DELETE). 허용 목록은 모든 CLI·MCP 공용 파일 `~/.config/hive-cli/allow.yaml`(바이너리 이름 → 명령 경로). 경로는 환경변수로도 바꿀 수 없다 — 홈은 `$HOME`이 아니라 계정 정보(passwd)의 uid 홈으로 고정이고, 테스트만 `guard.SetPathForTest`(테스트 바이너리 밖에서는 panic)로 바꾼다. 없으면 전부 막힘, 깨진 파일은 오류(열지 않음), 와일드카드 없음, 환경변수·플래그로는 열 수 없다. 열린 삭제도 확인 프롬프트가 있다(`--yes`·`--agent`면 생략) | 사람 결정 2026-11-04: "명령에서 되돌릴수 없는 기능을 제공해서는 안된다. 특히 삭제 기능은 제공하지 않는 다 … 기본은 삭제는 제공하지 않지만 설정으로 허가한다면 열어주는 거다 … 이미 개발된 것들도 포함". 2026-11-05에 `HIVE_CLI_ALLOW_FILE`을 없앴다 — `HIVE_CLI_ALLOW_FILE=<자기가 쓴 파일> git-cli push --force …` 한 줄이면 AI가 허용 목록을 갈아 끼워 가드를 우회할 수 있었다(공개 릴리스 cli/* 18개에 들어가 있던 구멍, 새 릴리스부터 막힌다). 같은 사용자 권한의 셸이 allow.yaml 자체를 고치는 것은 CLI가 막을 수 없다(권한 규칙 몫). CLI마다 설정 위치가 달라(mariadb·quality는 없음) 파일 하나로 — MCP는 CLI를 서브프로세스로 부르니 저절로 같은 규칙을 따른다. 병합은 2026-11-06에 뺐다 — `git revert`로 되돌릴 수 있고 이력을 지우지 않는다(사람: "리베이스도 아니고 강제 푸시도 아닌데"). 병합 기본은 fast-forward([docs/tasks/20261106-merge-ff-unguard.md](tasks/20261106-merge-ff-unguard.md)). 병합 후 소스 브랜치 삭제(gitlab `mr merge --remove-source-branch`·github `pr merge --delete-branch`)도 2026-11-28에 가드에서 뺐다 — 병합된 브랜치라 커밋은 대상 브랜치에 남는다(사람: "병합 후 브랜치 삭제는 위험이 아니다. 이건 github 포함으로 해라"). 계획: [docs/tasks/20261104-guard-and-new-clis.md](tasks/20261104-guard-and-new-clis.md) |
| **바이패스 — SDK 범용 경로·공식 aws CLI를 넘기고 위험한 것만 CLI가 거른다** — CLI마다 `api <경로> [-X METHOD]`(slack은 `api <API 메서드>`): GET·HEAD는 그대로, POST·PUT·PATCH는 allow.yaml `api <METHOD>`가 있을 때만, DELETE는 열지 않음, 값 노출 경로는 GET도 막음. 공용 코드는 `pkg/rawapi`. `aws-ro-cli`는 타입 명령에 없는 `<서비스> <작업>`을 공식 `aws`로 넘기고(자식 환경엔 aws-ro-cli 프로필 키만) `describe-`·`list-`·`get-`만 그대로, 값 노출 작업(자격증명·비밀번호·키 값을 돌려주는 `get-*` 포함 — 표는 `cli/aws/README.md`)과 `--endpoint-url`·`--cli-input-json|yaml` 등 플래그는 늘 막고 그 밖은 allow.yaml. 접두사 허용을 유지하는 것은 읽기 작업 전부를 검토한 목록이 유지 불가능하고 자격증명이 읽기 전용 IAM이라서다. 타입 명령은 남기고 새 조회는 `api`·바이패스로 | 사람 2026-11-12: 「다른 cli 도 의존되는 라이브러리를 사용할거고 그것들도 모두 바이패스하는 데 위험한것만 cli 에서 필터하는 방향으로 하자.」 — 조회 하나에 SDK·CLI 태그가 둘 다 움직이던 것을 없앤다. 계획: [docs/tasks/20261112-bypass.md](tasks/20261112-bypass.md) |
| SDK(go-integrations-sdk)에는 Delete를 두지 않는다 — 허용 목록으로 연 삭제는 CLI가 go-github·go-gitlab 클라이언트를 직접 부른다. dooray `post comment delete`는 SDK에 삭제가 없어 명령이 `net/http`로 `DELETE …/posts/{post}/logs/{log}`를 직접 부른다 | SDK 규칙 그대로. 댓글 삭제는 사람 지시(2026-12-11)로 연 예외 |
| 변경 로그는 저장소 루트 하나 | `hivectl commit --changelog`가 루트 `changelog/`에 쓴다. 항목 제목에 CLI 이름을 붙여 가른다 |
| 기존 go-*-cli는 `git subtree add`로 옮겼다(이력 보존). 그 뒤 이력 전체의 작성자를 `syaku@naver.com`으로 맞춰 다시 썼다(사람 결정 2026-11-04). 옛 저장소에 그 뒤 들어온 변경은 옛 diff를 `cli/<이름>`에 적용해 더했고, 2026-11-04 옛 저장소 main 병합을 멈춘 뒤 마지막으로 맞췄다(출처 커밋은 아래 「CLI 목록」). 이전용 스크립트(`scripts/migrate/`)는 이전이 끝나 지웠다 — git 이력에 있다 | 옛 저장소는 보관한다. 새 작업은 이 저장소에서만 한다. 계획: [docs/tasks/20261104-cli-consolidation.md](tasks/20261104-cli-consolidation.md) |
| `go.work`는 `go 1.26.2` | `go.work`의 `go` 줄은 모든 `use` 모듈의 `go` 줄 이상이어야 한다 — `cli/git`의 `go.mod`가 1.26.2다. 옛 CI도 1.26.x였다 |
| 태그 `cli/<이름>/vX.Y.Z`, 이 저장소(공개) Release. 자산은 실행 파일 `<바이너리>-<os>-<arch>`, `<바이너리>-v<ver>-<os>-<arch>.tar.gz`, linux 대상만 `<바이너리>_<ver>_<arch>.deb`·`<바이너리>-<ver>-1.<x86_64\|aarch64>.rpm`(nfpm, `/usr/bin/<바이너리>`, 의존성 없음), Homebrew formula `<바이너리>.rb`, `SHA256SUMS`(`<ver>`는 `v`를 뗀 버전) | 모듈 경로가 `<저장소>/cli/<이름>`이라 Go가 그 접두로 태그를 찾는다. 저장소가 공개라 로그인 없이 받는다. 실행 파일 이름은 하이브 노드·설치기가 받는 이름이라 그대로 두고, 패키지는 하이브 본체와 같은 길(brew·deb·rpm·tar.gz)로 더했다(2026-12-10, 주제 #ffdc6ed0 「brew 와 같은 저장소 패키지도 제공한다」). 옛 hive-releases의 `<이름>-cli/…` 릴리스는 그대로 남아 있고 더 올리지 않는다. 계획: [docs/tasks/20261210-release-packaging.md](tasks/20261210-release-packaging.md) |
| CLI별 빌드 대상은 `clis.tsv`의 선택 5번째 열 `targets`(쉼표로 가른 `os/arch`, 비면 darwin·linux × arm64·amd64 4개). 이 열 하나가 빌드·패키지·빌드 매트릭스·덜 끝난 릴리스 판정을 정한다 — linux가 없으면 deb·rpm이 없고 formula는 `on_linux` 대신 `depends_on :macos` | 맥 전용 CLI(osascript를 쓰는 apple-cli)는 빌드 태그가 없어 linux로도 빌드된다. linux 자산이 올라가면 리눅스에서 깔리고 실행에서 실패한다 |
| formula 이름 = 바이너리 이름(`brew install hive-ao/tap/<바이너리>`), 설명은 루트 `README.md` CLI 표의 첫 마디. 탭 `hive-ao/homebrew-tap`에는 Actions가 올리지 않는다 — 로컬 `scripts/release/tap-sync.sh <CLI…>`가 정식(접미 없는) 태그의 최신 Release에서 formula를 받아 탭 클론(기본 `../homebrew-tap`)에 커밋만 하고 push는 부른 쪽이 정한다 | `git`·`docker`·`aws`·`terraform`이 homebrew-core 이름과 겹쳐 탭 이름까지 붙여 깐다. 다른 저장소에 쓸 토큰 시크릿이 새로 필요하고, Actions는 배포 때만 최소로 쓴다는 결정(2026-11-05)과 맞지 않는다 |
| nfpm은 `v2.46.3` 고정 — 버전은 `scripts/release/package.sh`의 `NFPM_VERSION` 한 줄, 설치는 `make nfpm-install`(Actions·로컬 같은 진입점) | v2.47부터 go.mod가 더 높은 Go를 요구해 toolchain 내려받기가 생긴다 |
| `REPAIR_CHECK`의 덜 끝난 릴리스 판정은 그 Release가 만들어진 방식을 따른다 — 실행 파일 아닌 자산이 하나라도 있으면 targets대로 실행 파일·패키지 전부를, 실행 파일뿐이면(패키징 전 옛 릴리스) 실행 파일만 본다. 올리는 순서는 패키지 → 실행 파일 → `SHA256SUMS` | 옛 18개 CLI의 Release를 패키지가 없다고 모두 다시 빌드하지 않게 한다. 순서를 정해 두어 올리다 멈춘 릴리스가 옛 릴리스 모양이 되지 않는다 |
| 태그는 `main` push 때 `release.yml`이 단다 — 마지막 태그 뒤 그 CLI 빌드 경로(`cmd/`·`internal/`·`go.mod`·`go.sum`, `clis.tsv` paths)가 바뀐 CLI만, feat → minor·그 밖 → patch. 태그가 아직 없으면 `clis.tsv` first(옛 저장소 마지막 태그의 다음) | 옛 go-*-cli release.yml 규칙 그대로, CLI별로. 바뀐 CLI만 빌드해야 비공개 저장소 Actions 분(무료 월 2,000분)을 넘지 않는다 |
| Actions는 배포할 때만 쓴다 — `release.yml`(main push)만 자동, `ci.yml`은 수동 실행. 배포는 **잡 하나**: `plan.sh`로 바뀐 CLI를 정하고, CLI마다 차례로(`publish.sh` → `publish-one.sh`) vet·test → `targets` 대상 병렬 교차 빌드(`build.sh`) → 패키지(`package.sh`) → 태그 → Release. 한 CLI가 실패해도 나머지는 계속하고 끝에 실패 목록을 요약에 적어 실패로 끝낸다 | 사람 결정 2026-11-05 "액션은 정식 배포할때만 사용해라", "github actions 컴퓨트 사용을 최소화해라". 잡은 분 단위로 올림되므로 잡 수 자체를 줄인다. 다시 돌리기는 `rerun --failed` 대신 workflow_dispatch(CLI 하나)나 다음 main push의 `REPAIR_CHECK`. 모듈·GOCACHE는 CLI 사이에 공유한다 |

## 새 CLI를 더할 때

1. `cli/<이름>/`에 모듈을 만든다 — 구조는 위 표, 참고는 기존 `go-<이름>-cli`·`cli/mariadb`.
2. `go.work`의 `use`와 `Makefile`의 `CLIS`(클라이언트는 `PKGS`)에 같이 등록한다.
3. 클라이언트는 위 결정대로 — 태그 있는 SDK면 `require`, 없으면 `pkg/<이름>`을 만든다.
4. `cli/<이름>/docs/design.md`(계획자)·`cli/<이름>/README.md`를 둔다. 루트 `README.md` 목록에 한 줄.
5. 결과·오류 출력은 `pkg/output`·`pkg/agent`, 되돌릴 수 없는 명령은 `RunE` 맨 앞에서 `pkg/guard`(`guard.Check(<바이너리>, guard.Op(cmd.CommandPath()), <이유>)`)로 막는다. 문자열 오류 코드를 쓰면 막힌 명령은 `not_allowed`.
6. 릴리스 등록 — `scripts/release/clis.tsv`에 한 줄(바이너리·첫 버전·빌드 경로, 맥 전용이면 5번째 열 `targets`에 `darwin/arm64,darwin/amd64`). 빠지면 `ci.yml`이 실패한다. 탭에 올리려면 첫 릴리스 뒤 `scripts/release/tap-sync.sh <이름>`.

## CLI 목록

| CLI | 바이너리 | 설계 | 출처 |
|---|---|---|---|
| `cli/apple` | `apple-cli` | [cli/apple/docs/design.md](../cli/apple/docs/design.md) | 새로 만듦(2026-12-10) — 맥 메일·메모·캘린더는 osascript(JXA), iCloud 드라이브는 로컬 폴더. SDK·`api` 없음 |
| `cli/aws` | `aws-ro-cli` | [cli/aws/README.md](../cli/aws/README.md) | `go-aws-cli` main `0669e72`에서 subtree로 옮김(이력 보존), `7bfcccf`까지 동기화 |
| `cli/brave` | `brave-cli` | [cli/brave/README.md](../cli/brave/README.md) | 새로 만듦(2026-12-10) — 클라이언트 `pkg/brave`(Brave Search API, 읽기 전용) |
| `cli/client` | `client-cli` | [cli/client/docs/design.md](../cli/client/docs/design.md) | 새로 만듦(2026-11-04, curl 대체) |
| `cli/cloudflare` | `cloudflare-cli` | [cli/cloudflare/README.md](../cli/cloudflare/README.md) | `go-cloudflare-cli` main `d71d081`에서 subtree로 옮김(이력 보존) |
| `cli/docker` | `docker-cli` | [cli/docker/docs/design.md](../cli/docker/docs/design.md) | 새로 만듦(2026-11-04) — 설치된 `docker`를 감싼다 |
| `cli/dooray` | `dooray-cli` | [cli/dooray/docs/design.md](../cli/dooray/docs/design.md) | `go-dooray-cli` main `d007f96`에서 subtree로 옮김, `02ee288`까지 동기화 |
| `cli/ga4` | `ga4-cli` | [cli/ga4/README.md](../cli/ga4/README.md) | `go-ga4-cli` main `7d2f6bb`에서 subtree로 옮김(이력 보존) |
| `cli/git` | `git-cli` | [cli/git/docs/design.md](../cli/git/docs/design.md) | `go-git-cli` main `d79367d`에서 subtree로 옮김(이력 보존), `97f173c`까지 동기화 |
| `cli/github` | `github-cli` | [cli/github/docs/design.md](../cli/github/docs/design.md) | `go-github-cli` main `7b3a0c4`에서 subtree로 옮김(이력 보존), `0c277cc`까지 동기화 |
| `cli/gitlab` | `gitlab-cli` | [cli/gitlab/docs/design.md](../cli/gitlab/docs/design.md) | `go-gitlab-cli` main `f3e09eb`에서 subtree로 옮김(이력 보존), `fa76409`까지 동기화 |
| `cli/google` | `google-cli` | [cli/google/docs/design.md](../cli/google/docs/design.md) | 새로 만듦(2026-12-10) — 클라이언트 `pkg/google`(표준 라이브러리만), OAuth 루프백+PKCE |
| `cli/grafana` | `grafana-cli` | [cli/grafana/docs/design.md](../cli/grafana/docs/design.md) | `go-grafana-cli` main `a7c5566`에서 subtree로 옮김(이력 보존), `fff64ff`까지 동기화 |
| `cli/kafka` | `kafka-cli` | [cli/kafka/docs/design.md](../cli/kafka/docs/design.md) | `go-kafka-cli` main `2bec785`에서 subtree로 옮김(이력 보존), `8243068`까지 동기화 |
| `cli/mariadb` | `mariadb-cli` | [cli/mariadb/docs/design.md](../cli/mariadb/docs/design.md) | `go-mariadb-cli` `a62c2c6`에서 옮김. 클라이언트·가드 `pkg/mariadb`는 `go-integrations-sdk` `4b7ffb0`(태그 없음, 로컬 브랜치 `feat/mariadb-sdk`는 지웠다)에서 옮김 |
| `cli/msgraph` | `m365-cli` | [cli/msgraph/docs/design.md](../cli/msgraph/docs/design.md) | 새로 만듦(2026-12-10, 하이브 #818a449b). 클라이언트 `pkg/msgraph`(표준 라이브러리만) |
| `cli/quality` | `quality-cli` | [cli/quality/README.md](../cli/quality/README.md) | `go-quality-cli` main `090e8b7`에서 subtree로 옮김(이력 보존), `a0aaa30`까지 동기화 |
| `cli/slack` | `slack-cli` | [cli/slack/docs/design.md](../cli/slack/docs/design.md) | `go-slack-cli` main `f2360b4`에서 subtree로 옮김(이력 보존), `73f3b52`까지 동기화 |
| `cli/sonar` | `sonar-cli` | [cli/sonar/README.md](../cli/sonar/README.md) | `go-sonar-cli` main `edfb63b`에서 subtree로 옮김(이력 보존) |
| `cli/sqlite` | `sqlite-cli` | [cli/sqlite/docs/design.md](../cli/sqlite/docs/design.md) | 새로 만듦(2026-11-04, [docs/tasks/20261104-guard-and-new-clis.md](tasks/20261104-guard-and-new-clis.md) 3단계). 가드·클라이언트 `pkg/sqlite`(순수 Go 드라이버 `modernc.org/sqlite`) |
| `cli/telegram` | `telegram-cli` | [cli/telegram/docs/design.md](../cli/telegram/docs/design.md) | 새로 만듦(2026-12-10, 하이브 할일 #3f30f553). 클라이언트 `pkg/telegram`(봇 API HTTPS + 계정 API gotd/td) |
| `cli/terraform` | `terraform-cli` | [cli/terraform/docs/design.md](../cli/terraform/docs/design.md) | 새로 만듦(2026-11-04) — 설치된 `terraform`을 감싼다. 계획: [docs/tasks/20261104-guard-and-new-clis.md](tasks/20261104-guard-and-new-clis.md) |
| `cli/weather` | `weather-cli` | [cli/weather/docs/design.md](../cli/weather/docs/design.md) | 새로 만듦(2026-12-10, 하이브 #8db1d750) — 클라이언트 `pkg/openmeteo`(Open-Meteo, 키 없음·읽기 전용) |
| `cli/youtube` | `youtube-cli` | [cli/youtube/README.md](../cli/youtube/README.md) | `go-youtube-cli` main `49c0b13`에서 subtree로 옮김(이력 보존), `157ae9b`까지 동기화 |
