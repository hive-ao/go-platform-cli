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
│       ├── build.sh           ./dist 빌드 + ~/.local/bin 설치 — cli/<이름>에서 실행(개발용)
│       ├── README.md          그 CLI의 사용법
│       └── docs/design.md     그 CLI의 명령·출력 계약·결정
├── pkg/                       독립 모듈들
│   ├── agent/                 --agent JSON 봉투(성공·오류)·Meta
│   ├── guard/                 되돌릴 수 없는 명령의 허용 목록(~/.config/hive-cli/allow.yaml)
│   ├── rawapi/                범용 호출 `api` 명령 공용 — 메서드 게이트·값 노출 경로·경로 검사
│   ├── output/                표·JSON·YAML 출력
│   └── <이름>/                 새 CLI가 쓰는 API 클라이언트
├── .github/workflows/         ci.yml(수동 실행 — 모듈 순회 build·vet·test) · release.yml(잡 하나, 바뀐 CLI만 태그·Release)
├── scripts/release/           clis.tsv(CLI 목록) · plan.sh(대상·버전) · publish.sh → publish-one.sh(CLI마다 릴리스)
│                              · build.sh(4개 대상 일반·garble 빌드·점검) · local-public.sh(Actions 없이 공개 Release)
│                              · check-strings.sh(비밀 문자열 점검) · output-diff/<이름>.sh(일반↔garble 출력 대조) · *_test.sh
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
| SDK(go-integrations-sdk)에는 Delete를 두지 않는다 — 허용 목록으로 연 삭제는 CLI가 go-github·go-gitlab 클라이언트를 직접 부른다 | SDK 규칙 그대로 |
| 변경 로그는 저장소 루트 하나 | `hivectl commit --changelog`가 루트 `changelog/`에 쓴다. 항목 제목에 CLI 이름을 붙여 가른다 |
| 기존 go-*-cli는 `git subtree add`로 옮겼다(이력 보존). 그 뒤 이력 전체의 작성자를 `syaku@naver.com`으로 맞춰 다시 썼다(사람 결정 2026-11-04). 옛 저장소에 그 뒤 들어온 변경은 옛 diff를 `cli/<이름>`에 적용해 더했고, 2026-11-04 옛 저장소 main 병합을 멈춘 뒤 마지막으로 맞췄다(출처 커밋은 아래 「CLI 목록」). 이전용 스크립트(`scripts/migrate/`)는 이전이 끝나 지웠다 — git 이력에 있다 | 옛 저장소는 보관한다. 새 작업은 이 저장소에서만 한다. 계획: [docs/tasks/20261104-cli-consolidation.md](tasks/20261104-cli-consolidation.md) |
| `go.work`는 `go 1.26.2` | `go.work`의 `go` 줄은 모든 `use` 모듈의 `go` 줄 이상이어야 한다 — `cli/git`의 `go.mod`가 1.26.2다. 옛 CI도 1.26.x였다 |
| 비공개 태그 `cli/<이름>/vX.Y.Z`, 공개 태그 `<공개 접두>/vX.Y.Z`(`clis.tsv` prefix — 옛 저장소와 같다) | 모듈 경로가 `<저장소>/cli/<이름>`이라 Go가 그 접두로 태그를 찾는다. 공개 태그·자산 이름(`<바이너리>-<os>-<arch>`)이 같아 소비자는 바뀌지 않는다 |
| 태그는 `main` push 때 `release.yml`이 단다 — 마지막 태그 뒤 그 CLI 빌드 경로(`cmd/`·`internal/`·`go.mod`·`go.sum`, `clis.tsv` paths)가 바뀐 CLI만, feat → minor·그 밖 → patch. 태그가 아직 없으면 `clis.tsv` first(옛 저장소 마지막 태그의 다음) | 옛 go-*-cli release.yml 규칙 그대로, CLI별로. 바뀐 CLI만 빌드해야 비공개 저장소 Actions 분(무료 월 2,000분)을 넘지 않는다 |
| Actions는 배포할 때만 쓴다 — `release.yml`(main push)만 자동, `ci.yml`은 수동 실행. 배포는 **잡 하나**: `plan.sh`로 바뀐 CLI를 정하고, CLI마다 차례로(`publish.sh` → `publish-one.sh`) vet·test → 4개 대상 일반·garble 병렬 교차 빌드·문자열 점검·출력 대조(`build.sh`) → 다 통과해야 태그 → 비공개 Release → 같은 잡에서 공개 Release. 한 CLI가 실패해도 나머지는 계속하고 끝에 실패 목록을 요약에 적어 실패로 끝낸다 | 사람 결정 2026-11-05 "액션은 정식 배포할때만 사용해라", "github actions 컴퓨트 사용을 최소화해라". 비공개 저장소 무료 분이 바닥났다(원인: 11-04 aws 전체 난독화 릴리스 반복으로 aws만 약 700분, 릴리스 1회 91잡, `rerun --failed`가 182잡으로 불어남). 잡은 분 단위로 올림되고 준비(checkout·setup-go·garble)가 붙으므로 잡 수 자체를 줄인다 — 옛 구조는 1 + 바뀐 CLI × 5잡. 다시 돌리기는 `rerun --failed` 대신 workflow_dispatch(CLI 하나)나 다음 main push의 `REPAIR_CHECK`. 모듈·GOCACHE는 CLI 사이에 공유하고 garble 바이너리·garble 빌드 캐시를 유지한다. **무거운 garble 빌드(aws)는 Actions에서 시험하지 않는다** — 고치고 확인하는 반복은 로컬 `scripts/release/build.sh <CLI>`로 끝내고 Actions에는 정식 배포 한 번만 보낸다. Actions를 못 쓸 때 공개 Release는 `scripts/release/local-public.sh`로 사람이 올린다 |
| garble은 우리 코드만 난독화한다(`clis.tsv` gogarble `github.com/hive-ao/*` — CLI와 go-integrations-sdk) | 사람 결정 2026-11-04: "aws sdk 를 왜 난독화하는 거지? 그건 우리깨아닌데". 공개 OSS 의존성은 가릴 것이 없다. 전부 난독화하면 aws가 `aws-sdk-go-v2/service/ec2` 때문에 대상당 약 40분·메모리 약 12GB(2 코어·7GB 러너는 스왑 6G 필요, 옛 go-aws-cli `f4b9a4b` 방식) — 우리 코드만이면 로컬 약 2분. 14개 CLI 모두 우리 코드 경로가 garble 빌드에 남지 않고 출력 대조·문자열 점검 통과(로컬). `heavy` 열(자원 완화)은 전부 난독화가 다시 필요할 때를 위해 남긴다 |
| 비밀 문자열 점검은 `scripts/release/check-strings.sh` 한 벌 — 공통 패턴 + `clis.tsv` deny(CLI별) | 옛 저장소마다 다르게 고친 판(키 놓침·값 노출·없는 파일 통과)을 합쳤다. `check-strings_test.sh`가 그 결함들을 확인한다 |
| 문자열 점검은 1,000자 이상 무작위 영숫자 덩어리 안의 일치를 건너뛴다(건수만 notice) | garble 난독화 이름표(수십만 자)에서 `ghs_`+36자 모양이 우연히 생겼다(cloudflare-cli). 진짜 키는 일반 빌드에 평범한 문자열로 들어가 거기서 걸린다. 앞에 경계 문자를 요구하는 식으로 좁히지 않는다 — Go는 문자열을 구분자 없이 이어 둬 진짜 키 앞에도 영숫자가 붙는다 |

## 새 CLI를 더할 때

1. `cli/<이름>/`에 모듈을 만든다 — 구조는 위 표, 참고는 기존 `go-<이름>-cli`·`cli/mariadb`.
2. `go.work`의 `use`와 `Makefile`의 `CLIS`(클라이언트는 `PKGS`)에 같이 등록한다.
3. 클라이언트는 위 결정대로 — 태그 있는 SDK면 `require`, 없으면 `pkg/<이름>`을 만든다.
4. `cli/<이름>/docs/design.md`(계획자)·`cli/<이름>/README.md`를 둔다. 루트 `README.md` 목록에 한 줄.
5. 결과·오류 출력은 `pkg/output`·`pkg/agent`, 되돌릴 수 없는 명령은 `RunE` 맨 앞에서 `pkg/guard`(`guard.Check(<바이너리>, guard.Op(cmd.CommandPath()), <이유>)`)로 막는다. 문자열 오류 코드를 쓰면 막힌 명령은 `not_allowed`.
6. 릴리스 등록 — `scripts/release/clis.tsv`에 한 줄(바이너리·공개 접두·첫 버전·CLI별 금지 패턴), 접속 없이 도는 명령으로 일반↔garble 출력을 대조하는 `scripts/release/output-diff/<이름>.sh`. 빠지면 `ci.yml`이 실패한다.

## CLI 목록

| CLI | 바이너리 | 설계 | 출처 |
|---|---|---|---|
| `cli/aws` | `aws-ro-cli` | [cli/aws/README.md](../cli/aws/README.md) | `go-aws-cli` main `0669e72`에서 subtree로 옮김(이력 보존), `7bfcccf`까지 동기화 |
| `cli/client` | `client-cli` | [cli/client/docs/design.md](../cli/client/docs/design.md) | 새로 만듦(2026-11-04, curl 대체) |
| `cli/cloudflare` | `cloudflare-cli` | [cli/cloudflare/README.md](../cli/cloudflare/README.md) | `go-cloudflare-cli` main `d71d081`에서 subtree로 옮김(이력 보존) |
| `cli/docker` | `docker-cli` | [cli/docker/docs/design.md](../cli/docker/docs/design.md) | 새로 만듦(2026-11-04) — 설치된 `docker`를 감싼다 |
| `cli/dooray` | `dooray-cli` | [cli/dooray/docs/design.md](../cli/dooray/docs/design.md) | `go-dooray-cli` main `d007f96`에서 subtree로 옮김, `02ee288`까지 동기화 |
| `cli/ga4` | `ga4-cli` | [cli/ga4/README.md](../cli/ga4/README.md) | `go-ga4-cli` main `7d2f6bb`에서 subtree로 옮김(이력 보존) |
| `cli/git` | `git-cli` | [cli/git/docs/design.md](../cli/git/docs/design.md) | `go-git-cli` main `d79367d`에서 subtree로 옮김(이력 보존), `97f173c`까지 동기화 |
| `cli/github` | `github-cli` | [cli/github/docs/design.md](../cli/github/docs/design.md) | `go-github-cli` main `7b3a0c4`에서 subtree로 옮김(이력 보존), `0c277cc`까지 동기화 |
| `cli/gitlab` | `gitlab-cli` | [cli/gitlab/docs/design.md](../cli/gitlab/docs/design.md) | `go-gitlab-cli` main `f3e09eb`에서 subtree로 옮김(이력 보존), `fa76409`까지 동기화 |
| `cli/grafana` | `grafana-cli` | [cli/grafana/docs/design.md](../cli/grafana/docs/design.md) | `go-grafana-cli` main `a7c5566`에서 subtree로 옮김(이력 보존), `fff64ff`까지 동기화 |
| `cli/kafka` | `kafka-cli` | [cli/kafka/docs/design.md](../cli/kafka/docs/design.md) | `go-kafka-cli` main `2bec785`에서 subtree로 옮김(이력 보존), `8243068`까지 동기화 |
| `cli/mariadb` | `mariadb-cli` | [cli/mariadb/docs/design.md](../cli/mariadb/docs/design.md) | `go-mariadb-cli` `a62c2c6`에서 옮김. 클라이언트·가드 `pkg/mariadb`는 `go-integrations-sdk` `4b7ffb0`(태그 없음, 로컬 브랜치 `feat/mariadb-sdk`는 지웠다)에서 옮김 |
| `cli/quality` | `quality-cli` | [cli/quality/README.md](../cli/quality/README.md) | `go-quality-cli` main `090e8b7`에서 subtree로 옮김(이력 보존), `a0aaa30`까지 동기화 |
| `cli/slack` | `slack-cli` | [cli/slack/docs/design.md](../cli/slack/docs/design.md) | `go-slack-cli` main `f2360b4`에서 subtree로 옮김(이력 보존), `73f3b52`까지 동기화 |
| `cli/sonar` | `sonar-cli` | [cli/sonar/README.md](../cli/sonar/README.md) | `go-sonar-cli` main `edfb63b`에서 subtree로 옮김(이력 보존) |
| `cli/sqlite` | `sqlite-cli` | [cli/sqlite/docs/design.md](../cli/sqlite/docs/design.md) | 새로 만듦(2026-11-04, [docs/tasks/20261104-guard-and-new-clis.md](tasks/20261104-guard-and-new-clis.md) 3단계). 가드·클라이언트 `pkg/sqlite`(순수 Go 드라이버 `modernc.org/sqlite`) |
| `cli/terraform` | `terraform-cli` | [cli/terraform/docs/design.md](../cli/terraform/docs/design.md) | 새로 만듦(2026-11-04) — 설치된 `terraform`을 감싼다. 계획: [docs/tasks/20261104-guard-and-new-clis.md](tasks/20261104-guard-and-new-clis.md) |
| `cli/youtube` | `youtube-cli` | [cli/youtube/README.md](../cli/youtube/README.md) | `go-youtube-cli` main `49c0b13`에서 subtree로 옮김(이력 보존), `157ae9b`까지 동기화 |
