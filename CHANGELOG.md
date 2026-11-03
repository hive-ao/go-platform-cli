# Changelog

## 2026-11-04

- 릴리스 자동화 — main 머지 때 `release.yml`이 태그를 달고 일반 빌드는 이 저장소 Release에, garble 난독화 빌드는 `hive-releases`의 `slack-cli/vX.Y.Z`에 올린다. `ci.yml`의 태그 릴리스 잡은 제거. 상세는 `changelog/20261104.md`.

## 2026-10-17

- 연결 프로필 추가 — `--profile`·`SLACK_CLI_PROFILE`·`default.profile`, `profiles.<이름>.bot_token`, `config profile list`. `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. 상세는 `changelog/20261017.md`.

## 2026-08-23

저장소 초기 구현 — `go-integrations-sdk/pkg/slack` 위에 얹은 CLI. 상세 내용은
`changelog/20260823.md` 참고.
