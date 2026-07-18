# Changelog

## 2026-07-19

`go-grafana-cli` 신규 저장소 생성. `go-integrations-sdk/pkg/grafana`(조회 전용 클라이언트) 위에 `dashboard`/`folder`/`datasource`/`loki` 커맨드를 얹은 CLI를 `go-gitlab-cli` 구조를 참고해 작성했다. 생성/수정/삭제 커맨드는 없다 — 내부 SDK 자체가 조회 전용이기 때문이다. `go build`/`go vet`/`gofmt` 통과. 상세 내용은 `changelog/20260719.md` 참고.
