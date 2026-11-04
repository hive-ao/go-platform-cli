# 작업 계획: SDK 기능 확장에 맞춰 CLI 커맨드 추가

## 배경

`go-integrations-sdk/pkg/gitlab`에 MR 담당자·리뷰어 다중 지정/마일스톤/전역
검색/시간 추적/커밋 목록·비교·상태/변경 이력/저장소 트리/Releases가
추가됐다(SDK `pkg/gitlab/v0.11.0`, 2026-07-26). 이 CLI가 해당 기능을 실제로
쓸 수 있게 커맨드/플래그를 연결한다.

## 작업 항목

- [x] SDK 의존성 `pkg/gitlab` v0.10.0 → v0.11.0 업그레이드
- [x] `mr create`/`mr update`: `--assignee`/`--reviewer`를 다중 지정 가능한
      `StringSlice`로 변경(breaking, 기존 단일 `-a` 유지하되 값 타입 변경),
      `--milestone-id` 추가
- [x] `cliutil.OptionalStringSlice` 헬퍼 신설
- [x] `milestone` 커맨드 신설 (list/view/create/update, delete 없음)
- [x] `search` 커맨드 신설 (issues/mrs/commits/projects, `--project`/`--group`)
- [x] `timetrack` 공유 패키지 신설 — `mr time`/`issue time` (get/estimate/
      reset-estimate/spend/reset-spend)
- [x] `resourceevents` 공유 패키지 신설 — `mr events`/`issue events`
      (`--type label|state|milestone`, read-only)
- [x] `commit` 커맨드 신설 (list/view/compare/comment/status)
- [x] `release` 커맨드 신설 (list/view/create/update, delete 없음)
- [x] `file tree` 서브커맨드 추가
- [x] `README.md` 전체 커맨드 표·삭제 제약 표 갱신
- [x] `skills/gitlab-cli/SKILL.md` 갱신

## 완료 기준

- [x] `go build`/`go vet` 통과
- [x] `--help` 트리로 신규 커맨드 등록 확인
