# CHANGELOG

## 2026-11-04
- 릴리스 자동화: main push 때 `release.yml`이 다음 버전 태그(feat→minor, 그 밖 patch)를 달고 비공개 Release와 garble 난독화 빌드본의 공개 Release(`PUBLIC_RELEASE_REPO`의 `gitlab-cli/vX.Y.Z`)를 올린다. 올리기 전 문자열 점검·JSON 대조. `ci.yml`의 `release` 잡·태그 트리거 삭제. 상세는 `changelog/20261104.md`.
- `check-strings.sh` 수정 — 키가 3줄 이상이면 놓치던 fail-open을 막고, 걸린 값은 로그에 남기지 않고 건수만 알림.

## 2026-11-03
- `pipeline create --input KEY=VALUE`·`--input-json KEY=<JSON>` 추가 — GitLab spec:inputs 지정(문자열/형 그대로). 상세는 `changelog/20261103.md`

## 2026-10-26
- `project trigger list|create` 추가 — 트리거 토큰 조회(뒤 4자리만)·생성(`--out` 0600 파일, 에이전트 모드는 필수)
- `project variable list|set` 추가 — CI 변수 조회·등록(`--value|--value-file`, `--masked·--protected·--raw·--type·--environment-scope`), 값은 출력하지 않음

## 2026-10-24
- `pipeline schedule update --unset-var KEY` 추가 — 스케줄 변수 떼기(삭제 정책 예외, `--var`로 되붙임 가능)
- go-integrations-sdk pkg/gitlab v0.13.0으로 올림 — go.work 없이 빌드(ArchiveProject 의존)
- `pipeline schedule list|view|create|update|run` 추가 — 스케줄 조회·생성·수정(cron·ref·inputs·변수)·즉시 실행(run은 확인 프롬프트)
- `project ci view|update <group/project>` 추가 — CI/CD 설정 조회·수정(`--pipeline-variables-minimum-override-role` 등)

## 2026-10-20
- `project view` 출력에 `archived` 필드 추가(human 출력은 `Archived:` 줄)
- `project archive·unarchive <group/project>` 추가 — 읽기 전용 전환·해제(데이터 유지). SDK 의존성을 `pkg/gitlab v0.12.4` → `v0.13.0`(`ArchiveProject`·`UnarchiveProject`)으로 갱신
- `pipeline create --ref <branch|tag> [--var KEY=VALUE]` 추가 — ref로 새 파이프라인 실행(확인 프롬프트, --yes/--agent로 skip)

## 2026-10-17
- `pipeline test-report`가 `/test_report` 대신 요약 엔드포인트(`/test_report_summary`)를 읽는다 — JUnit 아티팩트가 만료되면 0이 나오던 문제. 출력 키는 그대로. SDK 의존성을 `pkg/gitlab v0.12.3` → `v0.12.4`(`GetPipelineTestReportSummary`)로 갱신
- `pipeline test-report <id>` 커맨드 신설 — JUnit 테스트 리포트 합계·스위트별 개수 조회(리포트 없으면 0건). SDK 의존성을 `pkg/gitlab v0.12.0` → `v0.12.3`(`GetPipelineTestReport`)으로 갱신. 상세는 `changelog/20261017.md`

## 2026-10-10
- 연결 프로필(--profile·GITLAB_CLI_PROFILE·config profile list) 추가 — 호스트 여럿 지원, 기존 설정 파일 호환

## 2026-09-10

- `pipeline job play <job-id>` 커맨드 신설 — manual job(`when: manual`)을 실행한다. SDK(`pkg/gitlab`)의 `PlayJob`(2026-08-09 추가)이 이미 있었는데 이 CLI만 옮기지 않은 채 방치돼 있었다 — `gitlab-mcp`에서 "play가 없다"는 질문이 나와 발견했다. SDK 버전은 이미 최신(`v0.12.0`)이라 별도 갱신 없이 커맨드만 추가했다.

## 2026-08-11

- SDK 의존성을 `pkg/gitlab v0.11.1` → `v0.12.0`으로 갱신(breaking). `ApplyProtectedBranches`/`ApplyWebhooks`에 스킵/덮어쓰기 모드 파라미터가 추가되어 `project update`의 `applyExtras`가 기존 동작(브랜치=덮어쓰기, webhook=스킵)을 그대로 유지하도록 모드를 명시적으로 전달하게 갱신했다. go-devopsman의 GitLab 설정 표준 프로필 일괄 적용에 모드 선택 기능을 추가하는 과정에서 SDK가 함께 고쳐졌다 — 이 CLI 쪽 동작 변화는 없음.

## 2026-07-26

- `milestone`/`search`/`commit`/`release` 커맨드 신설, `mr`/`issue`에 `time`/`events` 서브커맨드 추가, `file tree` 추가. `mr create`/`update`의 `--assignee`가 다중 지정 가능한 `StringSlice`로 변경(breaking), `--reviewer`/`--milestone-id` 신규. SDK 의존성을 `pkg/gitlab v0.10.0` → `v0.11.0`으로 갱신. 상세 내용은 `changelog/20260726.md` 참고.
- `cliutil.FormatError()` 추가 — 401/403 에러 메시지에 필요한 토큰 스코프·발급 경로 안내를 직접 덧붙인다(human/`--agent` 모드 공통, `gitlab-mcp`에도 자동 반영). 스코프 안내 로직은 SDK의 `pkg/gitlab.ExplainAPIError()`(`v0.11.1`)로 이동하고 CLI는 설정 파일 경로만 덧붙이도록 정리했다.

## 2026-07-22

- 파이프라인/job 재시도·취소·로그 조회 커맨드 신설 — `pipeline retry`/`pipeline cancel`, `pipeline job`을 독립 서브그룹으로 재구성(`job view`/`job list`/`job retry`/`job cancel`/`job trace` 신설, 기존 `pipeline job <id>`/`pipeline jobs <id>`는 각각 `job view`/`job list`로 이동 — 파괴적 변경). SDK 의존성을 `pkg/gitlab v0.8.0` → `v0.10.0`으로 갱신

## 2026-07-20

- `project update --apply-config` 플래그 신설 — 이미 생성된 프로젝트에도 `create`와 동일하게 config의 `visibility`/`default_branch`/`settings.*`를 반영할 수 있게 함(개별 플래그로 재오버라이드 가능). `--group`/`--readme` 등 생성 전용·부수효과가 큰 항목은 영향받지 않음
- `project update`가 존재하지 않는 `default_branch`로 인해 전체 실패하던 버그 수정 — GitLab이 400을 반환하며 `visibility`/`settings.*`/`protected_branches`/`webhooks`/`variables`까지 통째로 반영되지 않던 문제. 이제 브랜치 존재 여부를 먼저 확인해 없으면 경고 후 해당 필드만 건너뛰고 나머지는 그대로 적용

## 2026-07-15

- `mr view`/`issue view`가 본문(description)을 반환하지 않던 버그 수정 — `list`와 공유하던 결과 구조체에 애초에 해당 필드가 없었음. `list`는 기존처럼 요약만 유지

## 2026-07-13

- `mr reopen`/`mr approve`/`mr merge` 커맨드 신설 — 이 저장소가 원래부터 갖고 있지 않던 공백을 SDK가 먼저 채운 뒤(v0.7.0) 대응 커맨드로 반영. `mr merge`는 되돌릴 수 없어 `mr close`와 동일한 확인 프롬프트 패턴(`--yes`) 적용
- `pipeline` 패키지 신설 — `list`/`view`/`jobs`/`job` 조회 전용 커맨드(트리거/재시도/취소 없음)
- SDK(`pkg/gitlab`) 의존성을 `v0.4.0` → `v0.7.0`으로 갱신
- `project.variables` config 신설 — `project create`/`update`가 CI/CD 변수를 `protected_branches`/`webhooks`처럼 선언적으로 적용(SDK `pkg/gitlab v0.8.0`의 `ApplyVariables` 반영). 새 프로젝트에 CI/CD 배포 토큰 등록을 깜빡해 파이프라인이 실패하는 문제를 막기 위해 추가
- GitLab CI에 `publish` 스테이지 추가 — 태그 push 시 GitLab Package Registry에 바이너리를 발행해 `gitlab-mcp`가 소스 없이 받아 쓸 수 있게 함

## 2026-07-12

- `internal/cli/issue`의 순수 로직 함수(`parseIID`/`projectPathFromIssue`/`newIssueResult`/`newCommentResult`/`summarize` 등) 단위 테스트 추가
- `label list`/`view`/`create`/`update` 커맨드 신설 (프로젝트 라벨 + 그룹 라벨). `label delete`는 항상 거부
- SDK(`pkg/gitlab/label.go`) 의존성을 `v0.3.0` → `v0.4.0`으로 갱신

## 2026-07-11

- `issue list`/`view`/`create`/`update`/`close`/`reopen` 커맨드 신설 (`mr`와 동일한 구조)
- `issue comment list`/`create`/`update` 서브커맨드 신설 (이 저장소 첫 2단계 중첩 커맨드)
- `comment` 패키지의 `bodyFromEditor()`를 `cliutil.BodyFromEditor()`로 공용화
- SDK 의존성을 `v0.1.0` → `v0.3.0`으로 갱신 (이슈 API 추가분 반영)

## 2026-07-09

- `internal/api`를 제거하고 외부 SDK(`go-integrations-sdk/pkg/gitlab`)로 전환
- SDK 삭제 미제공 정책에 따라 `comment delete`/`discussion delete` 커맨드 제거
- `internal/cache`(username/그룹 ID 캐시) 제거 — SDK 구조상 캐시 지점을 가로챌 수 없어짐
- `.gitlab-ci.yml`에 private module 인증(`before_script`) 추가

## 2026-07-02

- 프로젝트 초기 세팅: `go.mod`, `cmd/main.go` + `internal/cli/root.go`(글로벌 플래그, `--help`), `build.sh`, `.gitlab-ci.yml`(build 스테이지만), `config.yaml.example`
- 설정/API/출력 기반: `internal/config`(우선순위 병합 로드), `internal/api`(GitLab 클라이언트 생성), `internal/output`(human/json/yaml 포매터) 구현 및 테스트 추가
- `project create`/`project update` 커맨드 구현. 루트 커맨드 에러 출력 중복 버그 수정
- `mr list`/`view`/`create`/`update`/`close`/`delete` 커맨드 구현. project/mr가 공유하는 플래그 헬퍼를 `internal/cli/cliutil`로 분리
- `comment list`/`create`/`update`/`delete` 커맨드 구현. `$EDITOR` 연동, 확인 프롬프트 공용화(`cliutil.Confirm`), 에이전트 모드에서 프롬프트/에디터 자동 비활성화
- AI 에이전트 모드 완성: JSON 성공/오류 래핑(`cliutil.WriteResult`/`PrintAgentError`), exit code 매핑(0~6), `Execute()`가 exit code를 직접 반환하도록 변경
- `build.sh`가 `~/.local/bin`에 자동 설치하도록 변경(`sudo` 불필요). `--help`에서 내부 플래그셋 사용법이 잘못 출력되던 버그 수정
- `project list`/`project view` 조회 커맨드 추가 (`mr`/`comment`는 이미 조회 커맨드가 있었음)
- `project.protected_branches`/`project.webhooks` config 지원 추가 — `project create`/`update` 시 go-gitlab-clone과 동일한 로직으로 브랜치 보호·webhook을 적용
- 버그 수정: `agent.output_format`/`suppress_prompts`/`exit_on_error`가 실제로는 어디서도 읽히지 않는 죽은 필드였음을 발견해 제거. `agent`는 이제 `enabled`만 있고, 에이전트 모드는 `output.format` 설정과 무관하게 항상 JSON 고정
- 실 GitLab 인스턴스(frefins.link)에 프로젝트 생성 테스트 완료. `project delete` 커맨드를 추가했지만 항상 거부하도록 구현(저장소 전체 삭제는 웹 UI에서만). JSON 출력에서 `>` 등이 `>`로 이스케이프되던 것도 수정
- `mr diff` 커맨드 추가 — MR 변경 파일·diff 조회. `diff_refs`(sha 3개) 포함 출력으로 인라인 댓글 워크플로우 지원
- `discussion create` 커맨드 추가 — MR diff 특정 파일·줄에 GitLab 인라인 코드리뷰 댓글 게시. `diff_refs`는 내부 자동 조회
- 기능 문서 작성(`docs/feat-code-review.md`), README 업데이트(코드리뷰 워크플로우 예시 추가)
- `discussion delete` 커맨드 추가 — MR 인라인 댓글(discussion) 삭제
- `discussion list` / `discussion resolve` 커맨드 추가 — 인라인 댓글 목록 조회 및 해결 처리
- `file get` 커맨드 추가 — 저장소 파일 전체 내용 조회 (`--ref`로 브랜치·커밋 SHA 지정)
- `mr list`가 `--project` 없이 `--group`(또는 config의 `project.default_group`)으로 그룹 전체 MR을 조회할 수 있도록 개선. 결과에 `PROJECT` 필드 추가
- README.md 사용법을 전체 25개 커맨드 표 + 예시로 재정리 (그동안 `project list`/`view`, `mr view`/`update`/`delete`, `comment update`/`delete`, `discussion delete`, `mr list --group`이 누락돼 있었음)
- `internal/cache` 패키지 추가 — `--assignee`/`--group` 조회(username/그룹 경로 → ID)를 `~/.gitlab-cli/cache.json`에 host-scoped·TTL 24시간으로 캐시해 매 실행마다 나가던 API 호출을 줄임
- `project update --group`으로 프로젝트를 다른 그룹으로 이동 가능. `group list`/`create`/`update` 커맨드 신설, `group delete`는 `project delete`와 동일하게 커맨드는 존재하되 항상 거부
- README.md에 "⚠️ 삭제 기능 안내" 섹션 신설 — 커맨드별 되돌릴 수 있는지/확인 프롬프트 여부/위험 범위를 표로 정리, `--agent` 모드의 확인 프롬프트 자동 생략 위험성 명시. `docs/design.md`에도 동일한 위험도 표 추가
- `mr delete`를 `project delete`/`group delete`와 동일하게 "커맨드는 있지만 항상 거부"로 전환하고 `mr close` 사용을 안내. 더 이상 쓰이지 않는 `internal/api.DeleteMergeRequest`와 관련 타입 제거
- `build.sh`가 설치 후 `~/.gitlab-cli/config.yaml`이 없으면(대화형 실행 시) 호스트·토큰만 물어 최소 설정 파일을 자동 생성. `config.yaml.example`의 protected_branches/webhooks 예시값은 복사하지 않음(의도치 않은 적용 방지)
