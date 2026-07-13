# Design — git-cli

## 운영 환경 및 제약

- macOS CLI 도구. 전역 설치형 (`~/.local/bin/git-cli`, `build.sh`가 자동 설치).
- Go 1.24+.
- git이 시스템 PATH에 설치되어 있어야 한다.

## 목적

여러 git 저장소에 동일한 git 명령을 일괄 실행한다.
실제 git 명령을 그대로 받아 각 저장소에 전달하는 pass-through 구조로, 새 git 서브커맨드가 생겨도 도구를 수정할 필요가 없다.

`clone`만 예외다. 로컬에 없는 저장소는 파일시스템 탐색으로 찾을 수 없기 때문에, `clone`에 한해 설정 파일(`base_url` + 프로젝트 목록)을 사용한다.

## 컴포넌트 역할

| 컴포넌트 | 역할 | 상태 |
|----------|------|------|
| `cmd/main.go` | 진입점. `cli.Execute()` 위임 | 완료 |
| `internal/cli` | Cobra 루트 커맨드 + `clone` 서브커맨드. 플래그 정의, 에러/종료 코드 처리 | 완료 |
| `internal/discover` | `--baseDir`(절대/상대/glob) 하위에서 git 저장소 자동 탐색 | 완료 |
| `internal/config` | `clone` 전용 YAML 설정 파일 파싱, 그룹 정규화, 그룹 필터링 | 완료 |
| `internal/runner` | git 명령 실행(pass-through), clone 실행 | 완료 |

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
    └── internal/runner.RunAll(repos, args)
              │
              ▼
        발견된 각 저장소 디렉터리에서 git <args> 순차 실행
        출력: ">>> <repo 상대경로>\n" + stdout/stderr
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
```

## `--baseDir` 자동 탐색 (`internal/discover`)

- 입력값은 절대경로/상대경로/glob 패턴을 모두 허용한다. `~` 접두사는 홈 디렉터리로 확장한다.
- `filepath.Glob`으로 전개하며, 매칭이 없으면 에러.
- 매칭된 각 경로에 대해:
  - 그 경로 자체가 git 저장소(`.git` 디렉터리 존재)면 그 경로 자체를 대상으로 추가.
  - 아니면 바로 아래 하위 폴더만 순회해 `.git`이 있는 폴더를 대상으로 추가한다. 더 깊이 재귀하지 않는다.
- 결과 목록은 중복 제거 후 경로순으로 정렬한다. 하나도 찾지 못하면 에러로 종료한다.

## `config.yaml` 구조 (`clone` 전용)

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

## 설정 파일 경로 (`clone` 전용)

- 기본 경로: `~/.git-cli/config.yaml`
- `--config <path>` 플래그로 오버라이드 가능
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
