# 여러 API 계정 + 회사(테넌트)별 Admin 하나 — 하이브 연결 규약 맞추기

원문 할일: `1e5a2fc9` (사람 승인 백로그) · 작업 브랜치: `feat/dooray-tenant-admin` (origin/main `3245316`에서)

## 요구

- "두레이 api 여러 계정을 등록할수있게해야한다. admin 은 한개다."
- "aws 처럼하면된다."
- "api 는 두레이 조직하나에 여러개가 될수있고 admin 두레이 조직에 1개다."
- "조직이라는 건 두레이 회사 입장에서 조직(회사) 인거다. … 1개의 어드민 토큰을 제공한다는 거다."

## 사전 결정

- 11-04 13:43 사람 답(원문): "1 채택 — dooray-cli가 Admin을 회사(테넌트ID)별로 하나씩 저장하고 연결 폼 어디서 넣든 그 회사 연결 전부가 함께 쓰게 한다"
- 버린 안: 모든 연결 공용 Admin 칸 하나(회사가 둘 이상이면 섞인다) · 연결 폼마다 Admin을 두고 덮어쓰기(마지막 저장이 다른 연결 Admin까지 바꾼다) · 하이브 「회사」 목록 화면(새 개념·손일 증가).

## 지금 (v0.4.1, 조사 결과)

- `internal/config/config.go` — `profiles.<이름>`에 host·token·web·**adminHost·adminToken**·fileHost가 계정마다 있다. 기본 계정 키는 `dooray.profile`.
- `internal/config/resolve.go` — `selectProfile`이 고른 계정의 Admin을 `cfg.Dooray.AdminHost/AdminToken`에 채운다. `profiles`가 없으면 `dooray.*`가 계정 `default`.
- `internal/cli/cliutil/admin.go` — `cfg.Dooray.AdminToken`으로 Admin 클라이언트를 만든다(호스트 기본 `https://admin-api.dooray.com`). 이 파일은 바꿀 필요 없다 — 해석이 config에서 끝나면 된다.
- `internal/cli/config/config.go` — `config profile list`만 있다(NAME·HOST·DEFAULT). `config init` 없음.
- 하이브(`hive/internal/hivemcp/profiles.go`)는 기본 계정을 `default.profile`, 계정을 `profiles.<이름>`으로 읽고 고친다. init 방식이면 CLI의 `config init --profile <이름>`을 부르고 비밀값은 **값이 있을 때만** 환경 변수로 넘긴다(빈 Admin 칸이면 env가 안 온다).
- 본뜰 것: `go-aws-cli/internal/cli/config/init.go` — 키는 env, 없으면 TTY 숨김 입력, 비TTY면 오류, 그 프로필만 쓰고 `default.profile`은 없을 때만 채운다.
- 로컬 실제 설정(`~/.config/dooray-cli/config.yaml`)은 옛 단일 계정 파일(`dooray.host/token`)이고 adminToken이 없다 — Admin 토큰 형식(`테넌트ID:토큰`인지)은 실측 못 했다. 아래 결정이 두 형식을 다 받는다.

## 설계 (계획자 결정)

### 설정 파일 모양

```yaml
default:
  profile: work            # 기본 계정 — 하이브가 읽고 고치는 키
profiles:
  work:
    host: https://api.dooray.com
    token: "tenantA:tokenW"
  bot:
    host: https://api.dooray.com
    token: "tenantA:tokenB"
admins:
  tenantA:                 # API 토큰의 「:」 앞부분
    adminToken: "…"
    adminHost: https://admin-api.dooray.com   # 선택
```

1. **기본 계정 선택 순서**: `--profile` > `DOORAY_CLI_PROFILE` > `default.profile` > `dooray.profile`(옛 키) > `default`. `DOORAY_CLI_PROFILE` env 바인딩은 그대로 둔다.
2. **테넌트ID** = 고른 계정 token의 첫 `:` 앞부분(앞뒤 공백 제거). `:`이 없으면 테넌트 없음.
3. **Admin 해석 순서**(고른 계정 기준): `admins.<테넌트ID>` > 그 계정의 `profiles.<이름>.adminToken/adminHost`(v0.4.x 호환) > 계정이 `default`이고 `profiles.default`가 없을 때 `dooray.adminToken/adminHost`(옛 단일 파일). 결과는 지금처럼 `cfg.Dooray.AdminHost/AdminToken`에 채운다 — `cliutil/admin.go`·호출부는 그대로.
4. `--host/--token`·`DOORAY_CLI_HOST/TOKEN` 덮어쓰기는 지금처럼 계정 선택 뒤에 적용하고, **테넌트는 덮어쓴 뒤의 token으로** 다시 뽑는다.
5. **`config init [--profile NAME] [--host URL] [--web URL] [--admin-host URL]`** (프로필 기본 `default`):
   - 비밀값은 플래그로 받지 않는다. env `DOORAY_CLI_INIT_TOKEN`(API 토큰)·`DOORAY_CLI_INIT_ADMIN_TOKEN`(Admin, 선택). 런타임 덮어쓰기 env(`DOORAY_CLI_TOKEN`)와 이름을 가른다 — init 입력 전용, 다른 명령은 안 읽는다.
   - API 토큰 env가 비면: TTY면 숨김 입력(API 필수, Admin은 빈 입력이면 건너뜀), 비TTY면 오류. 그 프로필에 이미 token이 있고 env가 비었으면 기존 token을 둔다(하이브가 Admin만 다시 넣는 경우).
   - `--host` 생략 시 그 프로필 기존 값, 없으면 `https://api.dooray.com`.
   - Admin 토큰이 오면 테넌트 키: Admin 토큰이 `X:…` 형식이면 X, 아니면 API 토큰의 테넌트. 둘 다 있고 다르면 오류(다른 회사 Admin을 섞지 않는다). API 토큰에 테넌트가 없고 Admin에도 없으면 오류.
   - 쓰는 곳: `profiles.<NAME>`의 host·token(·web)과 `admins.<테넌트>`만. **다른 프로필·다른 테넌트 Admin은 건드리지 않는다.** Admin env가 비면 `admins`를 건드리지 않는다. 그 프로필에 옛 `adminToken`/`adminHost`가 있으면 Admin을 새로 쓸 때 그 계정 칸에서 지운다(두 군데 남지 않게).
   - `default.profile`은 없을 때만 NAME으로 채운다.
   - **옛 단일 파일 이관**: `profiles`가 없고 `dooray.host/token`이 있는 파일에 init하면, 먼저 `dooray.host/token/web/fileHost`를 `profiles.default`로, `dooray.adminToken/adminHost`를 그 토큰 테넌트의 `admins.<테넌트>`로 옮기고 `dooray.*`의 그 키들을 지운다(`dooray.registry`·`dooray.profile`은 남긴다 — `dooray.profile`이 있으면 `default.profile`로 옮긴다). 이관 전 원본을 `config.yaml.bak-<YYYYMMDDHHMMSS>`로 백업한다. 하이브는 `profiles`가 없는 dooray 파일에서 계정을 0개로 보므로 이관이 필요하다.
   - 파일은 권한 600으로 쓰고, YAML은 `gopkg.in/yaml.v3` 노드 단위로 고쳐 다른 키(output·agent·cache·주석)를 보존한다(viper `WriteConfig`는 키를 잃고 주석을 버린다 — 쓰지 않는다).
   - 출력: `프로필 "work" 저장됨: <경로>` + Admin을 썼으면 `회사(테넌트) "tenantA" Admin 저장됨`. 토큰 값은 어떤 출력·오류에도 넣지 않는다.
6. **`config profile list`**: 열 NAME·HOST·TENANT·ADMIN·DEFAULT. ADMIN은 위 3의 해석으로 「있음/없음」(JSON `admin: true|false`, `tenant: "<id>"`). 기존 JSON 필드(name·host·default)는 이름·뜻 그대로 둔다 — go-mcp-server `dooray-mcp`의 `profile_list`가 이 출력을 그대로 넘긴다.
7. `config.yaml.example`을 새 모양(`default.profile`·`profiles`·`admins`)으로 고친다. 옛 모양도 읽힌다는 한 줄을 남긴다.

### 다른 저장소 몫 (이 작업 범위 밖, 계획자가 각 경로에 백로그로 넘긴다)

- `hive-node-packages/mcp/dooray.json` → `method: init`, `profiles: true`, `config: ~/.config/dooray-cli/config.yaml`, `init.args: ["config","init","--host","{host}"]`, `init.env: {DOORAY_CLI_INIT_TOKEN: token, DOORAY_CLI_INIT_ADMIN_TOKEN: admin_token}`, admin_token help "회사(두레이 조직)당 하나 — 같은 회사 연결이 함께 쓴다". 이 CLI의 공개 Release가 나온 뒤에 push.
- 하이브 연결 화면: `ReadConnections`가 비밀 「저장됨」을 `profiles.<이름>.<필드 키>`에서만 본다 — dooray의 Admin은 `admins.<테넌트>`에 있어 모든 연결에서 비어 보인다. 하이브 쪽 표시 방식 수정이 필요하다.

## 완료 기준

- 단위 테스트로: 같은 테넌트 계정 둘 + `admins` 하나에서 두 계정 모두 Admin이 해석된다 · 다른 테넌트 계정은 Admin 없음 · 옛 단일 파일·v0.4.x 계정별 adminToken 파일이 그대로 해석된다 · `default.profile`과 `dooray.profile` 우선순위 · init이 다른 프로필·다른 테넌트 Admin·output/cache 키를 보존한다 · 옛 파일 이관과 백업 · 테넌트 불일치 오류 · 토큰 값이 출력에 없다.
- 실측(읽기 전용만): 로컬 실제 설정(옛 단일 파일)으로 `dooray-cli member me`가 지금처럼 된다. `--config`로 스크래치 파일에 init을 돌려 `config profile list` 출력을 본다. 실제 두레이 데이터에 쓰는 명령은 돌리지 않는다.
- `go build ./...`·`go vet ./...`·`go test ./...` 통과, 작업 브랜치에 커밋·push.

## 남은 것 (사람)

- PR 생성·main 머지 → main 머지가 자동 태그·공개 릴리스를 낸다(버전이 올라간다).
- 하이브 설정 화면에서 두레이 연결 둘 + Admin 한 번으로 둘 다 `member list`가 되는지 — 실제 frefins 토큰은 사람만 갖고 있다.

## 진행 상태

- [x] 1 CLI 구현 — `1e5a2fc9` 완료, 커밋 75de07d (실측: 옛 설정 member me, 스크래치 init→profile list)
- [x] 1b 계획자 — README.md·docs/design.md 현행화 — 머지 뒤에 했다(브랜치 `docs/tenant-admin-current`, 다음 PR에 실린다)
- [ ] 2 hive-node-packages `mcp/dooray.json` — 넘김 `0b5c075e` (선행 1·5cb4c52b + 공개 Release, configure.list 명세 포함)
- [x] 3 하이브 연결 화면 Admin 「저장됨」 — `5cb4c52b` 완료(하이브 커밋 4d497a3f0, configure.list 지원). 실사용 데몬 배포·hive-ao/hive main 반영(df0491214)
- [x] 4 사람 — PR #6 main 머지 6d54ec5, 자동 태그·공개 릴리스 v0.5.0(hive-releases `dooray-cli/v0.5.0`). 로컬 main도 6d54ec5로 맞췄다
- [ ] 5 계획자 — 릴리스 뒤 하이브 설정 화면에서 같은 회사 연결 둘 + Admin 한 번으로 둘 다 member list 확인(사람 11-04 13:52 「AI가 이번만 한다」). 로컬엔 API 토큰 하나뿐·Admin 없음 — 두 번째 API 토큰과 Admin 토큰이 하이브에 없으면 그때 사람에게 받는다
