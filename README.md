# go-dooray-cli

두레이 업무·위키를 CLI로 등록·수정하는 로컬 도구. AI가 문서를 작성하고 두레이에 등록하는 용도로 주로 사용한다.

## 빌드

```bash
./build.sh
```

`dist/` 에 arm64/amd64 바이너리 생성 후 현재 arch에 맞는 바이너리를 `/usr/local/bin/dooray-cli` 로 설치.

## 설정

`config.yaml.example` 을 복사해서 시작한다.

```bash
cp config.yaml.example config.yaml
```

| 키 | 설명 | 필수 |
|---|---|---|
| `dooray.host` | Dooray API 베이스 URL (예: `https://api.dooray.com`) | ✓ |
| `dooray.token` | API 토큰 (`tenantId:apiToken` 형식) | ✓ |
| `dooray.web` | 웹 UI 베이스 URL (예: `https://xxx.dooray.com`) — 설정 시 등록·수정 후 링크 출력 | |
| `dooray.registry` | 레지스트리 파일 경로 — 기본값: `~/.config/dooray-cli/registry.json` | |

설정 파일 탐색 순서: `-c 플래그` → `./config.yaml` → `~/.config/dooray-cli/config.yaml`

## 사용법

```bash
dooray-cli [-c config.yaml] [-r registry.json] <command> [flags] <md-file>
```

### 업무 등록

```bash
go-dooray-cli post --project DEV docs/feat-login.md
```

### 업무 수정

```bash
# --id 생략 시 레지스트리에서 자동 조회
dooray-cli put --project DEV docs/feat-login.md

# --id 직접 지정
dooray-cli put --project DEV --id 42 docs/feat-login.md
```

### 위키 페이지 등록

```bash
# 루트에 생성
dooray-cli wiki-post --project DEV docs/feat-login.md

# 특정 페이지 하위에 생성
dooray-cli wiki-post --project DEV --parent 3521165468947041024 docs/feat-login.md
```

### 위키 페이지 수정

```bash
# --id 생략 시 레지스트리에서 자동 조회
dooray-cli wiki-put --project DEV docs/feat-login.md

# --id 직접 지정
dooray-cli wiki-put --project DEV --id 3521165468947041024 docs/feat-login.md
```

### 레지스트리

`post`/`wiki-post` 실행 시 등록 정보를 `~/.config/dooray-cli/registry.json` 에 자동 저장한다.
이후 같은 파일을 `put`/`wiki-put` 할 때 `--id` 없이 실행하면 레지스트리에서 ID를 자동으로 찾는다.

레지스트리 위치 변경:

```bash
# -r 플래그
dooray-cli -r /path/to/registry.json post --project DEV docs/feat-login.md

# config.yaml
dooray:
  registry: /path/to/registry.json
```

## 출력

`dooray.web` 설정 시 등록·수정 완료 후 ID와 URL을 출력한다.

```
# 업무 등록 예
3521165468947041024
https://xxx.dooray.com/task/3521165468947041024

# 위키 페이지 등록 예
4071828729722696495
https://xxx.dooray.com/wiki/{wikiID}/4071828729722696495
```

## MD 파일 형식

첫 번째 `# 제목` 줄이 업무·위키 제목이 되고, 파일 전체 내용이 본문으로 전송된다.

```markdown
# 로그인 기능 구현

## 배경
...
```
