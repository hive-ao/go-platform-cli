# client-cli

AI 에이전트가 `curl` 대신 쓰는 네트워크 클라이언트다. HTTP(S) 요청, TCP·UDP 주고받기, TLS 핸드셰이크·인증서 체인, DNS 조회, WebSocket을 한 바이너리로 한다. `--agent`를 주면 결과·오류를 JSON 한 줄로 돌려준다 — 상태 코드·헤더·본문(UTF-8이 아니면 base64)·단계별 소요 시간·TLS 정보까지.

**HTTP `DELETE`는 되돌릴 수 없어 기본으로 막혀 있다**(허용 목록). 설계·결정은 [`docs/design.md`](docs/design.md).

## 설치

이 저장소는 비공개다. 바이너리는 공개 저장소 [`hive-ao/hive-releases`](https://github.com/hive-ao/hive-releases)의 Release `client-cli/vX.Y.Z`에서 받는다(garble 난독화 빌드, 자산 `client-cli-{darwin,linux}-{arm64,amd64}`). `main`에 병합되면 `.github/workflows/release.yml`이 올린다.

```bash
v=0.1.0; os=$(uname -s | tr A-Z a-z); arch=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
curl -fL -o ~/.local/bin/client-cli "https://github.com/hive-ao/hive-releases/releases/download/client-cli/v$v/client-cli-$os-$arch"
chmod +x ~/.local/bin/client-cli
```

## 빌드 (개발)

```bash
cd cli/client && ./build.sh
```

arm64/amd64 바이너리를 `dist/`에 빌드하고 현재 아키텍처의 것을 `~/.local/bin/client-cli`로 설치한다.

## 사용

### http

```bash
client-cli http <METHOD> <URL> [-H 'K: V']... [--data S | --data-file F | --json-body J | --form k=v...] \
  [--follow] [--max-redirects 10] [--timeout 30s] [--insecure] [--output FILE] [--max-body 1048576] \
  [--include] [--fail] [--yes] [--show-secrets] [--agent | --json]
```

| curl | client-cli |
|---|---|
| `curl URL` | `client-cli http GET URL` |
| `curl -I URL` | `client-cli http HEAD URL --include` |
| `curl -X POST -d 'a=1' URL` | `client-cli http POST URL --data 'a=1'` |
| `curl --json '{"a":1}' URL` | `client-cli http POST URL --json-body '{"a":1}'` |
| `curl -F name=a -F file=@a.png URL` | `client-cli http POST URL --form name=a --form file=@a.png` |
| `curl -T a.bin URL` / `--data-binary @a.bin` | `client-cli http PUT URL --data-file a.bin` |
| `curl -L URL` | `client-cli http GET URL --follow` |
| `curl -k URL` | `client-cli http GET URL --insecure` |
| `curl -o a.tgz URL` | `client-cli http GET URL --output a.tgz` |
| `curl -f URL` | `client-cli http GET URL --fail` |
| `curl -w '%{http_code}'` / `-v` 소요 시간 | `--agent`의 `status`·`timing` |

- 메서드: `GET`·`HEAD`·`OPTIONS`·`POST`·`PUT`·`PATCH`, 그리고 허용 목록으로 연 `DELETE`. 대소문자는 가리지 않는다.
- 4xx·5xx도 응답을 받았으면 **성공 결과**다(`status`에 코드). `--fail`이면 400 이상을 오류(`http`, exit 22)로 본다.
- 리다이렉트는 기본으로 **따라가지 않는다** — 3xx와 `Location`을 그대로 돌려준다. `--follow`면 따라가고 거친 단계를 `redirects`에 담는다.
- 본문은 `--max-body`(기본 1MiB)까지만 결과에 담고 `body.truncated`로 알린다. 전체가 필요하면 `--output`.
- `--output`은 **이미 있는 파일을 덮어쓰지 않는다**(요청을 보내기 전에 거절, `file` 오류). 요청이 실패하면 만든 빈 파일은 남기지 않는다.
- `--insecure`는 TLS 인증서를 검증하지 않는다. 사람용 출력이면 stderr에 경고, `--agent`면 `warnings`에 남긴다.
- 프록시는 환경변수 `HTTPS_PROXY`·`HTTP_PROXY`·`NO_PROXY`를 따른다(루프백 주소는 프록시를 거치지 않는다).

### tcp · udp

```bash
client-cli tcp <host:port> [--send TEXT|@FILE|@-] [--recv] [--max-bytes 65536] [--timeout 10s] [--read-timeout 2s]
client-cli udp <host:port> --send TEXT|@FILE|@- [--count 1] [--max-bytes 65536] [--read-timeout 2s]
```

- `tcp`는 연결 시간(`connect_ms`)을 잰다. `--send`면 보낸 뒤, `--recv`면 보내지 않고(배너) 읽는다. 읽기는 `--max-bytes`·상대가 닫음(`closed_by_peer`)·`--read-timeout` 동안 조용함 중 먼저 오는 것에서 끝난다 — 조용함은 오류가 아니다.
- `udp`는 데이터그램 하나를 보내고 응답을 `--count`개까지 받는다. 응답이 없으면 `timed_out: true`인 성공 결과, 포트가 닫혀 ICMP로 거절되면 `network` 오류다.
- 줄바꿈이 필요하면 셸에서 `$'PING\r\n'`처럼 준다.

### tls

```bash
client-cli tls <host[:port]> [--servername NAME] [--alpn h2,http/1.1] [--timeout 10s]
```

버전·암호·ALPN과 인증서 체인(주체·발급자·SAN·`not_before`·`not_after`·`days_left`)을 돌려준다. 검증(시스템 루트·이름)에 실패해도 핸드셰이크가 됐으면 성공 결과이고 `verified: false`·`verify_error`로 알린다 — 만료·자체 서명 인증서를 살펴보는 것이 쓰임이다.

### dns

```bash
client-cli dns <name> [--type A|AAAA|CNAME|MX|TXT|NS|SRV|PTR] [--server ip[:53]] [--timeout 10s]
```

레코드가 없으면(NXDOMAIN·빈 응답) `not_found: true`인 성공 결과다. 서버 무응답·거절·시간 초과는 `network` 오류. `PTR`은 IP 주소를 받는다.

### ws

```bash
client-cli ws <ws(s)://URL> [--send MSG]... [--binary] [--count N] [--timeout 10s] [-H 'K: V']... [--subprotocol P] [--max-bytes 65536] [--insecure]
```

`--send`를 차례로 보내고 메시지를 `--count`개(기본: 보낸 수)까지 받는다. 시간 안에 다 오지 않으면 `timed_out: true`, 서버가 닫으면 `closed`(코드·이유). 업그레이드 거절(101이 아님)은 `http` 오류(exit 22).

## 비밀 값 가리기

`Authorization`·`Proxy-Authorization`·`Cookie`·`Set-Cookie`와 이름에 `token`·`secret`·`password`·`api-key`·`apikey`·`session`·`credential`·`signature`가 든 헤더의 값은 요청 echo·응답 헤더 모두 `<redacted>`로 가린다. URL의 비밀번호(`user:pass@`)도 가린다. 사람이 값을 봐야 하면 `--show-secrets`. 본문은 가리지 않는다.

## HTTP DELETE — 허용 목록

`DELETE`는 기본으로 막힌다(`code: "not_allowed"`, exit 2, 요청을 보내지 않는다). 사람이 `~/.config/hive-cli/allow.yaml`에 넣어야 열린다:

```yaml
client-cli:
  - http DELETE
```

열려도 `--yes`·`--agent`가 없으면 확인을 묻는다. 에이전트는 이 파일을 고치지 않는다.

## AI 에이전트 모드 (`--agent`)

결과와 오류를 항상 JSON 한 줄로 **stdout**에 쓴다. `--json`은 봉투 없는 JSON(MCP 공통 실행기는 `--agent --json`).

```json
{"status":"success","data":{"request":{"method":"GET","url":"https://example.com/","headers":{"Host":["example.com"],"User-Agent":["client-cli"]},"body_bytes":0},"status":200,"status_text":"OK","proto":"HTTP/2.0","url":"https://example.com/","headers":{"Content-Type":["text/html"]},"content_length":1256,"body":{"data":"<!doctype html>…","encoding":"text","bytes":1256,"truncated":false},"timing":{"dns_ms":3.1,"connect_ms":10.2,"tls_ms":21.5,"ttfb_ms":60.3,"total_ms":61.0},"tls":{"version":"TLS 1.3","cipher":"TLS_AES_128_GCM_SHA256","alpn":"h2","server_name":"example.com","verified":true,"certificate":{"subject":"CN=example.com","issuer":"CN=…","sans":["example.com"],"serial":"…","not_before":"…","not_after":"…","days_left":120,"is_ca":false}}}}
{"status":"error","error":{"code":"network","message":"GET http://127.0.0.1:1/ 요청 실패: dial tcp 127.0.0.1:1: connect: connection refused"}}
```

| `error.code` | 뜻 | exit |
|---|---|---|
| `usage` | 명령행 오류(인자·플래그·지원하지 않는 메서드·레코드 종류) | 1 |
| `not_allowed` | 허용 목록이 막은 명령(`http DELETE`) — 보내지 않는다 | 2 |
| `network` | DNS·연결 실패, 연결 끊김, 제한 시간 초과 | 6 |
| `tls` | TLS 핸드셰이크·인증서 검증 실패(`http`·`ws`) | 35 |
| `http` | `--fail`에서 400 이상, WebSocket 업그레이드 거절 | 22 |
| `protocol` | 상대가 프로토콜을 어김(리다이렉트 한도 초과, 깨진 응답, WebSocket 프레임 오류) | 1 |
| `file` | 로컬 파일 읽기·쓰기 실패, `--output`이 이미 있음 | 1 |

`network`·`tls`·`http`의 종료 코드는 curl(6·35·22)과 같다.
