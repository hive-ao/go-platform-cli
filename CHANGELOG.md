# CHANGELOG

## 2026-07-13

프로젝트명을 `mgit` → `git-cli`로 변경하고, `config.yaml` 그룹 순회 방식을 `--baseDir` 자동 탐색으로 전환, Cobra 기반 구조로 재작성. 보호 브랜치(main/master/develop) 대상 강제/삭제 push 차단 가드 추가, 이후 `reset --hard`/`clean -f`/`branch -D` 같은 위험한 로컬 명령까지 차단 범위 확장. `go-mcp-server`의 `git-mcp` 연동을 위해 `gitlab-cli`/`dooray-cli`와 동일한 `--agent`/`--json` 모드 추가. GitLab CI를 신설(build+publish) — 태그 push 시 GitLab Package Registry에 바이너리를 발행해 `git-mcp`가 소스 없이 받아 쓸 수 있게 함. 상세: [changelog/20260713.md](changelog/20260713.md)
