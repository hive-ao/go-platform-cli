# m365-cli

Microsoft 365 — 메일·캘린더·To Do·OneDrive·OneNote — 를 Microsoft Graph v1.0으로 다루는 CLI. 개인(Outlook.com) 계정과 회사·학교 계정 모두 쓴다. 클라이언트는 `pkg/msgraph`, 설계·결정은 [docs/design.md](docs/design.md).

삭제 명령은 없다. 되돌릴 수 없는 명령(메일 보내기·초대 응답·초대 보내기·공유 링크·덮어쓰기)은 허용 목록에 사람이 적은 것만 실행한다.

## Azure 앱 준비 (한 번)

1. Azure 포털 → Microsoft Entra ID → 앱 등록 → 새 등록. 지원 계정 유형은 쓸 계정에 맞춘다(개인+회사면 「모든 조직 디렉터리의 계정 및 개인 Microsoft 계정」).
2. 인증 → 플랫폼 추가 → **모바일 및 데스크톱 애플리케이션** → 리디렉션 URI `http://localhost`. 「공용 클라이언트 흐름 허용」을 켠다. 클라이언트 시크릿은 만들지 않는다(필요 없다).
3. API 권한 → Microsoft Graph → 위임된 권한: `User.Read` `Mail.ReadWrite` `Mail.Send` `Calendars.ReadWrite` `Tasks.ReadWrite` `Files.ReadWrite.All` `Notes.ReadWrite.All` `offline_access`.
4. 개요의 **애플리케이션(클라이언트) ID**를 쓴다.

**회사 계정**은 테넌트 정책에 따라 관리자 동의가 필요할 수 있다. 그때 로그인은 `이 앱은 조직 관리자의 동의가 필요합니다 … 관리자 동의 주소: …` 로 끝난다 — 그 주소를 관리자에게 전한다(종료 코드 2).

## 시작

```bash
m365-cli config init --client-id <클라이언트ID> --tenant common   # 회사만이면 organizations 또는 테넌트 ID
m365-cli auth login        # 브라우저 동의 → ~/.m365-cli/token.json(권한 600)
m365-cli mail list --unread --limit 5
m365-cli calendar events --from 2026-12-10T00:00:00+09:00 --to 2026-12-11T00:00:00+09:00
m365-cli todo lists
m365-cli drive ls /
m365-cli onenote notebooks
m365-cli api me -f '$select=displayName,mail'
```

**내장 클라이언트** — `internal/config/builtin.go`의 `BuiltinClientID`가 채워지면 Azure 앱 없이 로그인된다. 비어 있으면 `auth status`의 `builtinClientReady`가 `false`다.

- 고르는 순서: 내 `client_id` → 내장. 내 `client_id`가 있어도 내장을 쓰려면 `auth login --builtin-client` 또는 `default.builtin_client: true`(`M365_CLI_BUILTIN_CLIENT`).
- 토큰은 발급한 클라이언트에 묶인다. 토큰 파일에 `builtin_client`가 남고, 설정으로 옮길 때는 `auth export`의 `builtin_client`를 함께 넣는다.
- `auth status`의 `clientSource`는 `config`·`builtin`·빈 값, `tokenSource`는 `config`·`file`·`none`이다.

`--profile <이름>`으로 계정을 여럿 둔다(토큰 파일이 따로, 「프로필마다 클라이언트·토큰」). `--agent`면 항상 JSON `{status, data|error}`이고 프롬프트가 없다.

## 명령

| 영역 | 명령 |
|---|---|
| `auth` | `login` `status` `logout` `export` `builtin` |
| `config` | `init` `show` |
| `mail` | `folders` `folder create` `list` `view` `attachments` `draft create\|update\|send` `reply` `send` `mark` `move` |
| `calendar` | `list` `events` `event view\|create\|update\|respond` |
| `todo` | `lists` `list create\|rename` `tasks` `task view\|create\|update\|done\|reopen` |
| `drive` | `info` `ls` `view` `search` `mkdir` `upload` `download` `move` `share` `permissions` |
| `onenote` | `notebooks` `notebook create` `sections` `section create` `pages` `page view\|create\|append` |
| `api` | 범용 Graph 호출 — GET·HEAD 그대로, POST·PUT·PATCH는 허용 목록, DELETE 불가 |

`drive`의 `<경로|ID>`는 `/`로 시작하면 경로, 아니면 항목 ID다.

## 허용 목록 — `~/.config/hive-cli/allow.yaml`

```yaml
m365-cli:
  - mail send                       # 메일 바로 보내기
  - mail draft send                 # 초안 보내기
  - calendar event respond          # 초대 응답(주최자에게 알림)
  - calendar event create --attendee  # 참석자가 있는 일정(초대 메일)
  - drive share                     # 공유 링크
  - drive upload --overwrite        # 같은 이름 덮어쓰기
  - api POST                        # api 명령의 쓰기 메서드
```

막힌 명령은 종료 코드 8·`not_allowed`다. 에이전트는 이 파일을 고치지 않는다.

## 설정과 비밀

`~/.m365-cli/config.yaml`(또는 `--config`):

```yaml
default:
  client_id: 00000000-0000-0000-0000-000000000000
  tenant: common
  # client_secret:   # 공용 클라이언트면 없다
auth:
  refresh_token: ""   # 다른 곳(키 저장소)에서 받은 값으로 시작할 때만
```

`M365_CLI_CONFIG_DATA`에 같은 YAML을 주면 파일 대신 쓰고, 설정을 파일로 저장하는 `config init`은 거절한다(종료 코드 3). 개별 env: `M365_CLI_CLIENT_ID` `M365_CLI_CLIENT_SECRET` `M365_CLI_TENANT` `M365_CLI_PROFILE` `M365_CLI_REFRESH_TOKEN`. 우선순위는 플래그 > env > 설정.

### 프로필마다 클라이언트·토큰

`profiles.<이름>`에 `client_id`·`client_secret`·`refresh_token`·`builtin_client`·`tenant`·`scopes`를 둔다. 프로필 안의 토큰 칸은 `refresh_token`이고, `auth.refresh_token`은 `default` 구획의 짝이다. 파일 설정과 `M365_CLI_CONFIG_DATA`에서 같고, 이름은 적힌 그대로 비교한다. `timeout`·`output`·`agent`는 프로필에 두지 않는다. `config show --profile <이름>`은 합쳐진 값을 보여 주고, 회전된 토큰은 그 프로필의 토큰 파일에 남는다.

```yaml
profiles:
  work:                        # 내 Azure 앱
    client_id: "..."
    tenant: contoso.com
    refresh_token: "..."
  personal:                    # 내장 클라이언트
    builtin_client: true
    refresh_token: "..."
```

- **프로필 `default`** 의 값은 `default` 구획이다. `profiles.default`가 있으면 그 항목이 먼저다.
- **클라이언트** — 항목에 클라이언트 칸(`client_id`·`builtin_client: true`)이 하나라도 있으면 `default`의 클라이언트를 쓰지 않고 항목의 것만 쓴다. 없으면 `default`의 클라이언트를 같이 쓴다.
- **토큰은 물려받지 않는다.** 예외 하나: `default.profile`에 적힌 이름은 `profiles`에 항목이 없으면 `default` 구획의 토큰을 쓴다.
- **덮는 순서** — 플래그 > 환경 변수 > 고른 프로필 항목 > `default` 구획.
- **없는 프로필** — `profiles` 구획이 있는데 고른 이름이 항목·`default`·`default.profile`·토큰 파일·환경 변수 토큰 어디에도 없으면 API 명령과 `auth export`가 입력 오류로 끝나고 요청을 보내지 않는다. `auth login --profile <새 이름>`은 된다. `profiles` 구획이 없는 설정은 지금처럼 「로그인되어 있지 않습니다」다.
- 준비 여부는 `m365-cli auth builtin`(설정·네트워크를 읽지 않는다), 프로필별 상태는 `auth status --profile <이름>`이 답한다.
- **tenant·scopes** — 클라이언트 칸이 있는 항목은 `default`의 `tenant`·`scopes`도 쓰지 않는다. 그 밖의 항목은 `default`의 것을 쓰되 항목에 적은 것이 이긴다.

### 리프레시 토큰이 돌 때 (키 저장소와 어긋나지 않게)

Microsoft는 토큰을 갱신할 때 새 리프레시 토큰을 줄 수 있고 옛 값은 곧 무효가 된다. CLI는 새 값을 **먼저 토큰 파일에 저장한 뒤** 호출을 이어 간다(저장이 안 되면 호출을 실패시킨다). 설정의 `auth.refresh_token`(시작값)은 그대로라 낡은 값이 되는데, 토큰 파일이 시작값의 지문을 기억해서 **파일의 새 토큰이 이긴다.** 사람이 새로 로그인해 시작값을 바꾸면(지문이 달라지면) 그 새 값이 이긴다.

- `auth status --agent` → `refreshTokenRotated: true`이면 설정의 값이 낡았다는 뜻(값은 보이지 않는다, `refreshTokenFingerprint`만).
- `auth export --agent` → 현재 `refresh_token`·`fingerprint`·`builtin_client`를 낸다(비밀 출력). 부른 쪽이 이 값을 키 저장소의 정본에 다시 넣는다.

## 빌드·검사

```bash
cd cli/msgraph && go build ./... && go vet ./... && go test ./...   # 또는 저장소 루트에서 make build vet test
./build.sh   # 개발용: ~/.local/bin/m365-cli
```

테스트는 실계정 없이 httptest 가짜 서버(Graph·Azure AD)로 돈다. 라이브 확인은 사람 계정이 있어야 한다.
