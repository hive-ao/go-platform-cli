# Changelog

## 2026-11-04

공개 릴리스 자동화 — main 머지 때 자동 태그 + garble 빌드본을 공개 저장소에 올린다. 상세 내용은 `changelog/20261104.md` 참고. 이어서 `check-strings.sh`의 fail-open(키 놓침)·값 노출을 고쳤다.

## 2026-10-17

연결 프로필 — `--profile`·`GA4_CLI_PROFILE`·`default.profile`로 `profiles.<이름>`의 서비스 계정·속성을 고르고,
`config profile list`로 이름·기본 여부를 본다. 상세 내용은 `changelog/20261017.md` 참고.

## 2026-10-09

저장소 초기 구현 — `go-integrations-sdk/pkg/ga4`(조회 전용 클라이언트) 위에 얹은 GA4 조회 CLI. 상세 내용은
`changelog/20261009.md` 참고.
