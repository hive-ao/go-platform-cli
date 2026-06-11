# mgit — Multi Git

여러 git 프로젝트에 동일한 git 명령을 일괄 실행하는 CLI 도구.

## 기능

- **pass-through**: 실제 git 명령을 그대로 입력하면 설정된 모든 프로젝트에 실행
- **일괄 clone**: 설정 파일의 `base_url` 기반으로 전체 프로젝트 clone
- **push 자동 차단**: `disable_push: true` 설정 시 clone 후 push 자동 차단

## 설치

```bash
# 빌드
./build.sh

# Apple Silicon
cp dist/mgit-darwin-arm64 /usr/local/bin/mgit
chmod +x /usr/local/bin/mgit

# Intel
cp dist/mgit-darwin-amd64 /usr/local/bin/mgit
chmod +x /usr/local/bin/mgit
```

> Gatekeeper 경고 시: `xattr -dr com.apple.quarantine /usr/local/bin/mgit`

## 설정 파일

`mgit.yaml` (프로젝트 로컬) 또는 `~/.config/mgit/config.yaml` (전역)

서로 다른 `base_url`/`workspace`를 가진 프로젝트 묶음을 `groups` 배열로 관리한다:

```yaml
groups:
  - name: fe
    base_url: "https://gitlab.example.com/frontend/"
    workspace: "/path/to/frontend"
    disable_push: true   # clone 시 push 자동 차단 (기본값: true)
    projects:
      - project-a
      - project-b

  - name: be
    base_url: "https://gitlab.example.com/backend/"
    workspace: "/path/to/backend"
    projects:
      - service-a
```

`name`은 `-g <name>` 옵션으로 특정 그룹만 실행할 때 사용한다.

### 단일 그룹 형식 (간단한 경우)

`groups` 없이 최상위에 바로 작성하면 이름 없는 단일 그룹으로 동작한다:

```yaml
base_url: "https://gitlab.example.com/mygroup/"
workspace: "."       # 프로젝트 디렉토리 기준 경로
disable_push: true   # 기본값: true
projects:
  - project-a
  - project-b
```

설정 파일 탐색 순서: `-c <path>` 플래그 → `./mgit.yaml` → `~/.config/mgit/config.yaml`

## push 차단 / 해제

`disable_push: true`로 clone하면 `git remote set-url --push origin no_push`가 적용되어 push가 차단된다.

차단을 해제하려면 `pushurl` 설정을 제거한다. 제거하면 fetch URL(`origin`)을 push에도 그대로 사용하므로, 프로젝트마다 URL이 달라도 동일 명령으로 일괄 적용 가능:

```bash
mgit config --unset remote.origin.pushurl
```

이미 차단되지 않은 프로젝트는 `error: no such key` 메시지가 출력되지만 무시해도 된다.

> **특정 브랜치만 차단하고 싶다면** (예: `main`, `develop`): git 로컬 설정으로는 강제할 수 없다. GitLab Protected Branches(서버 설정)를 사용한다.

## 사용법

```bash
# git 명령 pass-through (모든 프로젝트에 동일하게 실행)
mgit pull
mgit fetch origin
mgit status
mgit log --oneline -5
mgit checkout main
mgit reset --hard
mgit clean -fd
mgit remote set-url --push origin no_push

# 내장 명령
mgit clone                      # base_url 기반으로 전체 프로젝트 clone

# 설정 파일 명시
mgit -c /path/to/mgit.yaml pull
mgit -c ./config-fe.yaml clone

# 특정 그룹만 실행 (groups[].name 기준)
mgit -g fe pull
mgit -g be clone
```

## 출력 예시

```
>>> project-a
Already up to date.

>>> project-b
From https://gitlab.example.com/mygroup/project-b
  abc1234..def5678  main -> origin/main
Updating abc1234..def5678
Fast-forward
```

## 설정 파일 경로

| 경로 | 설명 |
|------|------|
| `./mgit.yaml` | 프로젝트 로컬 설정 (우선순위 높음) |
| `~/.config/mgit/config.yaml` | 전역 설정 |

## 소스에서 빌드

```bash
git clone ...
cd go-git-cli
go mod tidy
./build.sh
```

Go 1.24+ 필요.
