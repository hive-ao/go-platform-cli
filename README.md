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

```yaml
base_url: "https://gitlab.example.com/mygroup/"
workspace: "."       # 프로젝트 디렉토리 기준 경로
disable_push: true   # clone 시 push 자동 차단 (기본값: true)
projects:
  - project-a
  - project-b
```

설정 파일 탐색 순서: `-c <path>` 플래그 → `./mgit.yaml` → `~/.config/mgit/config.yaml`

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
