# pkg/rawapi

CLI마다 두는 `api` 명령의 공용 코어. SDK가 넘겨 주는 범용 호출 위에서 **위험한 것만 CLI가 거른다**. SDK에 의존하지 않는다 — 호출은 CLI가 자기 SDK 함수로 한다.

## 쓰는 법

```go
policy := rawapi.Policy{
    Bin:    "gitlab-cli",
    Prefix: "api/v4", // SDK가 붙이는 접두. 경로가 이것으로 시작해도 같이 매칭한다
    Blocked: []rawapi.Rule{
        {Pattern: "projects/*/variables", Reason: "CI 변수 값이 평문으로 온다"},
    },
}

f := rawapi.Bind(cmd.Flags())                      // -X/--method, -f/--field, --input
// RunE 맨 앞:
req, err := f.Parse(args[0], cmd.InOrStdin())      // 경로·쿼리·본문 파싱
if err != nil { return err }
if err := policy.Check(req); err != nil { return err }
body, err := callSDK(ctx, req)                     // CLI가 SDK 호출 (Method·Path·Query·Body)
return WriteResult(out, cfg, rawapi.Data(body), nil)
```

slack처럼 메서드·경로가 아니라 이름으로 부르는 서비스는 `policy.CheckName(name, isRead)` — `isRead`는 호출 쪽이 정한다.

## 거름

| 호출 | 판정 |
|---|---|
| GET·HEAD | 통과. 단 `Policy.Blocked` 경로에 걸리면 막는다 |
| DELETE | 늘 막는다 — allow.yaml로도 열리지 않는다 |
| 그 밖(POST·PUT·PATCH…) | `guard.Check(Bin, "api <METHOD>")` — allow.yaml에 정확히 있을 때만 |
| `CheckName`의 읽기 아닌 이름 | `guard.Check(Bin, "api <이름>")` |

- 막으면 `*guard.NotAllowedError` 또는 `*rawapi.BlockedError`. 둘 다 코드는 `not_allowed`, 판별은 `rawapi.IsBlocked`.
- 값 노출 경로 규칙은 읽기 메서드에만 건다(쓰기는 허용 목록이 정한다). 마지막 마디의 `.json` 접미를 뗀 경로로도 맞춰 보고 하나라도 맞으면 막는다(GitLab Grape 라우터가 같은 경로로 받는다). 대소문자는 그대로 비교한다.
- 여는 길은 사람이 `~/.config/hive-cli/allow.yaml`에 적는 것뿐이다. 환경변수·플래그로 여는 길은 없다.

## 경로 규칙

- `Pattern`은 쿼리 없는 경로, 마디는 `/`로 나누고 `*`는 정확히 한 마디.
- `/`로 나눈 뒤 마디마다 퍼센트 디코딩한다 — `group%2Frepo`는 한 마디, `vari%61bles`는 `variables`.
- 빈 마디(`//`)·`.`·`..`·깨진 인코딩은 거부한다 — 서버가 접는 경로를 필터가 다르게 보면 안 된다.
- 경로 인자는 상대 경로만: `://`·맨 앞 `//`(network-path)·`\`가 있으면 요청 없이 거부, 앞 `/`는 떼고, `?query`는 `Query`로 옮겨 `-f`와 합친다.

## 플래그

| 플래그 | 뜻 |
|---|---|
| `-X`, `--method` | 기본 GET |
| `-f`, `--field key=value` | 쿼리 문자열, 반복 가능 |
| `--input <파일>` | 요청 본문, `-`면 표준 입력. GET·HEAD에는 쓸 수 없다 |

## 출력

`rawapi.Data(body)` — 본문이 JSON이면 `json.RawMessage`, 아니면 문자열. 2xx만 이 값으로 쓰고 4xx·5xx는 SDK 오류 타입이 각 CLI의 오류 매핑을 탄다.
