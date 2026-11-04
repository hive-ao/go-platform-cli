# Changelog

## 2026-11-04

- 릴리스 자동화 — main 머지 때 다음 버전 태그를 달고 일반 빌드는 이 저장소 Release에, garble 난독화 빌드는 공개 저장소(`PUBLIC_RELEASE_REPO`)의 `kafka-cli/vX.Y.Z`에 올리는 `release.yml` 추가. 태그 push 기반 `ci.yml` release 잡 제거. 상세는 `changelog/20261104.md`.

## 2026-10-17

- 연결 프로필 추가 — `--profile`·`KAFKA_CLI_PROFILE`·`default.profile`, `profiles.<이름>.{bootstrap_servers,client_id}`, `config profile list`. `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. 상세는 `changelog/20261017.md`.

## 2026-08-23

저장소 초기 구현 — `go-integrations-sdk/pkg/kafka` 위에 얹은 조회 전용 CLI. 상세 내용은
`changelog/20260823.md` 참고.
