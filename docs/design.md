# Design — mgit (Multi Git)

## 운영 환경 및 제약

- macOS CLI 도구. 전역 설치형 (`/usr/local/bin/gg`).
- Go 1.24+.
- git이 시스템 PATH에 설치되어 있어야 한다.

## 목적

여러 git 프로젝트에 동일한 git 명령을 일괄 실행한다.  
기존 shell script(`git.sh`) 방식은 기능 추가 시마다 분기가 늘어난다.  
`gg`는 실제 git 명령을 그대로 받아 각 프로젝트에 전달하는 pass-through 구조로 이를 해결한다.

## 컴포넌트 역할

| 컴포넌트 | 역할 | 상태 |
|----------|------|------|
| `cmd/main.go` | 진입점. 설정 로드 → 명령 분기 | 미완성 |
| `internal/config` | YAML 설정 파일 파싱, 탐색 | 미완성 |
| `internal/runner` | git 명령 실행, clone 내장 명령 | 미완성 |

## 데이터 흐름

```
사용자 입력 (gg <args>)
    │
    ▼
cmd/main.go
    ├── config 로드 (탐색 순서: -c 플래그 → ./gg.yaml → ~/.config/gg/config.yaml)
    ├── args[0] == "clone" → runner.Clone()
    └── 그 외              → runner.RunAll(args)
                                │
                                ▼
                    각 프로젝트 디렉토리에서
                    git <args> 순차 실행
                    출력: ">>> project-name\n" + stdout/stderr
```

## 설정 파일 구조

```yaml
base_url: "https://gitlab.frefins.link/frefins/"
workspace: "."          # 프로젝트 디렉토리 기준 경로 (기본값: 설정 파일 위치)
disable_push: true      # clone 시 push remote를 no_push로 자동 설정 (기본값: true)
projects:
  - react-app_rental
  - react-app
```

- `workspace` 기준으로 `projects` 하위 디렉토리를 찾는다.
- `disable_push: true`면 `gg clone` 완료 후 각 repo에 `git remote set-url --push origin no_push` 자동 실행.

## 명령 처리 방식

### pass-through (기본)

`gg <args>` → 각 프로젝트에서 `git <args>` 실행.

`args[0]`이 내장 명령이 아니면 무조건 pass-through. 새 git 서브커맨드가 생겨도 수정 불필요.

### clone (유일한 내장 명령)

git clone은 repo가 없는 상태에서 URL이 필요하기 때문에 pass-through 불가.  
`base_url + project-name + ".git"` 으로 URL을 조합해 clone.  
`disable_push: true`면 clone 직후 push 차단.

## push 차단 설계

`disable_push: true` 시, clone 후 아래 명령을 자동 실행한다.

```
git remote set-url --push origin no_push
```

push 시도 시 git 자체가 거부한다. 도구 레벨의 인터셉트 없이 git URL 레벨에서 차단.

이미 clone된 repo에 소급 적용하려면 pass-through를 사용한다.

```
gg remote set-url --push origin no_push
```

## 비자명한 설계 결정

- **내장 명령을 clone 하나로 제한**: git.sh에서 `disable-push`, `set-remote`, `pull --force` 등을 별도 명령으로 구현했으나, 이는 모두 실제 git 명령으로 표현 가능하다. 내장 명령을 최소화해 도구가 git의 변화에 종속되지 않도록 한다.
- **순차 실행**: 병렬 실행 시 출력이 섞여 가독성이 낮아진다. 순차 실행으로 `>>> project-name` 헤더와 출력이 1:1 대응된다.
- **설정 탐색 순서 (프로젝트 로컬 우선)**: `./gg.yaml` → `~/.config/gg/config.yaml` 순서로 탐색한다. 프로젝트마다 다른 설정을 사용할 수 있다.
