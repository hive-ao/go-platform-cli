# Changelog

## 2026-11-04

릴리스 자동화 — main push 때 `release.yml`이 다음 버전 태그를 달고 비공개 Release와 garble 난독화 빌드본의 공개 Release(`grafana-cli/vX.Y.Z`)를 올린다. 문자열 점검·출력 대조 포함, `ci.yml`의 `release` 잡 삭제. 상세 내용은 `changelog/20261104.md` 참고.

## 2026-10-17

연결 프로필 추가 — `--profile`·`GRAFANA_CLI_PROFILE`·`default.profile`, `profiles.<이름>.{host,token}`, `config profile list`, `config init --profile`. `profiles`가 없는 기존 설정은 프로필 `default`로 읽어 동작 불변. 상세 내용은 `changelog/20261017.md` 참고.

## 2026-10-10

Grafana 주소·토큰이 비어 있으면 네트워크 오류 대신 「설정 필요」 오류로 끝나도록 수정. 상세 내용은 `changelog/20261010.md` 참고.

## 2026-08-23

Prometheus/Alerting/Annotations/Tempo 커맨드 18개 추가. 조회 전용 방침 유지. 상세 내용은
`changelog/20260823.md` 참고.

## 2026-07-19

`go-grafana-cli` 신규 저장소 생성. `go-integrations-sdk/pkg/grafana`(조회 전용 클라이언트) 위에 `dashboard`/`folder`/`datasource`/`loki` 커맨드를 얹은 CLI를 `go-gitlab-cli` 구조를 참고해 작성했다. 생성/수정/삭제 커맨드는 없다 — 내부 SDK 자체가 조회 전용이기 때문이다. `go build`/`go vet`/`gofmt` 통과. `gitlab.frefins.link/frefins/go-grafana-cli`에 원격 생성 및 push 완료.

`config init` 커맨드 추가 — 호스트·토큰을 대화형(또는 플래그)으로 입력받아 설정 파일에 저장, 기존 파일은 병합(다른 섹션 보존). `build.sh`는 이 커맨드를 호출하도록 단순화. 상세 내용은 `changelog/20260719.md` 참고.
