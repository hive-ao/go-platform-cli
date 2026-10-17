# Changelog

## 2026-10-17

- 연결 프로필 추가 — `--profile`·`KAFKA_CLI_PROFILE`·`default.profile`, `profiles.<이름>.{bootstrap_servers,client_id}`, `config profile list`. `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. 상세는 `changelog/20261017.md`.

## 2026-08-23

저장소 초기 구현 — `go-integrations-sdk/pkg/kafka` 위에 얹은 조회 전용 CLI. 상세 내용은
`changelog/20260823.md` 참고.
