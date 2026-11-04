# CHANGELOG

## 2026-11-04

릴리스 자동화: main push 때 `release.yml`이 다음 버전 태그를 달고 비공개 Release와 garble 난독화 빌드본의 공개 Release(`PUBLIC_RELEASE_REPO`의 `git-cli/vX.Y.Z`)를 올린다. 올리기 전 문자열 점검·일반↔garble JSON 대조. `ci.yml`의 `release` 잡·태그 트리거 삭제. 문자열 점검이 키를 놓치거나 걸린 값을 로그에 남기던 결함, 없는 파일을 통과시키던 결함 수정. 상세: [changelog/20261104.md](changelog/20261104.md)

## 2026-08-03

`--baseDir`를 `--path`로 개명하고, `repo add`/`repo remove`/`repo list`로 저장소 등록 목록(`~/.git-cli/repos.yaml`)을 관리하는 기능을 추가 — `--path` 없이 실행하면 등록된 저장소 전체가 기본 대상이 된다. 터미널 출력 헤더를 `>>> <repo>`에서 `📁 <경로> | ⎇ <브랜치>`로 변경, 브랜치 조회는 `.git/HEAD` 파일을 직접 읽는 방식으로 전환(에이전트 모드 JSON은 변경 없음). 상세: [changelog/20260803.md](changelog/20260803.md)

## 2026-08-02

`build.sh`가 로컬 설치 단계에서 아키텍처뿐 아니라 OS까지 감지하도록 수정 — WSL/Linux에서 실행해도 실행 가능한 바이너리가 설치된다. PATH 안내 문구도 실제로 없을 때만 출력하도록 변경. 상세: [changelog/20260802.md](changelog/20260802.md)

## 2026-07-13

프로젝트명을 `mgit` → `git-cli`로 변경하고, `config.yaml` 그룹 순회 방식을 `--baseDir` 자동 탐색으로 전환, Cobra 기반 구조로 재작성. 보호 브랜치(main/master/develop) 대상 강제/삭제 push 차단 가드 추가, 이후 `reset --hard`/`clean -f`/`branch -D` 같은 위험한 로컬 명령까지 차단 범위 확장. `go-mcp-server`의 `git-mcp` 연동을 위해 `gitlab-cli`/`dooray-cli`와 동일한 `--agent`/`--json` 모드 추가. GitLab CI를 신설(build+publish) — 태그 push 시 GitLab Package Registry에 바이너리를 발행해 `git-mcp`가 소스 없이 받아 쓸 수 있게 함. 상세: [changelog/20260713.md](changelog/20260713.md)
