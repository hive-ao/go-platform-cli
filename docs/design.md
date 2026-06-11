# Design — mgit (Multi Git)

## 운영 환경 및 제약

- macOS CLI 도구. 전역 설치형 (`/usr/local/bin/mgit`).
- Go 1.24+.
- git이 시스템 PATH에 설치되어 있어야 한다.

## 목적

여러 git 프로젝트에 동일한 git 명령을 일괄 실행한다.  
기존 shell script(`git.sh`) 방식은 기능 추가 시마다 분기가 늘어난다.  
`mgit`은 실제 git 명령을 그대로 받아 각 프로젝트에 전달하는 pass-through 구조로 이를 해결한다.

## 컴포넌트 역할

| 컴포넌트 | 역할 | 상태 |
|----------|------|------|
| `cmd/main.go` | 진입점. 설정 로드 → 그룹 필터링 → 명령 분기 | 완료 (기본 구조) / `-g` 옵션 작업 중 |
| `internal/config` | YAML 설정 파일 파싱, 탐색, 그룹 정규화 | 완료 (기본 구조) / `groups`+`name` 작업 중 |
| `internal/runner` | git 명령 실행, clone 내장 명령 | 완료 (기본 구조) / 그룹 순회로 변경 작업 중 |

## 데이터 흐름

```
사용자 입력 (mgit [-c config] [-g name] <args>)
    │
    ▼
cmd/main.go
    ├── config 로드 (탐색 순서: -c 플래그 → ./mgit.yaml → ~/.config/mgit/config.yaml)
    ├── -g <name> 지정 시 → 해당 이름의 그룹만 선택 (없으면 에러)
    ├── args[0] == "clone" → runner.Clone()
    └── 그 외              → runner.RunAll(args)
                                │
                                ▼
                    선택된 각 그룹의 각 프로젝트 디렉토리에서
                    git <args> 순차 실행
                    출력: ">>> project-name\n" + stdout/stderr
```

## 설정 파일 구조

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
- `disable_push` 미지정 시 기본값 `true`. `mgit clone` 완료 후 각 repo에 `git remote set-url --push origin no_push` 자동 실행.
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

## 명령 처리 방식

### pass-through (기본)

`mgit <args>` → 선택된 그룹의 각 프로젝트에서 `git <args>` 실행.

`args[0]`이 내장 명령이 아니면 무조건 pass-through. 새 git 서브커맨드가 생겨도 수정 불필요.

### clone (유일한 내장 명령)

git clone은 repo가 없는 상태에서 URL이 필요하기 때문에 pass-through 불가.  
그룹별 `base_url + project-name + ".git"` 으로 URL을 조합해 clone.  
그룹의 `disable_push: true`면 clone 직후 push 차단.

## 그룹 필터링 (`-g`)

```bash
mgit pull          # 전체 그룹의 모든 프로젝트
mgit -g fe pull    # name이 "fe"인 그룹만
mgit -g be clone   # name이 "be"인 그룹만 clone
```

- `-g` 미지정 → 전체 그룹 실행.
- 일치하는 `name`이 없으면 에러로 종료.

## push 차단 설계

그룹의 `disable_push: true` 시, clone 후 아래 명령을 자동 실행한다.

```
git remote set-url --push origin no_push
```

push 시도 시 git 자체가 거부한다. 도구 레벨의 인터셉트 없이 git URL 레벨에서 차단.

이미 clone된 repo에 소급 적용하려면 pass-through를 사용한다.

```
mgit remote set-url --push origin no_push
```

차단 해제는 `pushurl` 설정을 제거하면 fetch URL을 그대로 사용한다.

```
mgit config --unset remote.origin.pushurl
```

특정 브랜치(`main`, `develop`)만 push를 막는 것은 git 로컬 설정으로 강제할 수 없다. GitLab Protected Branches(서버 설정)를 사용해야 한다.

## 비자명한 설계 결정

- **내장 명령을 clone 하나로 제한**: git.sh에서 `disable-push`, `set-remote`, `pull --force` 등을 별도 명령으로 구현했으나, 이는 모두 실제 git 명령으로 표현 가능하다. 내장 명령을 최소화해 도구가 git의 변화에 종속되지 않도록 한다.
- **순차 실행**: 병렬 실행 시 출력이 섞여 가독성이 낮아진다. 순차 실행으로 `>>> project-name` 헤더와 출력이 1:1 대응된다.
- **설정 탐색 순서 (프로젝트 로컬 우선)**: `./mgit.yaml` → `~/.config/mgit/config.yaml` 순서로 탐색한다. 프로젝트마다 다른 설정을 사용할 수 있다.
- **단일 그룹 하위 호환**: `groups` 배열 도입 이전의 평면 설정 파일(`base_url`/`projects`가 최상위)은 이름 없는 단일 그룹 1개로 변환해 처리한다. 기존 설정 파일을 수정하지 않아도 동작한다.
- **`-g` 미일치 시 에러**: 조용히 전체 실행하거나 무시하면 사용자가 오타를 알아채기 어렵다. 그룹을 찾지 못하면 즉시 에러로 종료한다.
