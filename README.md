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
```

> `project`/`mr`/`comment` 서브커맨드는 아직 구현 중이다. 진행 상황은 [`docs/work-20260702.md`](docs/work-20260702.md)를 참고한다.
