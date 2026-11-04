# Changelog

## 2026-11-04

`release.yml` 추가 — main 머지 때 자동 태그 + garble 빌드본 공개 릴리스(`aws-cli/vX.Y.Z`), ci.yml release 잡 삭제. 상세 내용은
`changelog/20261104.md` 참고.

## 2026-10-27 (2)

`secrets list [--prefix] [--limit]`·`secrets get <secret-id> [--key]` 추가 — Secrets Manager 시크릿 조회(값은 get만). 상세 내용은
`changelog/20261027.md` 참고.

## 2026-10-27

`ecr policy <repo>... [--registry-id]` 추가 — ECR 리포 정책 조회. 상세 내용은 `changelog/20261027.md` 참고.

## 2026-10-26

`ecr repos <name>...`·`ecr images <repo> [--limit]` 추가 — ECR 리포 존재·이미지 push 조회. 상세 내용은
`changelog/20261026.md` 참고.

## 2026-10-18

`codedeploy deployments <app> <group> [--limit]` 추가 — 배포 그룹의 최근 배포를 최신 순으로 조회. 상세 내용은
`changelog/20261018.md` 참고.

## 2026-10-17

자격증명을 aws-ro-cli 설정 파일(`~/.aws-ro-cli/config.yaml`)의 프로필에서만 읽는다 — `AWS_*`·`~/.aws`·SSO 표준 체인
제거, `config init`·`config profile list` 추가. 상세 내용은 `changelog/20261017.md` 참고.

## 2026-10-09

저장소 초기 구현 — `go-integrations-sdk/pkg/aws`(조회 전용 클라이언트) 위에 얹은 AWS 조회 CLI. 상세 내용은
`changelog/20261009.md` 참고.
