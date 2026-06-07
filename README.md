# gg — Git Group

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
cp dist/gg-darwin-arm64 /usr/local/bin/gg
chmod +x /usr/local/bin/gg

# Intel
cp dist/gg-darwin-amd64 /usr/local/bin/gg
chmod +x /usr/local/bin/gg
```

> Gatekeeper 경고 시: `xattr -dr com.apple.quarantine /usr/local/bin/gg`

## 설정 파일

`gg.yaml` (프로젝트 로컬) 또는 `~/.config/gg/config.yaml` (전역)

```yaml
base_url: "https://gitlab.example.com/mygroup/"
workspace: "."       # 프로젝트 디렉토리 기준 경로
disable_push: true   # clone 시 push 자동 차단 (기본값: true)
projects:
  - project-a
  - project-b
```

설정 파일 탐색 순서: `-c <path>` 플래그 → `./gg.yaml` → `~/.config/gg/config.yaml`

## 사용법

```bash
# git 명령 pass-through (모든 프로젝트에 동일하게 실행)
gg pull
gg fetch origin
gg status
gg log --oneline -5
gg checkout main
gg reset --hard
gg clean -fd
gg remote set-url --push origin no_push

# 내장 명령
gg clone              # base_url 기반으로 전체 프로젝트 clone

# 설정 파일 명시
gg -c /path/to/gg.yaml pull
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

## 설정 파일

| 경로 | 설명 |
|------|------|
| `./gg.yaml` | 프로젝트 로컬 설정 (우선순위 높음) |
| `~/.config/gg/config.yaml` | 전역 설정 |

## 소스에서 빌드

```bash
git clone ...
cd go-git-cli
go mod tidy

./build.sh
```

Go 1.24+ 필요.
