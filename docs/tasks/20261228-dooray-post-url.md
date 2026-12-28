# dooray-cli — 업무 목록·보기 답에 업무 id와 웹 주소

할일 #95ee3aa1. 상태: 구현 끝, 병합·릴리스 전. 상위 계획은 하이브 저장소 `docs/tasks/20261228-assistant-daily-use.md` 「B. 두레이 답의 주소」다.

비서 앱의 카드에서 두레이 업무를 웹으로 열려면 `post list`·`post get` 답에 업무 id와 주소가 있어야 한다. 회사 주소는 사람에게 묻지 않고 얻는다.

## 확인한 사실 (2026-12-28)

코드:

- 두레이 API 클라이언트는 이 저장소가 아니라 `go-integrations-sdk/pkg/dooray`(v0.11.0)에 있다. `PostSummary.ID`와 `GetMe()`의 `ExternalEmailAddress`가 이미 있어 SDK는 고치지 않는다. `post get`은 `ResolvePost`가 준 `postID`를 갖고 있다.
- `post create`·`post update`·`wiki create`·`wiki update`는 설정의 `dooray.web`이 있을 때만 `url`을 낸다. 그래서 「지난 만들기 답의 주소에서 얻기」는 `web`이 빈 연결에서는 얻을 것이 없다.
- 이 PC의 두 프로필은 `web`이 비어 있고 테넌트가 같다.
- dooray-mcp는 CLI의 JSON을 그대로 내보낸다고 보고 계획했다. 작업자가 `go-mcp-server/services/dooray-mcp/internal/tools/post.go`를 읽어 확인한다(고치지는 않는다).

실제 조회(읽기만):

- `members/me`·프로젝트·위키·메신저 대화방 목록과, 업무 12건의 상세·댓글 답에 `<회사>.dooray.com`이 하나도 없다. API 답에서는 회사 주소를 얻을 수 없다.
- 토큰 없이 `https://<이름>.dooray.com/auth/signin?nextUrl=%2F`를 부르면(리다이렉트를 따라가지 않음) 실재하는 회사는 302, 없는 이름은 404다. `/`는 이름과 상관없이 302라 가르지 못한다.
- 토큰 앞부분의 테넌트 코드는 웹 주소가 아니다(404).
- 회사 메일 도메인의 첫 마디가 실제 회사 주소의 이름과 같았다(이 회사 한 곳에서만 본 것이다).

## 정한 것

### 답의 칸

- `post list`의 줄과 `post get`에 `postId`와 `url`을 더한다. 이름은 `post create` 답과 같다. `url`은 못 얻으면 칸을 뺀다(`omitempty`). 이미 있는 칸과 사람용 표는 그대로다.
- 업무 주소는 `<회사 주소>/task/<postId>`다. 끝의 `/`가 겹치지 않게 한다.

### 회사 주소를 얻는 차례

`cliutil`에 함수 하나를 두고 `post list`·`get`·`create`·`update`, `wiki create`·`update`가 함께 쓴다.

1. 이 프로필의 `web`.
2. 같은 테넌트인 다른 프로필의 `web`.
3. 캐시에 적어 둔 값.
4. 추정: `GetMe()`의 메일 도메인 첫 마디로 `https://<첫 마디>.<두레이 도메인>`을 만들고, 위 `/auth/signin` 조회가 302일 때만 쓴다.
5. 그래도 없으면 빈 값.

- 두레이 도메인은 API host가 `api.<도메인>` 꼴일 때 `<도메인>`이다. 그 꼴이 아니면 추정하지 않는다.
- 누구나 쓰는 메일(gmail.com·naver.com·daum.net·hanmail.net·kakao.com·outlook.com·hotmail.com·icloud.com·nate.com)이면 추정하지 않는다. 그 이름의 다른 회사가 있을 수 있다.
- 확인 조회에는 토큰을 싣지 않고, 시간 한도는 3초다. 추정 단계의 오류는 어떤 것도 명령을 실패시키지 않는다.
- 결과는 프로필 캐시 파일에 테넌트별로 적는다. 못 얻은 것도 적어 목록마다 다시 조회하지 않는다. 유효 시간은 지금 캐시와 같고 `--refresh`면 다시 얻는다. 캐시를 못 쓰면 무시한다. 네트워크 오류는 「없음」으로 적지 않는다.
- 설정 파일(`config.yaml`)에는 쓰지 않는다. 추정한 값이 사람이 적은 값처럼 보이지 않게 한다.

남는 위험: 메일 도메인과 회사 주소 이름이 다른데 같은 이름의 다른 회사가 있으면 틀린 주소가 나온다. 그때는 설정의 `web`이 이긴다.

### 위키·메신저

- 위키 페이지 주소 꼴은 `<회사 주소>/wiki/<wikiId>/<pageId>`다(지금 `wiki create`와 같다). 위키 조회 답에 주소를 더하는 것은 이 할일의 범위 밖이다.
- 메신저 대화방 주소 꼴은 모른다. 로그인 전에는 어떤 경로든 로그인 화면으로 넘어가므로 로그인한 브라우저로만 가를 수 있다. 못 열어 보면 「확인 못 함」으로 적고 만들지 않는다.

## 완료 기준

- `post list`·`post get`의 JSON에 `postId`·`url`이 있고, 이미 있던 칸의 이름과 값은 그대로다.
- 얻는 차례 1~5가 각각 갈린다. 없는 회사(404)·누구나 쓰는 메일·`api.` 꼴이 아닌 host·조회 시간 초과·`GetMe` 오류에서 `url`이 없고 명령은 성공한다.
- 확인 조회에 `Authorization` 머리글이 없다.
- 두 번째 명령은 캐시를 써서 확인 조회를 하지 않는다. 못 얻은 경우도 같다.
- 실제 회사 메일 도메인으로 추정 함수를 돌려 확인 조회까지 지나 회사 주소가 나온다. 업무 주소 하나와 위키 주소 하나를 열어 본 결과(로그인 화면으로 넘어가도 주소가 맞으면 통과)와 메신저 대화방 주소 꼴을 찾았는지를 할일 메모에 적는다.
- `cli/dooray/README.md`의 `dooray.web` 설명과 `cli/dooray/skills/dooray-cli/SKILL.md`가 새 동작과 맞는다.
- 저장소 루트 `make build vet test` 통과.

배포 뒤(계획자가 잰다):

- 새 판 dooray-cli가 깔린 뒤 하이브의 dooray MCP로 `post_list`를 읽기로 한 번 부르면 줄마다 `postId`와 `url`이 나온다. 작업하는 기계에는 두레이 토큰이 없고 그 MCP에만 있어, 커밋 전에는 실제 `post list`를 잴 수 없다. 이것 때문에 사람에게 토큰을 부탁하지 않는다.

## 범위 밖

- SDK·go-mcp-server 변경, 위키·메신저 조회 답의 주소.
- 버전 올리기·태그·릴리스. 끝나면 계획자가 사람 허락을 받는다.
