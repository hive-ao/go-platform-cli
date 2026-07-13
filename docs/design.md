# Design — git-cli

## 운영 환경 및 제약

- macOS CLI 도구. 전역 설치형 (`~/.local/bin/git-cli`, `build.sh`가 자동 설치).
- Go 1.24+.
- git이 시스템 PATH에 설치되어 있어야 한다.
- GitLab CI(`.gitlab-ci.yml`, 2026-07-13 신설)는 build/publish 2개 스테이지 — 사설 SDK 의존이 없어 다른 CLI들과 달리 GOPRIVATE/deploy token `before_script`가 필요 없다. publish는 태그(`v*`) push 시에만 동작해 darwin arm64/amd64 바이너리를 GitLab Package Registry(Generic package `git-cli`)에 올린다 — `go-mcp-server`의 `git-mcp`가 이 저장소 소스를 체크아웃하지 않고 바이너리만 받아 쓸 수 있도록 하기 위해서다(`go-github-cli`에 먼저 적용한 패턴과 동일).

## 목적

여러 git 저장소에 동일한 git 명령을 일괄 실행한다.
실제 git 명령을 그대로 받아 각 저장소에 전달하는 pass-through 구조로, 새 git 서브커맨드가 생겨도 도구를 수정할 필요가 없다.

`clone`만 예외다. 로컬에 없는 저장소는 파일시스템 탐색으로 찾을 수 없기 때문에, `clone`에 한해 설정 파일(`base_url` + 프로젝트 목록)을 사용한다.

## 컴포넌트 역할

| 컴포넌트 | 역할 | 상태 |
|----------|------|------|
| `cmd/main.go` | 진입점. `cli.Execute()` 위임 | 완료 |
| `internal/cli` | Cobra 루트 커맨드 + `clone` 서브커맨드. 플래그 정의, 에러/종료 코드 처리, `--agent` 모드 분기 | 완료 |
| `internal/cli/cliutil` | 에이전트 모드 JSON 봉투 인코딩(`WriteAgentSuccess`/`PrintAgentError`) | 완료 |
| `internal/discover` | `--baseDir`(절대/상대/glob) 하위에서 git 저장소 자동 탐색 | 완료 |
| `internal/config` | `clone` 전용 YAML 설정 파일 파싱, 그룹 정규화, 그룹 필터링, 보호 브랜치 목록 로드 | 완료 |
| `internal/runner` | git 명령 실행(pass-through), clone 실행, 보호 브랜치 강제/삭제 push 및 위험한 로컬 명령 차단, 에이전트 모드용 결과 캡처 | 완료 |

## 데이터 흐름

### pass-through (기본, 대부분의 git 명령)

```
사용자 입력 (git-cli [--baseDir path] <git-args...>)
    │
    ▼
internal/cli (root RunE)
    ├── clone 서브커맨드로 라우팅되지 않은 모든 입력이 여기로 옴
    ├── internal/discover.Find(baseDir)
    │     ├── baseDir를 glob 전개 (절대/상대/glob 모두 허용)
    │     ├── 매칭된 경로 자체가 .git 이면 그 경로가 저장소
    │     └── 아니면 바로 아래 하위 폴더 중 .git 있는 것들이 저장소 (1단계, 비재귀)
    ├── internal/config.LoadProtectedBranches(~/.git-cli/config.yaml)
    │     └── 기본값(main/master/develop) + 설정 파일의 protected_branches
    └── internal/runner.RunAll(repos, args, protectedBranches)
              │
              ▼
        저장소별로 force/delete push 여부 + 대상 브랜치,
        위험한 로컬 명령(reset --hard/clean -f/branch -D) 여부 + 대상 브랜치를 확인해
        보호 브랜치면 그 저장소만 건너뛰고 차단 메시지 출력,
        아니면 git <args> 순차 실행
        --agent 없음: 출력 ">>> <repo 상대경로>\n" + stdout/stderr (터미널 스트리밍)
        --agent 있음: RunAllAgent가 저장소별 결과를 모아 JSON 봉투로 stdout에 출력(스트리밍 없음)
```

### clone (설정 파일 필요, 유일한 내장 서브커맨드)

```
사용자 입력 (git-cli clone [--config path] [-g name])
    │
    ▼
internal/cli (clone RunE)
    ├── config 경로 결정: --config 플래그 → 없으면 ~/.git-cli/config.yaml
    ├── internal/config.Load(path)
    ├── -g <name> 지정 시 → internal/config.Filter(groups, name)
    └── internal/runner.Clone(groups)
              │
              ▼
        선택된 각 그룹의 각 프로젝트를
        base_url + project + ".git" 으로 clone
        disable_push: true면 clone 직후 push 차단
        --agent 없음: ">>> <project>\n" 출력(터미널 스트리밍)
        --agent 있음: CloneAgent가 프로젝트별 결과를 모아 JSON 봉투로 출력
```

## `--baseDir` 자동 탐색 (`internal/discover`)

- 입력값은 절대경로/상대경로/glob 패턴을 모두 허용한다. `~` 접두사는 홈 디렉터리로 확장한다.
- `filepath.Glob`으로 전개하며, 매칭이 없으면 에러.
- 매칭된 각 경로에 대해:
  - 그 경로 자체가 git 저장소(`.git` 디렉터리 존재)면 그 경로 자체를 대상으로 추가.
  - 아니면 바로 아래 하위 폴더만 순회해 `.git`이 있는 폴더를 대상으로 추가한다. 더 깊이 재귀하지 않는다.
- 결과 목록은 중복 제거 후 경로순으로 정렬한다. 하나도 찾지 못하면 에러로 종료한다.

## 보호 브랜치 강제/삭제 push 및 위험한 로컬 명령 차단 (`internal/runner/pushguard.go`, `internal/runner/localguard.go`)

pass-through는 임의의 git 명령을 그대로 실행하지만, 예외가 있다: `main`/`master`/`develop`(기본값, `protected_branches`로 추가 가능)을 대상으로 한 다음 명령은 실행 자체를 거부한다. 확인 프롬프트가 아니라 완전 차단이며, `clone`처럼 예외적으로 특별 취급하는 명령이다.

- `push --force`(`-f`, `--force-with-lease`), `push --delete`(`-d`, `:<branch>` 삭제 구문) — `pushguard.go`
- `reset --hard` — `localguard.go`
- `clean -f`(`-fd`, `-fdx`, `--force` 등 force 플래그를 포함한 모든 조합) — `localguard.go`
- `branch -D`(`--delete --force`와 동일) — `localguard.go`

### 대상 브랜치 판별

- **push**(`pushTargetBranches`): `push` 뒤의 비-플래그 토큰을 remote/refspec으로 분리한다. refspec이 있으면(`origin main`, `origin --delete main`, `origin :main`, `origin +main`) 그 안에서 브랜치명을 뽑아낸다(`src:dst`는 `dst`, `:dst`는 `dst`, `+branch`는 `branch`). refspec이 없으면(`git-cli push --force`, `git-cli push origin --force`) 저장소별 **현재 브랜치**(`git rev-parse --abbrev-ref HEAD`)로 대체한다.
- **reset --hard / clean -f**: 두 명령 모두 브랜치명을 인자로 받지 않으므로, 저장소별 **현재 브랜치**를 그대로 대상으로 삼는다.
- **branch -D**: `push`/`reset`/`clean`과 달리 **인자로 주어진 브랜치명**(`branchDeleteTargets`)이 대상이다 — 현재 체크아웃된 브랜치 자체는 git이 이미 삭제를 거부하므로, 이 가드가 실제로 막는 상황은 "다른 브랜치에서 protected 브랜치를 `-D`로 지우는" 경우다.

### 공통 원칙

- 판별은 저장소마다 따로 이뤄진다. 여러 저장소를 한 번에 force-push하거나 `reset --hard`해도 실제로 대상 브랜치가 보호 브랜치인 저장소만 차단되고 나머지는 정상 실행된다(`runner.RunAll`이 저장소 루프 안에서 확인).
- 파서는 흔한 호출 형태만 정확히 처리한다(위 예시들). 애매해서 확신할 수 없는 경우는 차단하지 않고 통과시킨다 — 잘못 차단해 정상적인 pass-through 사용성을 해치는 것보다, 판별 가능한 위험한 경우만 확실히 막는 쪽을 택했다.
- `clean`은 `clean.requireForce`(기본 true)로 git 자체가 force 플래그 없는 호출을 이미 거부하고, `branch -d`(소문자)는 merge 안 된 브랜치 삭제를 git이 이미 거부한다 — 이 가드는 각각 force 플래그가 있을 때만 개입한다.
- 이 차단은 git-cli를 거쳤을 때만 적용된다. 저장소에서 직접 `git push --force`/`git reset --hard`를 실행하면 적용되지 않는다 — 원격 기준으로 강제하려면 GitLab Protected Branches를 함께 써야 한다.

## AI 에이전트 모드 (`--agent`, `internal/cli/cliutil`)

`--agent`(동반 `--json`은 별도 동작 없음 — 에이전트 모드는 항상 JSON을 출력하므로 존재만 소비)를 주면 확인 프롬프트 없이 JSON 봉투로 결과를 출력한다. `gitlab-cli`/`dooray-cli`가 이미 쓰는 것과 동일한 규약이다 — `go-mcp-server`의 `pkg/climcp.Run()`이 이 규약을 전제로 CLI를 서브프로세스 실행하므로, `git-mcp`에서 재사용하려면 git-cli도 규약을 맞춰야 했다(`go-mcp-server/docs/mcp-design.md`, 이 저장소의 `docs/work-20260713-2.md` 참고).

- 성공: `{"status":"success","data":...,"meta":{"total":N}}`
- 실패(명령 자체를 실행할 수 없음): `{"status":"error","error":{"code":"command_failed","message":"..."}}`

### envelope의 성공/실패 기준 — "명령 실행 가능 여부"와 "저장소별 결과"를 분리

git-cli는 한 번의 호출로 여러 저장소에 git 명령을 실행하므로, 일부 저장소만 실패하는 경우(네트워크 문제, 보호 브랜치 차단 등)가 흔하다. envelope의 `status`는 **명령 자체가 실행됐는지**만 나타낸다 — `--baseDir`에 해당하는 저장소를 못 찾음, git 미설치, config 파싱 실패 같은 경우에만 `status:"error"`. **저장소별 성공/실패는 `data` 배열 안의 각 항목**(`success`/`blocked` 필드)으로 표현하고, 일부 저장소가 실패해도 전체 envelope은 `status:"success"`로 반환한다. 이렇게 분리하지 않으면 `pkg/climcp.Run()`이 `status:"error"`일 때 `data`를 버리고 `AgentError`만 반환하므로, 저장소 일부만 실패해도 성공한 저장소의 결과까지 통째로 사라진다.

`RunAllAgent`가 반환하는 `RepoResult`:

```go
type RepoResult struct {
    Repo          string `json:"repo"`
    Success       bool   `json:"success"`
    Blocked       bool   `json:"blocked,omitempty"`
    BlockedBranch string `json:"blocked_branch,omitempty"`
    Stdout        string `json:"stdout,omitempty"`
    Stderr        string `json:"stderr,omitempty"`
}
```

`CloneAgent`가 반환하는 `CloneResult`:

```go
type CloneResult struct {
    Group        string `json:"group,omitempty"`
    Project      string `json:"project"`
    Cloned       bool   `json:"cloned"`
    Skipped      bool   `json:"skipped,omitempty"`
    PushDisabled bool   `json:"push_disabled,omitempty"`
    Stderr       string `json:"stderr,omitempty"`
}
```

두 함수 모두 `runGitCaptured`(기존 `runGit`과 나란히 추가, stdout/stderr를 터미널 대신 버퍼로 캡처)를 사용한다. 기존 `RunAll`/`Clone`(터미널 스트리밍 버전)은 그대로 유지된다 — 사람이 터미널에서 쓰는 기본 경로는 바뀌지 않는다.

### `--agent`/`--json` 플래그와 pass-through 인자 분리 (`splitAgentFlags`)

루트 커맨드는 `DisableFlagParsing: true`라서 pflag가 `--agent`/`--json`을 자동으로 소비하지 않는다. `pkg/climcp.Run()`은 호출자가 넘긴 args 뒤에 항상 `--agent --json`을 append하므로(예: `git-cli status --agent --json`), 이 두 토큰이 그대로 `git`에 전달되면 알 수 없는 플래그로 실패한다. `splitBaseDir` 다음 단계로 `splitAgentFlags`가 args 전체를 스캔해 `--agent`/`--json`을 제거하고 나머지를 실제 git 명령으로 넘긴다 — climcp가 항상 끝에 붙이지만 사용자가 앞쪽에 직접 쓸 수도 있어(`git-cli --agent status`) 위치 무관하게 스캔한다. 현재 git 최상위 명령에는 이 두 플래그가 없어 충돌 위험은 없다.

`clone` 서브커맨드는 `DisableFlagParsing`이 없어 pflag가 정상 동작하므로, 루트에 등록한 persistent flag(`--agent`)를 그대로 상속받아 `cmd.Flags().GetBool("agent")`로 읽는다.

### 명령 자체가 실패했을 때 (`cliutil.PrintAgentError`)

`--baseDir` 매칭 실패, git 미설치, config 파싱 실패처럼 개별 저장소 단위가 아니라 명령 실행 자체가 불가능한 경우, `cli.Execute()`가 에러 envelope을 stderr에 출력하고 exit 1로 종료한다. agent 모드 여부는 `resolveAgentMode()`가 `os.Args`에서 `--agent` 토큰 존재 여부를 미리 스캔해 판단한다 — Cobra가 최종적으로 pass-through(`DisableFlagParsing`)로 가든 `clone`(일반 파싱)으로 가든 `Execute()` 진입 시점에 한 번만 판단해 동일하게 적용하기 위해서다.

## `config.yaml` 구조

`~/.git-cli/config.yaml` 하나를 두 용도로 함께 쓴다: `groups`는 `clone`(과 `-g` 필터링)에, `protected_branches`는 pass-through의 보호 브랜치 목록(위 섹션)에 쓰인다. 두 필드는 서로 독립적이라 하나만 적어도 된다.

여러 그룹(서로 다른 base_url/workspace를 가진 프로젝트 묶음)을 하나의 파일에서 관리한다.

```yaml
groups:
  - name: fe
    base_url: "https://gitlab.frefins.link/frefins/"
    workspace: "/Volumes/Develop/workspace/frefins/frefins-frontend"
    disable_push: true
    projects:
      - react-app_rental
      - react-app

  - name: be
    base_url: "https://gitlab.other.com/other/"
    workspace: "/path/to/other-project"
    disable_push: true
    projects:
      - service-a
      - service-b
```

- `workspace` 기준으로 `projects` 하위 디렉토리를 찾는다. 상대 경로는 현재 작업 디렉토리 기준으로 절대 경로로 변환된다.
- `disable_push` 미지정 시 기본값 `true`. `git-cli clone` 완료 후 각 repo에 `git remote set-url --push origin no_push` 자동 실행.
- `name`은 `-g <name>` 필터링에 사용된다. 생략 가능하지만, 생략 시 해당 그룹은 `-g`로 선택할 수 없다.

### 단일 그룹 형식 (하위 호환)

`groups` 없이 최상위에 `base_url`/`workspace`/`disable_push`/`projects`만 있는 파일은 이름 없는 단일 그룹으로 취급한다.

```yaml
base_url: "https://gitlab.example.com/mygroup/"
workspace: "."
disable_push: true
projects:
  - project-a
  - project-b
```

## 설정 파일 경로

- 기본 경로: `~/.git-cli/config.yaml`
- `clone`은 `--config <path>` 플래그로 다른 경로를 지정할 수 있다.
- pass-through의 `protected_branches` 로드는 항상 기본 경로만 읽는다 — `--config`로 바꿀 수 없다. 루트 커맨드는 `DisableFlagParsing: true`라 `--config`를 pflag로 파싱하지 않기 때문에(위 "clone만 실제 Cobra 서브커맨드로 등록" 참고), pass-through 경로에서 플래그 파싱 충돌을 피하려고 의도적으로 오버라이드를 두지 않았다.
- (변경) 과거 `mgit`의 프로젝트 로컬 자동탐색(`./mgit.yaml` 우선 탐색)은 폐지했다 — `go-gitlab-cli`처럼 기본 경로 + `--config` 오버라이드 방식으로 통일

## 비자명한 설계 결정

- **pass-through는 설정 파일을 쓰지 않는다**: 과거(`mgit`)에는 pass-through도 `config.yaml`의 `groups`(workspace + projects 목록)를 순회했지만, 이는 새 저장소를 추가할 때마다 설정 파일을 갱신해야 하는 부담이 있었다. `--baseDir` 자동 탐색으로 바꿔 설정 없이 즉시 사용할 수 있게 했다. `clone`은 저장소가 로컬에 없어 탐색이 불가능하므로 예외로 남겼다.
- **`--baseDir` 1단계 스캔(비재귀)**: 더 깊이 재귀하면 저장소 내부의 서브모듈이나 우연히 중첩된 `.git`까지 잘못 탐지할 위험이 있다. 매칭 경로 자체 또는 바로 아래 하위 폴더까지만 확인해 탐색 범위를 예측 가능하게 유지한다. 더 깊은 구조가 필요하면 `--baseDir`에 glob 패턴을 조합해 명시적으로 지정한다.
- **`clone`만 실제 Cobra 서브커맨드로 등록**: 그 외 git 명령(`pull`, `status`, `log` 등)은 별도 서브커맨드로 등록하지 않고 루트 커맨드의 `RunE`에서 pass-through로 처리한다. Cobra의 기본 동작은 서브커맨드가 있는 루트에서 미등록 첫 인자를 "unknown command" 에러로 막기 때문에 `Args: cobra.ArbitraryArgs`로 그 검증을 끈다. 또한 pflag의 기본 파싱은 인자 순서와 무관하게 "-"로 시작하는 모든 토큰(`git log --oneline`의 `--oneline` 등)을 git-cli 자신의 플래그로 가로채므로, `DisableFlagParsing: true`로 끄고 맨 앞의 `--baseDir`만 직접 파싱한다. git이 새 서브커맨드나 플래그를 추가해도 이 도구는 수정이 필요 없다.
- **순차 실행**: 병렬 실행 시 출력이 섞여 가독성이 낮아진다. 순차 실행으로 `>>> <repo>` 헤더와 출력이 1:1 대응된다.
- **설정 파일 위치를 `go-gitlab-cli` 방식으로 통일**: 기본 경로(`~/.git-cli/config.yaml`) + `--config` 오버라이드만 지원하고, 프로젝트 로컬 자동탐색은 두지 않는다. `clone`은 사용 빈도가 낮고 명시적으로 실행하는 명령이라, 탐색 순서의 모호함보다 단일 기본 경로가 예측하기 쉽다.
- **`-g` 미일치 시 에러**: 조용히 전체 실행하거나 무시하면 사용자가 오타를 알아채기 어렵다. 그룹을 찾지 못하면 즉시 에러로 종료한다.
- **`internal/output` 포맷터 미도입**: pass-through 결과는 git stdout을 그대로 스트리밍하는 구조라 표/JSON 포맷팅 대상이 아니다. 필요해지면 그때 추가한다.
- **git 실행 파일 존재 여부를 실행 전에 확인**: `exec.Command("git", ...)`는 실행 파일이 없으면 `Start()` 단계에서 실패하는데, `runGit`은 그 에러를 버리고 성공/실패 `bool`만 반환한다. 이 확인 없이는 git이 설치되지 않은 환경에서 저장소마다 `>>> repo` 헤더만 찍히고 이유 없이 조용히 실패하는 것처럼 보인다. `runner.EnsureGitAvailable()`로 pass-through/clone 실행 전에 한 번 확인해, 설치 안내가 포함된 에러 메시지 하나로 즉시 종료한다.
- **보호 브랜치 강제/삭제 push 및 위험한 로컬 명령은 확인 프롬프트 없이 완전 차단**: 처음에는 로컬 전용 파괴적 명령(`reset --hard`, `clean -f` 등)의 blast radius가 실행한 사람의 로컬 작업 폴더로 국한되고 커밋된 것은 reflog로도 어느 정도 복구 가능하다는 이유로 push 차단만 두고 로컬 명령에는 별도 가드를 두지 않았다. 이후 재검토해 로컬 명령도 동일하게 차단하기로 했다(사용자 결정, 2026-07-13) — git-cli의 핵심 목적 자체가 **여러 저장소에 동일 명령을 한 번에 실행**하는 것이라, `--baseDir`로 수십 개 저장소를 대상으로 `reset --hard`를 잘못 실행하면 그중 보호 브랜치가 체크아웃된 저장소마다 로컬 미커밋 변경이 한꺼번에 날아간다 — 저장소 하나에서 직접 실행할 때보다 실수의 파급력이 크다는 점에서는 원격 force/delete push와 같은 성격이라고 판단했다. `branch -D`도 로컬 브랜치 참조 자체를 되돌리기 어렵게 지운다는 점에서 같은 범주로 묶었다.
- **보호 브랜치 목록은 기본값에 추가만 가능, 대체 불가**: `main`/`master`/`develop`은 설정 파일에 `protected_branches`를 비워도 항상 보호 대상이다. 실수로 설정 파일을 비우거나 오타를 냈을 때 보호가 조용히 풀리는 것을 막기 위함이다.
- **에이전트 모드 envelope의 `status`는 명령 실행 가능 여부만 나타낸다**: 저장소별 성공/실패는 `data` 배열 안에 담는다(위 "AI 에이전트 모드" 참고). 하나로 합쳐 일부 저장소 실패 시 `status:"error"`로 보고하면, `pkg/climcp.Run()`이 그 순간 `data`를 통째로 버려 성공한 저장소 결과까지 호출자에게 전달되지 않는다 — 여러 저장소를 한 번에 다루는 도구의 특성상 부분 실패가 예외가 아니라 흔한 상황이라는 점을 반영했다.
