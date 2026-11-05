# 위키 등록·수정에 참조자 지정 (`--referrer`)

할일: `7a4118e8` (원문 `a13110ff`, 선행 SDK 할일 `df26b0be` — go-integrations-sdk `pkg/dooray`).

## 요구 (사람, 2026-11-05 그대로)

- 「참조는 구은회로 해라」
- 「참조자를 채우지 못하는 이유가 뭐냐?」

지금 `wiki create <md-file> [--parent]`, `wiki update <md-file> [--id]`에는 참조자 옵션이 없어서 AI가 참조자를 지정할 수 없다. 본문에 「참조: 구은회」라고 텍스트로 적는 방법은 알림이 가지 않아서 버렸다.

## 결정 (계획자 판단)

- `wiki create`와 `wiki update`에 `--referrer`를 단다. `StringSlice`로 받아 여러 번 지정할 수 있다. `post create`의 `--cc`와 같은 모양이다.
- 값으로는 organizationMemberId를 받는다. `@`가 들어 있으면 이메일로 보고 `client.SearchMembers`(일반 토큰, `member search --email`과 같은 길)로 id를 찾아 바꾼다. 찾지 못하거나 여러 명이 나오면 그 값을 적어 실패로 끝낸다. 지정한 것과 다른 사람이 참조자로 붙지 않게 하려는 것이다.
- `update`에서 `--referrer`를 주면 참조자 목록을 통째로 바꾼다. 주지 않으면 SDK에 참조자를 넘기지 않는다. 그러면 기존 참조자가 그대로 남는다. 주지 않았는지는 `cmd.Flags().Changed("referrer")`로 가른다.
- SDK 함수 이름과 시그니처는 선행 SDK 할일이 정한다. `cli/dooray/go.mod`의 `github.com/hive-ao/go-integrations-sdk/pkg/dooray`(지금 v0.8.0)를 그 할일이 새로 단 태그로 올린다.
- `--agent` JSON 결과에 적용된 참조자 id 목록(`referrers`)을 싣는다.

## 소유 파일

- `cli/dooray/internal/cli/wiki/create.go`, `cli/dooray/internal/cli/wiki/update.go`
- 이메일을 id로 바꾸는 함수: `cli/dooray/internal/cli/cliutil/`에 새 파일로 둔다. post에서도 다시 쓸 수 있는 자리다. 지금 post 쪽은 고치지 않는다.
- 위 파일들의 `_test.go`
- `cli/dooray/go.mod`, `cli/dooray/go.sum`
- 문서: `cli/dooray/README.md`(전체 커맨드 표·위키 예시), `cli/dooray/skills/dooray-cli/SKILL.md`(위키 줄), 명령 도움말(플래그 설명)

## 완료 기준

- `wiki create`·`wiki update`에 `--referrer`(id·이메일)를 주면 SDK 요청에 참조자가 실린다. `update`에서 플래그를 생략하면 참조자를 넘기지 않는다. 이 두 가지를 단위 테스트로 확인한다.
- 이메일을 찾지 못한 경우와 여러 명이 나온 경우 오류로 끝나는 것을 단위 테스트로 확인한다.
- 저장소 루트에서 `make build vet test`가 통과한다.
- 실측은 테스트 페이지 하나에서만 한다: https://frefins.dooray.com/project/pages/4458894728693637997 (프로젝트 ABFI-요구사항). 사람이 원문에서 허락한 페이지다. 여기에 `wiki update --referrer`를 실행한 뒤 `wiki get`으로 참조자가 붙었는지 본다. 다른 실제 데이터에는 쓰지 않는다.
- README·SKILL.md·도움말에 옵션이 반영되고, 코드와 같은 커밋에 들어간다.

## 뒤따름

- dooray-mcp(go-mcp-server `services/dooray-mcp/internal/tools/wiki.go`)는 그 경로 계획자가 할일로 따로 맡는다. 이 CLI 옵션이 먼저 끝나야 한다.
