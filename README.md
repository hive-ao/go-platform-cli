# go-gitlab-cli

Self-hosted GitLab(REST API v4, v18.10.3 기준)을 대상으로 프로젝트 생성·수정, Merge Request, 댓글을 터미널에서 관리하는 CLI다. 사람이 직접 쓰는 대화형 모드와, n8n·Claude Code 같은 자동화 도구가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

자세한 설계는 [`docs/design.md`](docs/design.md)를 참고한다.

## 빌드 및 설치

```bash
./build.sh
```

- macOS Apple Silicon: `cp ./dist/gitlab-cli-darwin-arm64 /usr/local/bin/gitlab-cli`
- macOS Intel: `cp ./dist/gitlab-cli-darwin-amd64 /usr/local/bin/gitlab-cli`

## 설정

설정 파일 기본 경로는 `~/.gitlab-cli/config.yaml`이며, `--config` 플래그로 다른 경로를 지정할 수 있다. [`config.yaml.example`](config.yaml.example)을 복사해 사용한다.

우선순위: `CLI 플래그 > GITLAB_CLI_* 환경변수 > config.yaml`

## 사용법

```bash
gitlab-cli --help

# 프로젝트 생성/수정
gitlab-cli project create my-service --group my-org
gitlab-cli project update my-org/my-service --visibility internal

# MR 조회/생성/수정/종료/삭제
gitlab-cli mr list --project my-org/my-service
gitlab-cli mr create --project my-org/my-service -t "feat: 기능 추가" -s feature/x -b main
gitlab-cli mr close --project my-org/my-service 42

# 댓글 조회/생성/수정/삭제
gitlab-cli comment list --project my-org/my-service 42
gitlab-cli comment create --project my-org/my-service 42 -b "LGTM"
```

대상 프로젝트는 `--project` 플래그 또는 `GITLAB_CLI_PROJECT` 환경변수로 지정한다.

## AI 에이전트 모드

`--agent` 플래그(또는 `GITLAB_CLI_AGENT_MODE=true`, `config.yaml`의 `agent.enabled: true`)를 주면 확인 프롬프트·`$EDITOR` 없이 JSON으로만 결과를 출력해 n8n, Claude Code 같은 자동화 도구에서 호출하기 적합하다.

```bash
gitlab-cli mr list --project my-org/my-service --agent
echo $?   # 0=성공, 2=인증 오류, 3=권한 없음, 4=리소스 없음, 5=입력 오류, 6=네트워크 오류
```

성공/오류 JSON 구조는 [`docs/design.md`](docs/design.md#ai-에이전트-모드)를 참고한다.
