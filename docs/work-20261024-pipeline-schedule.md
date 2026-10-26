# pipeline schedule 커맨드와 project CI/CD 설정

**구현 완료 (2026-10-24).** 하이브 할일 #9b9a85b0. terraform-ephemeral-env E9에서 만료 스케줄을 입력 `job=expire`로
바꾸고 「Minimum role to use pipeline variables」를 `No one allowed`로 바꿔야 했는데, 스케줄 명령이 없고
`project update`가 CI 설정을 받지 않아 사람에게 넘겼다. 뒤에 gitlab-mcp가 이 명령을 감싼다.

## 요구

- 사람(2026-10-24 그대로): "개발하라고해라. 관련해서 github 도 없으면 해라고해라. 이건 되돌릴수있는 기능이다. 왜 구현하지 않았냐?"
- 끝(넘긴 계획자): ① 파이프라인 스케줄 목록·조회·생성·수정(cron·ref·입력 inputs·변수)·지금 실행 ② 프로젝트 CI/CD 설정
  (`ci_pipeline_variables_minimum_override_role` 포함) 조회·수정. `--agent` JSON 출력.

## 지금 (실측)

- `go.mod`의 `github.com/xanzy/go-gitlab v0.108.0`에 `PipelineSchedulesService`가 있다 — List/Get/Create/Edit/Run,
  스케줄 변수 Create/Edit. **`inputs` 필드는 없다**(스케줄 옵션·응답 구조체 모두).
- 같은 버전 `EditProjectOptions`·`Project`에 `restrict_user_defined_variables`는 있고
  **`ci_pipeline_variables_minimum_override_role`은 없다**.
- SDK(`go-integrations-sdk/pkg/gitlab`)는 둘 다 감싸지 않는다. `pipeline create`가 SDK를 건너 go-gitlab을 직접 부른 선례가 있다
  (`docs/work-20261020-pipeline-create.md`).
- 저장소는 삭제를 제공하지 않는다(README 「삭제·수정 제약 안내」).

## 결정 (계획자 판단)

1. **의존성은 올리지 않는다.** go-gitlab에 없는 필드(`inputs`, `ci_pipeline_variables_minimum_override_role`)는
   `client.NewRequest` + `client.Do`에 이 저장소의 요청·응답 구조체를 넣어 보낸다. `gitlab.com/gitlab-org/api/client-go`
   이전은 저장소 전체 import 교체라 이번 범위가 아니다. SDK도 고치지 않는다(SDK 태그 = 버전 올리기).
2. **스케줄은 `pipeline schedule` 하위 그룹**(`pipeline job`과 같은 모양) — `list` · `view <id>` · `create` · `update <id>` · `run <id>`.
   - `create`: `--ref`·`--cron`·`--description` 필수, `--cron-timezone`, `--active`, `--input KEY=VALUE`·`--var KEY=VALUE`(둘 다 `StringArray`,
     첫 `=`에서 나눔 — `pipeline create`의 파서를 재사용).
   - `update`: 준 플래그만 보낸다. `--input`은 그 이름만 넣거나 바꾼다. `--var`는 스케줄에 그 키가 있으면 수정, 없으면 생성.
   - `view`·`list`·`create`·`update` 결과에 inputs·variables가 보인다(`view`는 inputs를 위해 응답을 자체 구조체로 읽는다).
   - `run`은 남의 CI를 돌리므로 `pipeline create`처럼 확인 프롬프트, `--yes`/`--agent`면 건너뛴다.
   - **삭제 거의 없음** — 스케줄 삭제·input 제거(`destroy`)는 만들지 않는다(저장소 정책). 스케줄 변수 떼기만 `update --unset-var KEY`로 허용한다(설정 한 항목, `--var`로 되붙임 — 할일 #c6c6af04). 소유권 가져오기(take ownership)도 이번엔 없다.
3. **CI/CD 설정은 `project ci view <project>` · `project ci update <project>`.** `project update`에 섞지 않는다 —
   그쪽은 `--apply-config`(config.yaml 기본값 일괄 반영)가 붙어 있어 CI 필드가 섞이면 의도치 않게 덮인다.
   - 다루는 필드: `ci_pipeline_variables_minimum_override_role`(`no_one_allowed|developer|maintainer|owner`, 값 검증),
     `restrict_user_defined_variables`, `ci_config_path`, `build_timeout`(초), `ci_default_git_depth`. 준 플래그만 보낸다.
   - 조회·수정 둘 다 자체 구조체로 `projects/:id`를 읽고 쓴다.
4. 브랜치: 지금 체크아웃(`feat/pipeline-create`, 앞 기능들이 쌓인 브랜치)에 이어 커밋한다. `develop`이 없는 저장소다.
5. GitHub 쪽은 `go-github-cli` 계획자 몫으로 넘긴다 — GitHub Actions 스케줄은 워크플로 YAML(`on.schedule`)이라 API가 없고,
   대응하는 것은 저장소 Actions 설정(`actions/permissions`·workflow 토큰 기본 권한)이다.

## 작업 항목

- [x] `internal/cli/pipeline/schedule*.go` 신설 + `pipeline.go`에 등록
- [x] `internal/cli/project/ci*.go` 신설 + `project.go`에 등록
- [x] 단위 테스트 — 플래그 검증·요청 본문(inputs·override role) 구성
- [x] `README.md` 커맨드 표·사용 예, `docs/design.md` 「커맨드 개요」 pipeline·project 절, `skills/gitlab-cli/SKILL.md`
- [x] `CHANGELOG.md`, `changelog/20261024.md`

## 완료 기준

- `go build ./...` / `go vet ./...` / `go test ./...` 통과
- `--help`가 뜨고, 필수 플래그 누락·`--var BAD`·잘못된 role 값은 API 호출 전에 오류 봉투를 낸다
- 로컬 테스트 서버(httptest)로 create/update 요청 본문에 `inputs`와 `ci_pipeline_variables_minimum_override_role`이 실리는 것을 확인한다
- 실제 GitLab(frefins.link)에는 쓰기 호출을 하지 않는다

## 남은 것

- 릴리스: v0.7.0(PR #8 머지 77c3f2e, 2026-10-24). 설치본(`~/.local/bin/gitlab-cli`) 교체는 사람 몫
- gitlab-mcp가 새 명령을 감싸는 일은 그 저장소 몫(넘긴 계획자가 잇는다)
