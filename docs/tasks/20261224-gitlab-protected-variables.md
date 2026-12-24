# gitlab-cli — 그룹·인스턴스 CI 변수, Protected 바꾸기, 보호 태그

할일 #0f31acc6. 상태: 계획 끝, 구현 전.

운영 키를 작업 브랜치에서 빼려면 변수를 Protected로 바꾸고 정식 태그를 보호해야 한다. 지금 gitlab-cli에는 그 명령이 없다. 변수 값은 어떤 출력에도 나오면 안 된다.

## 확인한 사실

코드(이 저장소, go-gitlab v0.108.0):

- `internal/cli/cliutil/debug.go`는 응답 본문을 그대로 찍고 접속 토큰만 가린다. 그래서 `project variable list --debug`는 변수 값을, `project trigger list|create --debug`는 트리거 토큰을 보인다. 코드로 읽은 것이고 값을 찍어 보지는 않았다.
- `project variable list`는 첫 100개만 읽는다. 결과 형식 `variableResult`(값 없음)는 `project` 패키지 안에만 있다.
- go-gitlab에 `GroupVariables`·`InstanceVariables`·`ProtectedTags`가 있다. 수정 옵션의 `Value`는 포인터에 `omitempty`라 주지 않으면 요청에 없다.
- `UpdateGroupVariableOptions`에는 `Filter`가 없다. 프로젝트 쪽에는 있다. 인스턴스 변수에는 scope가 없다.

GitLab 소스(인스턴스 변수·보호 태그는 v19.5.0, 그룹 변수는 master의 `lib/api/group_variables.rb`):

- 그룹·인스턴스 수정의 `value`는 optional이고, 보낸 칸만 바꾼다(`declared_params(include_missing: false)`).
- 같은 KEY가 여럿인데 `filter` 없이 그룹 변수를 고치면 어느 것이 바뀔지 정해지지 않는다. 오류도 나지 않는다.
- 보호 태그의 권한 기본값은 Maintainer(40)다. 이미 있는 이름이면 422다.
- 세 목록 모두 페이지로 나뉜다.

조회 API로 본 것: 대상 서버는 19.5.11이고 이 PC의 토큰은 관리자다.

실제 서버에 수정 요청을 보내 보지는 않았다.

## 정한 것

### 1. `--debug` 가리기 (먼저)

- 고치는 곳은 `debug.go` 하나다. 찍는 글만 바꾸고 명령이 받는 본문은 그대로 둔다.
- 응답이 JSON이면 배열과 안쪽 객체까지 보고 아래 값을 `[REDACTED]`로 바꾼다.
  - 이름이 `token`이거나 `_token`으로 끝나는 문자열 칸 — 어느 응답이든
  - `value` — 경로에 `/variables`가 있는 응답, 그리고 `key`와 `variable_type`이 함께 있는 객체
- 경로에 `/variables`·`/triggers`·`/pipeline_schedules`가 있는데 JSON으로 풀지 못하면 본문 대신 생략했다는 글과 바이트 수만 찍는다.
- 그 밖의 응답은 지금처럼 찍는다.

### 2. 변수 명령

| 명령 | 하는 일 |
|---|---|
| `group variable list <group>` | 그룹 변수 목록 |
| `instance variable list` | 인스턴스 변수 목록(관리자 토큰) |
| `project variable protect <group/project> <KEY> [--environment-scope <s>] [--off]` | Protected만 켠다. `--off`면 끈다 |
| `group variable protect <group> <KEY> [--environment-scope <s>] [--off]` | 〃 |
| `instance variable protect <KEY> [--off]` | 〃 (scope 없음) |

- 목록 칸은 지금의 `project variable list`와 같다(키·종류·Protected·Masked·Raw·scope). 인스턴스는 scope를 빼고 보인다. 기존 프로젝트 목록까지 셋 다 끝 페이지까지 읽는다.
- 결과 형식과 바꾸기 절차는 새 패키지 `internal/cli/civar`에 하나만 둔다. `variableResult`도 거기로 옮긴다.
- `protect`의 절차:
  1. 목록을 끝까지 읽어 KEY를 찾는다. 없으면 오류.
  2. 같은 KEY가 여럿인데 `--environment-scope`가 없으면 바꾸지 않고, 있는 scope를 알려 주며 끝낸다. 하나뿐이면 그 scope를 쓴다.
  3. 이미 원하는 상태면 요청을 보내지 않고 「그대로」로 알린다.
  4. `protected`만 보낸다. 프로젝트는 `Filter`, 그룹은 요청 쿼리에 `filter[environment_scope]`를 붙인다.
  5. 응답의 scope·종류·Masked·Raw·값을 앞의 것과 메모리에서 견준다. 다르면 달라진 칸 이름만 적어 오류로 끝낸다.
- 되돌릴 수 있는 변경이라 `pkg/guard`를 걸지 않는다. 확인 프롬프트도 없다(`project variable set`과 같다).

### 3. 보호 태그 명령

- `project protected-tag list <group/project>` — 이름 패턴과 만들 수 있는 권한.
- `project protected-tag add <group/project> <패턴> --create-level no_one|developer|maintainer` — 권한은 꼭 받는다. 모르는 값은 요청 전에 거절한다.
- 같은 이름이 이미 있고 권한도 같으면 요청 없이 「그대로」로 알린다. 권한이 다르거나 사용자·그룹 지정이 섞여 있으면 바꾸지 않고 지금 규칙을 보이며 오류로 끝낸다.
- 해제 명령은 만들지 않는다.

## 고칠 파일

- `cli/gitlab/internal/cli/cliutil/debug.go`와 시험
- `cli/gitlab/internal/cli/civar/`(새로), `cli/gitlab/internal/cli/instance/`(새로), `cli/gitlab/internal/cli/root.go`
- `cli/gitlab/internal/cli/project/variable.go`·`project.go`·`protected_tag.go`(새로), `cli/gitlab/internal/cli/group/group.go`·`variable.go`(새로)와 시험
- `cli/gitlab/README.md`(명령 표·되돌리기 표·`--debug`), `cli/gitlab/docs/design.md`(구조·`--debug` 절·명령 목록), `cli/gitlab/skills/gitlab-cli/SKILL.md`, `CHANGELOG.md`, `changelog/<작업한 날>.md`

## 완료 기준

- 시험: 변수 목록·한 건·수정, 트리거, 예약 파이프라인 응답의 값과 토큰이 디버그 출력에 없다. 키 이름과 상태 코드는 보이고, 명령이 받은 본문은 원래와 같다.
- 시험: 100개를 넘는 목록이 프로젝트·그룹·인스턴스에서 모두 나온다.
- 시험: `protect` 요청 본문에 `protected`만 있고 `value`가 없다. 그룹 요청에 scope 필터가 실린다.
- 시험: KEY가 여러 scope에 있으면 요청 없이 끝난다. 이미 같은 상태여도 요청이 없다. 응답의 다른 칸이 달라지면 오류이고, 오류 글에 값이 없다.
- 시험: 보호 태그 추가가 같은 규칙이면 요청이 없고, 권한이 다르면 바꾸지 않는다.
- 이 PC에서 새로 빌드한 바이너리로 그룹 변수·인스턴스 변수·보호 태그 목록이 실제로 나온다. 세 명령에 `--debug`를 붙인 출력은 화면에 띄우지 않고 시험으로 갈음한다.
- `make build vet test` 통과.

빌드는 `cli/gitlab`에서 `go build -o dist/gitlab-cli-dev ./cmd/`로 한다. `build.sh`는 설치본을 덮어쓰므로 쓰지 않는다.

## 범위 밖

- 실제 변수·태그 설정 바꾸기, 설치본 바꾸기, 릴리스와 버전 올리기.
- 수정 요청이 실제 서버에서도 값을 그대로 두는지는 이 할일에서 확인하지 못한다. 처음 쓰는 쪽이 중요하지 않은 변수 하나로 먼저 확인한다.
