# release.yml을 잡 하나로 합쳐 Actions 컴퓨트를 줄인다

목적: 정식 배포 한 번의 Actions 잡 수를 1개로 줄인다. 원문 할일 #6315e9cc(논의 세션, 사람 승인).
구조·결정: [docs/design.md](../design.md) 「결정」의 Actions 줄 — 이 문서는 그 위에서 할 일만 적는다.

## 요구(사람, 2026-11-05, 그대로)

- "github 액션 샤용량이 많아서 제한에 걸렸다. 액션은 정식 배포할때만 사용해라."
- "github actions 컴퓨트 사용을 최소화해라."
- 결정 답: 「채택 — go-platform-cli release.yml을 잡 하나로 합친다(바뀐 CLI만, 한 러너에서 4개 타깃 교차 빌드, 같은 잡에서 공개 Release까지)」

## 지금 (`3f686ff` 기준)

- `release.yml`은 `plan` 잡 1 + 바뀐 CLI마다 `release` 매트릭스 잡 1(`max-parallel: 4`). CLI 18개가 다 바뀌면 19잡이고, 잡마다 checkout·setup-go·garble 준비·분 올림이 붙는다.
- 한 CLI 잡 안에서 4개 타깃(darwin·linux × arm64·amd64)을 **차례로** 빌드한다.
- 같은 빌드·점검 루프가 `release.yml`과 `scripts/release/local-public.sh`에 두 벌 있다.
- 캐시: `setup-go`(그 CLI `go.sum` 하나 기준) + garble 바이너리. garble 자체 빌드 캐시(`~/.cache/garble`)는 캐시하지 않는다.

## 결정 (계획자 판단, 사람이 뒤집으면 바꾼다)

1. **잡은 `release` 하나.** `plan.sh`를 같은 잡의 첫 단계로 부르고, 나온 `targets`를 셸 루프로 돈다. 변경 판정·버전·`REPAIR_CHECK` 규칙은 그대로.
2. **CLI 하나의 실패가 나머지를 막지 않는다.** CLI마다 vet·test → 빌드·점검 → 태그 → 비공개 Release → 공개 Release를 하고, 실패하면 그 CLI만 건너뛰고 다음으로 간다. 잡은 끝에 실패한 CLI 목록을 `$GITHUB_STEP_SUMMARY`에 적고 하나라도 실패면 실패로 끝난다. 다시 돌리기는 `workflow_dispatch`(CLI 하나) 또는 다음 main push의 `REPAIR_CHECK`가 맡는다 — `rerun --failed`가 전체를 다시 도는 일이 없다.
3. **CLI 순서는 차례로, 타깃 4개는 병렬.** 같은 CLI의 4개 타깃 빌드를 동시에 돌린다(ubuntu-latest 4 vCPU). 병렬 수는 환경 변수(기본 4)로 줄일 수 있게 한다. CLI끼리 병렬은 하지 않는다 — GitHub API 5xx(2026-11-04 첫 실행)와 로그 뒤섞임 때문이다.
4. **빌드·점검은 스크립트 하나로.** `scripts/release/build.sh <name>`(4개 타깃 일반·garble 빌드 + `check-strings.sh` + linux/amd64에서 `output-diff`)를 만들고 `release.yml`과 `local-public.sh`가 같이 부른다. 두 벌인 루프를 없앤다.
5. **캐시**: `setup-go`의 `cache-dependency-path`를 `cli/*/go.sum`·`pkg/*/go.sum`으로 넓혀 모듈·GOCACHE를 CLI 사이에 공유한다. garble 바이너리 캐시는 유지하고 garble 빌드 캐시(`GARBLE_CACHE`, 기본 `~/.cache/garble`)를 `actions/cache`로 더한다(키: garble 버전·Go 버전·`go.sum`들 해시, `restore-keys`로 앞부분 일치).
6. **무거운 garble 빌드는 로컬에서 끝낸다** — 고치고 확인하는 반복은 `build.sh`를 로컬에서 돌려 끝내고, Actions에는 정식 배포 한 번만 보낸다. 규칙은 `docs/design.md` Actions 줄에 계획자가 적었다(이 문서와 같은 커밋).
7. `ci.yml`(수동 실행)은 이번 범위가 아니다.

## 작업

1. `scripts/release/build.sh` — 새 파일. 결정 4. `clis.tsv`에서 bin·gogarble·heavy를 읽고, 출력 디렉터리는 인자나 환경 변수로 받는다(`release.yml`은 `dist/`, `local-public.sh`는 `dist/local/<name>`).
2. `scripts/release/local-public.sh` — 빌드 루프를 `build.sh` 호출로 바꾼다. Release 올리기 부분은 그대로.
3. `.github/workflows/release.yml` — 결정 1·2·3·5. 머리 주석의 순서·비용 설명을 새 구조로 고친다.
4. `docs/design.md` 디렉터리 트리의 `release.yml` 설명이 바뀐 구조와 다르면 한 줄 고친다(계획자가 결정 6 줄은 이미 고쳤다).
5. `CHANGELOG.md`·`changelog/20261105.md`(또는 그날 파일).

## 완료 기준

- `actionlint`가 `release.yml`에 오류 없이 통과한다.
- 로컬에서 `scripts/release/build.sh <CLI>`가 4개 일반·garble 바이너리와 점검을 끝낸다(작은 CLI 하나 + `aws` 하나). `plan_test.sh`·`check-strings_test.sh`가 통과한다.
- `release.yml`에 잡이 하나뿐이다. Actions로 확인하려고 돌리지 않는다 — 첫 실전은 다음 정식 릴리스.
- `make build vet test` 통과, 커밋 `chore: release.yml을 잡 하나로 합침`까지.

## 다음 정식 릴리스 뒤 (계획자가 확인해 원문 #6315e9cc 메모에 적는다)

- 잡 수(1)와 걸린 분, aws 빌드 시간(garble 캐시 적중 여부).

## 범위 밖

- go-platform-cli 「Dependency Graph」(자동 의존성 제출)가 꺼졌는지 확인 — 다음 push 뒤 계획자가 GitHub 설정을 조회한다.
- 다른 저장소 워크플로.

## 진행 상태

- [x] 구현 — `scripts/release/build.sh`·`publish-one.sh`·`publish.sh`, `release.yml` 잡 하나, `local-public.sh`가 `build.sh` 호출. 로컬 확인: git(4개 대상 1분 3초)·aws, `plan_test.sh`·`check-strings_test.sh`, shellcheck·actionlint. Actions로는 돌리지 않았다 — 첫 실전은 다음 정식 릴리스.
