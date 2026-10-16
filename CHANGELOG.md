# Changelog

## 2026-10-17

- 연결 프로필 추가 — `--profile`·`SLACK_CLI_PROFILE`·`default.profile`, `profiles.<이름>.bot_token`, `config profile list`. `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. 상세는 `changelog/20261017.md`.

## 2026-08-23

저장소 초기 구현 — `go-integrations-sdk/pkg/slack` 위에 얹은 CLI. 상세 내용은
`changelog/20260823.md` 참고.
