# client-cli 설계 문서

## 개요

`cli/client`(바이너리 `client-cli`)는 AI 에이전트가 `curl`(234회) 대신 쓰는 네트워크 클라이언트다. HTTP(S), TCP·UDP, TLS, DNS, WebSocket 통신을 한 번 해 보고 결과를 사람용 출력 또는 `--agent` JSON 봉투로 돌려준다.

요구(사람 결정 2026-11-04, 그대로): "4. client-cli·MCP (새로) — `curl` 234회. 이건 http 소켓 등등 네트워크 통신을 모두 지원하는 기능이다." 기본으로 막을 것: "HTTP DELETE". 계획: [docs/tasks/20261104-guard-and-new-clis.md](../../../docs/tasks/20261104-guard-and-new-clis.md).

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈 | `github.com/hive-ao/go-platform-cli/cli/client` |
| 설치 바이너리 | `client-cli` — go-platform-cli Release `cli/client/vX.Y.Z`. 개발 중에는 `cli/client/build.sh` |
| 언어 | Go 1.25(`go.mod`), Cobra |
| 의존성 | 표준 라이브러리(`net/http`·`net/http/httptrace`·`crypto/tls`·`net`), WebSocket만 `github.com/coder/websocket` v1.8.15(2026-06-15) |
| 공통 부품 | `pkg/agent`(봉투)·`pkg/output`(사람용 표·JSON)·`pkg/guard`(허용 목록) |
| 설정 파일 | 없음 — 플래그만. 프록시는 표준 환경변수 |

## 구조

```
cli/client/
├── cmd/main.go
└── internal/cli/
    ├── root.go            --agent·--json·--show-secrets(전역), 오류 → 봉투·종료 코드
    ├── cliutil/           봉투·오류 분류·가드·비밀 헤더 가리기·본문 인코딩·TLS 정보
    ├── httpcmd/           http <METHOD> <URL>
    ├── sockcmd/           tcp · udp
    ├── tlscmd/            tls
    ├── dnscmd/            dns
    └── wscmd/             ws
```

테스트는 `internal/cli/*_test.go`에서 `Run`을 그대로 부르고, 로컬 서버만 쓴다(httptest·TLS httptest, `127.0.0.1` TCP·UDP 에코, 손으로 짠 UDP DNS 응답기, WebSocket 에코).

## 결정

| 결정 | 이유 |
|---|---|
| HTTP `DELETE`는 `RunE` 맨 앞에서 `pkg/guard`로 막는다(명령 경로 `http DELETE`). 열려도 `--yes`·`--agent`가 없으면 확인을 묻는다 | 사람 결정 2026-11-04("HTTP DELETE도"). 메서드가 인자라 cobra 경로에 메서드를 붙인다(mariadb의 `query DELETE`와 같은 방식). 가드는 요청 본문·URL 검사보다 먼저 돌아 막힌 DELETE는 아무것도 보내지 않는다 |
| `POST`·`PUT`·`PATCH`는 막지 않는다 | 사람 결정: "메시지 보내기·업로드·생성·수정은 그대로 허용" |
| `TRACE`·`CONNECT`·임의 메서드는 받지 않는다(`usage`) | curl 대체에 필요 없고, 막을지 따질 대상을 늘리지 않는다 |
| 리다이렉트는 기본으로 따라가지 않는다(`--follow`, `--max-redirects 10`) | curl 기본과 같다. 에이전트가 3xx·`Location`을 그대로 봐야 로그인 리다이렉트·잘못된 URL을 알아챈다. 따라가면 거친 단계를 `redirects`에 담는다. 한도를 넘으면 `protocol` |
| `--output`은 이미 있는 파일을 덮어쓰지 않는다 — `--force`를 두지 않는다 | 덮어쓰기는 되돌릴 수 없다. 허용 목록으로 열 만큼 필요한 일이 아니다(다른 경로를 주면 된다). 파일은 요청 전에 `O_EXCL`로 만들어, 쓰지 못할 파일 때문에 부작용 있는 요청만 나가는 일이 없다. 요청이 실패하면 이번에 만든 빈 파일만 지운다 |
| 4xx·5xx는 성공 결과다. `--fail`이면 400 이상을 `http`(exit 22) | 응답을 받은 것은 통신 성공이다. 에이전트는 `status`를 읽는다. `--fail`은 curl `-f`와 같은 종료 코드 |
| 비밀 헤더 값은 요청 echo·응답 헤더 모두 `<redacted>`(기본). `--show-secrets`로 보인다. URL 비밀번호는 늘 가린다(`url.Redacted`). 본문은 가리지 않는다 | 에이전트 출력은 대화 기록·로그에 남는다. 이름 규칙(`authorization`·`cookie`·`token`·`secret`·`password`·`api-key`·`apikey`·`api_key`·`session`·`credential`·`signature` 포함)이면 값 모양과 무관하게 가린다. 로그인 흐름처럼 사람이 쿠키 값을 봐야 할 때를 위해 끌 수 있게 했다. 본문은 응답의 목적 그 자체라 가리지 않는다 |
| 본문은 `--max-body`(기본 1MiB)까지 결과에 담고 `truncated`. UTF-8(NUL 없음)이면 `text`, 아니면 `base64` | JSON 봉투가 커지는 것을 막는다. 잘린 끝의 반쪽 글자 때문에 base64로 바뀌지 않게 마지막 3바이트까지 봐준다. 전체가 필요하면 `--output` |
| 소요 시간은 `httptrace`로 `dns_ms`·`connect_ms`·`tls_ms`·`ttfb_ms`·`total_ms`. 리다이렉트를 따라가면 마지막 단계의 것 | curl `-w`의 `time_*`를 대신한다. 일어나지 않은 단계(IP 주소, 평문)는 빠진다 |
| TLS 정보: `http`·`ws`는 버전·암호·ALPN·잎 인증서, `tls` 명령은 체인 전체 | `tls`는 검증을 스스로 해(`InsecureSkipVerify` 뒤 `x509.Verify`) 검증에 실패한 인증서도 설명한다 — `verified:false`·`verify_error`인 성공 결과. `http`·`ws`는 검증 실패면 `tls` 오류 |
| `--insecure`: 사람용이면 stderr 경고, `--agent`면 `warnings`에 `insecure: …` | 검증을 끈 결과를 검증된 결과로 오해하지 않게 |
| 오류 코드는 문자열: `usage`(1)·`not_allowed`(2)·`network`(6)·`tls`(35)·`http`(22)·`protocol`(1)·`file`(1) | 새 CLI라 mariadb처럼 문자열 코드. 숫자는 curl(6 resolve/connect류, 35 SSL, 22 `-f`)에 맞춰 curl을 읽던 스크립트가 그대로 읽는다. 막힘은 design.md 「새 CLI를 더할 때」대로 `not_allowed`, mariadb의 막힘과 같은 2 |
| UDP 무응답, WebSocket 수신 시간 초과, TCP 읽기 대기 끝, DNS 레코드 없음은 오류가 아니다(`timed_out`·`not_found`) | 모두 상대가 "답했거나 답하지 않은" 결과다. 실패(연결 거절·ICMP 거절·서버 무응답)만 `network` |
| DNS는 Go 해석기(`PreferGo`), `--server`는 그 서버로만 묻는다 | `CGO_ENABLED=0` 빌드와 같은 동작. `/etc/hosts`·`resolv.conf`는 `--server`가 없을 때만 |
| `--json`은 봉투 없는 JSON. 요청 JSON 본문 플래그는 `--json-body` | MCP 공통 실행기가 모든 CLI에 `--agent --json`을 붙인다(`go-mcp-server` `pkg/climcp`). curl의 `--json <body>`와 이름이 겹쳐 본문 쪽 이름을 바꿨다 |
| 프록시는 `HTTPS_PROXY`·`HTTP_PROXY`·`NO_PROXY`(`http.ProxyFromEnvironment`) | curl과 같다. 루프백은 Go가 프록시를 거치지 않는다 |

## 명령

| 명령 | 하는 일 |
|---|---|
| `http <METHOD> <URL>` | `-H`(반복)·`--data`·`--data-file`(`-`는 stdin)·`--json-body`·`--form k=v`/`k=@path`(반복, 본문 플래그는 하나만)·`--timeout 30s`·`--follow`·`--max-redirects 10`·`--insecure`·`--output`·`--max-body 1048576`·`--include`(사람용 상태 줄·헤더)·`--fail`·`--yes` |
| `tcp <host:port>` | 연결 시간. `--send TEXT\|@FILE\|@-`·`--recv`·`--max-bytes 65536`·`--timeout 10s`·`--read-timeout 2s` |
| `udp <host:port>` | `--send`(필수)·`--count 1`·`--max-bytes`·`--read-timeout 2s` |
| `tls <host[:443]>` | `--servername`·`--alpn`·`--timeout` |
| `dns <name>` | `--type A\|AAAA\|CNAME\|MX\|TXT\|NS\|SRV\|PTR`·`--server ip[:53]`·`--timeout` |
| `ws <ws(s)://URL>` | `-H`·`--send`(반복)·`--binary`·`--count`(기본 보낸 수)·`--subprotocol`·`--max-bytes`·`--timeout 10s`·`--insecure` |

전역: `--agent`, `--json`, `--show-secrets`.

## 출력 계약 (`--agent`)

`{"status":"success","data":{…}}` / `{"status":"error","error":{"code":"…","message":"…"}}`, JSON 한 줄, stdout. 필드는 [README](../README.md) 「AI 에이전트 모드」.

- `http` data: `request`(method·url·headers·body_bytes), `status`·`status_text`·`proto`·`url`(최종)·`redirects`·`headers`·`content_length`·`body`(data·encoding·bytes·truncated) 또는 `saved`(path·bytes·sha256)·`timing`·`tls`·`warnings`.
- `tcp`: address·remote_addr·local_addr·connect_ms·sent_bytes·received·closed_by_peer·total_ms.
- `udp`: address·remote_addr·local_addr·sent_bytes·received[]·timed_out·total_ms.
- `tls`: address·remote_addr·server_name·connect_ms·handshake_ms·version·cipher·alpn·verified·verify_error·certificate·chain[].
- `dns`: name·type·server·records[](value·priority·weight·port)·not_found·ms.
- `ws`: url·status·subprotocol·headers·connect_ms·sent·messages[](type·data·encoding·bytes·truncated)·timed_out·closed·tls·total_ms·warnings.

## 알려진 한계

- HTTP/3·SOCKS 프록시·쿠키 저장소·재시도·병렬 요청은 없다.
- 리다이렉트를 따라갈 때 소요 시간은 마지막 단계의 것만 남긴다.
- DNS는 "이름 없음"과 "그 종류 레코드 없음"을 가르지 않는다(둘 다 `not_found`).
- 본문은 가리지 않는다 — 응답 본문에 토큰이 있으면 그대로 나온다.
