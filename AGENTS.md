# AGENTS.md — go-youtube-cli

YouTube 업로드·조회·통계 CLI(`youtube-cli`). 구조는 `go-ga4-cli`를 따른다. 사용법·OAuth 준비는 `README.md`.

## 특히 조심할 것

- **삭제 명령을 만들지 않는다.** 영상·재생목록·항목·댓글·자막 삭제는 의도적으로 없다. 명령 트리 테스트가 `delete`/`remove`/`rm` 이름을 막는다.
- **업로드·재생목록 생성의 기본 공개 상태는 `private`이다.** `public`은 사용자가 명시했을 때만 — 기본값을 바꾸지 않는다.
- **실제 YouTube에 업로드·수정·댓글을 하는 테스트를 쓰지 않는다.** 테스트는 `cliutil.NewClient`를 httptest 서버로 바꿔 쓴다(`internal/cli/cli_test.go`).
- 표준 출력에는 결과 하나만 낸다 — 진행률·안내는 표준 오류.
- 토큰·`client_secret.json`은 저장소·로그·테스트 데이터에 넣지 않는다.

## 검증

```bash
go build ./... && go vet ./... && gofmt -l . && go test ./...
```

SDK 태그(`pkg/youtube/v0.1.0`)가 없으면 `go.work`의 `replace`로 로컬 SDK를 쓴다(`README.md` 「로컬 개발」).
