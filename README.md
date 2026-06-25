# go-dooray-cli

두레이 업무를 CLI 로 등록·수정하는 로컬 도구.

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
| `dooray.host` | Dooray API 베이스 URL (https://api.dooray.com) | ✓ |
| `dooray.token` | API 토큰 (`tenantId:apiToken` 형식) | ✓ |

설정 파일 탐색 순서: `-c 플래그` → `./config.yaml` → `~/.config/dooray-cli/config.yaml`

## 사용법

```bash
go-dooray-cli [-c config.yaml] <command> [flags] <md-file>
```

### 업무 등록

```bash
go-dooray-cli post --project DEV docs/feat-login.md
```

### 업무 수정

```bash
go-dooray-cli put --project DEV --id 42 docs/feat-login.md
```

## MD 파일 형식

첫 번째 `# 제목` 줄이 업무 제목이 되고, 파일 전체 내용이 본문으로 전송된다.

```markdown
# 로그인 기능 구현

## 배경
...
```
