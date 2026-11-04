# terraform-cli 설계 문서

## 개요

`cli/terraform`(바이너리 `terraform-cli`)은 설치된 `terraform`을 감싼다. 조회·계획(`version`·`init`·`validate`·`fmt`·`plan`·`show`·`output`·`state list/show`·`providers`·`graph`·`workspace`)은 그대로 열고, 되돌릴 수 없는 명령(`apply`·`destroy`·`import`·`state rm/mv/push/replace-provider`·`taint`·`force-unlock`·`workspace delete`)은 허용 목록(`pkg/guard`)으로 기본 막는다. `--agent`면 terraform을 `-json`으로 불러 구조화한 결과를 JSON 봉투로 돌려준다.

요구(사람 결정 2026-11-04, [docs/tasks/20261104-guard-and-new-clis.md](../../../docs/tasks/20261104-guard-and-new-clis.md)): "terraform-cli·MCP (새로) — `terraform`", "terraform apply/destroy … 기본으로 막는 범위", "terraform·docker는 설치된 바이너리를 감싼다(git-cli처럼 하위 명령 허용 목록 + `--agent` JSON 봉투)".

## 프로젝트 기본 정보

| 항목 | 값 |
|---|---|
| 모듈 | `github.com/hive-ao/go-platform-cli/cli/terraform` |
| 설치 바이너리 | `terraform-cli` — hive-releases Release `terraform-cli/vX.Y.Z`(공개 garble 빌드). 개발 중에는 `cli/terraform/build.sh` |
| 언어 | Go 1.26, Cobra |
| 외부 의존 | 설치된 `terraform`(확인 1.9.8). API 클라이언트·설정 파일 없음 |
| 구조 | `cmd/` · `internal/cli/`(명령) · `internal/cli/cliutil`(가드·모드·확인·오류) · `internal/runner`(terraform 찾기·인자 조립·실행) · `internal/tfjson`(-json 출력 읽기·민감 값 가림) |

## 결정

| 결정 | 이유 |
|---|---|
| 설치된 `terraform`을 감싼다(라이브러리로 다시 구현하지 않는다) | 사람 결정. 사용자의 terraform 버전·공급자 캐시·백엔드 인증을 그대로 쓴다 |
| 하위 명령을 명시적으로 둔다(git-cli 같은 통과형이 아님) | 허용 목록의 명령 경로가 cobra 경로와 같아야 한다. 통과형이면 `-auto-approve` 같은 플래그를 막을 길이 없다 |
| terraform 실행 파일: `--terraform-bin` > `TERRAFORM_CLI_BIN` > PATH의 `terraform`. 없으면 `not_found` | 여러 버전을 쓰는 환경(tfenv 등)·테스트용 가짜 terraform |
| `--dir`은 `-chdir=<dir>`로 넘긴다. 경로 인자(계획 파일·`--var-file`·`--out`)는 terraform 규칙대로 `--dir` 기준 | terraform `-chdir`와 같은 뜻으로 둬야 헷갈리지 않는다 |
| 늘 `-no-color`. `-input=false`는 받는 명령(init·plan·apply·import)에만 — 나머지는 "flag provided but not defined"로 실패한다(1.9.8 확인). 모든 실행에 `TF_INPUT=0`·`TF_IN_AUTOMATION=1` | 입력을 기다리며 멈추지 않게. `TF_IN_AUTOMATION`은 "terraform apply를 실행하라" 같은 안내를 뺀다(우리 명령이 아니다) |
| 사람 모드는 terraform 출력을 그대로 흘리고, `--agent`·`--json`은 `-json`이 있는 명령(version·validate·plan·apply·show·output)은 `-json`으로 불러 읽는다. 텍스트만 내는 명령은 `output` 필드에 담는다 | 사람에게는 terraform의 diff가 가장 읽기 좋다. 에이전트에는 요약·진단이 구조로 필요하다 |
| `plan`은 늘 `-detailed-exitcode` — 종료 2(변경 있음)도 성공, `has_changes`로 알린다 | 변경 여부를 텍스트에서 추측하지 않는다. apply가 "변경 없음"을 판단하는 근거이기도 하다 |
| **`apply`·`destroy`는 `-auto-approve`를 쓰지 않는다.** 계획 파일이 있으면 그 계획만 적용하고, 없으면 임시 파일에 계획(`plan -out`, destroy는 `-destroy`)을 세워 보여 준 뒤 확인을 받고 그 파일을 적용한다. 변경이 없으면 적용하지 않는다 | 확인한 계획과 적용하는 내용이 같아야 한다 — `apply -auto-approve`는 확인 뒤 새로 계획한다. 저장한 계획은 terraform이 묻지 않으므로 `-auto-approve`가 필요 없다 |
| 확인 프롬프트: 열린 되돌릴 수 없는 명령은 모두 `[y/N]`을 stderr로 묻는다(`--yes`·`--agent`면 생략). `--json`만(에이전트 아님)이면 물을 수 없어 `--yes`가 없으면 `usage`. 답이 y가 아니거나 입력이 없으면 "취소했습니다." 종료 0 | `cli/github` `cliutil.Confirm`과 같은 모양. stdout을 결과에 남기려고 stderr로 묻는다 |
| terraform이 스스로 묻는 명령(`state replace-provider`·`force-unlock`)은 우리 확인 뒤 `-auto-approve`·`-force`를 넘긴다 | `TF_INPUT=0`이면 terraform은 묻지 못하고 실패한다. 확인은 terraform-cli가 한 번 한다 |
| **민감 값**: `output`·`show`·`state show`의 JSON은 terraform이 sensitive로 표시한 값을 `"(sensitive value)"`로 가린다(`output`은 `redacted: true`도). `--show-sensitive`면 그대로 | terraform은 `-json`에 민감 값을 평문으로 쓴다(`output -json`·`show -json` 확인). 에이전트 결과는 대화·로그에 남는다. 사람용 텍스트는 terraform이 이미 가린다(`output <이름>`만 terraform이 값을 그대로 내므로 우리가 가린다) |
| 가리는 범위: `values`/`sensitive_values`, `before`·`after`/`*_sensitive`, `"sensitive": true`인 객체의 `value`·`default`·상수 식, 계획 `variables` 중 선언이 sensitive인 것 | terraform JSON에서 민감 표시가 붙는 자리 전부. terraform이 표시하지 않은 값(민감 입력에서 나온 공급자 속성 등)은 가리지 못한다 — 「알려진 한계」 |
| `fmt`는 기본 `-check -diff`(바꾸지 않음), `--write`면 고쳐 쓴다 — 막지 않는다 | 포맷만 바뀌고 버전 관리로 되돌릴 수 있다 |
| `fmt` 검사에서 맞지 않는 파일이 있으면(terraform 종료 3) `terraform` 오류 — 파일 목록은 message, diff는 `error.output` | CI·스크립트가 종료 코드로 알 수 있어야 한다 |
| `validate`가 오류를 내면 `terraform` 오류 — 진단은 `error.diagnostics` | 같은 이유. 성공이면 `valid: true`와 경고 진단 |
| `untaint`는 막지 않는다. `taint`는 막는다 | taint는 상태를 바로 바꾸고 다음 apply(누가 하든)가 리소스를 지우고 다시 만든다. untaint는 그 표시를 지워 재생성을 취소할 뿐이다(지우는 것이 없다) |
| `state rm`·`state mv`의 `--dry-run`은 막지 않는다(확인도 없음) | 무엇이 바뀔지 보여 줄 뿐이다 |
| 플래그 하나가 더 위험한 경우는 `"<경로> --<플래그>"`를 따로 허용해야 한다: `state push --force`, `workspace delete --force` | `pkg/guard` 규칙. `--force`는 계보 검사·남은 리소스 검사를 건너뛴다 |
| `workspace new`·`select`는 막지 않는다 | 되돌릴 수 있다(select로 돌아가기, 빈 워크스페이스는 delete — 그건 막힘) |
| `init -reconfigure`는 막지 않는다. `-migrate-state`는 두지 않는다 | reconfigure는 상태를 옮기지 않는다. 상태 옮기기는 사람이 terraform으로 직접 한다 |
| Ctrl-C는 terraform에 맡기고 terraform-cli는 끝날 때까지 기다린다 | terraform이 작업을 멈추고 상태 잠금을 푼다. 부모가 먼저 죽으면 터미널을 잃은 terraform이 남는다 |
| `console`·`refresh`·`login`·`logout`·`providers lock/mirror/schema`·`test`·`get`·`metadata`는 두지 않는다 | 요구 목록 밖. `refresh`는 `apply --refresh-only`(막힘)로, 차이만 보려면 `plan --refresh-only` |

## 명령

전역 플래그: `--dir`(→ `-chdir`), `--terraform-bin`, `--agent`, `--json`.

| 명령 | terraform 호출 | 막힘(허용 목록 경로) |
|---|---|---|
| `version` | `version [-json]` | |
| `init [--backend-config …] [--upgrade] [--reconfigure]` | `init -input=false …` | |
| `validate` | `validate [-json]` | |
| `fmt [--write] [--recursive] [대상…]` | `fmt -check -diff …` / `fmt -write=true -list=true …` | |
| `plan [--out F] [--var k=v] [--var-file F] [--target A] [--replace A] [--refresh-only] [--destroy]` | `plan -input=false [-json] -detailed-exitcode …` | |
| `apply [계획 파일] [--var …] [--target …] [--replace …] [--refresh-only] [--yes]` | (계획 파일 없으면 `plan -out=<임시>` →) `apply -input=false [-json] <계획 파일>` | `apply` |
| `destroy [--var …] [--target …] [--yes]` | `plan -destroy -out=<임시>` → `apply <임시>` | `destroy` |
| `show [파일] [--show-sensitive]` | `show [-json] [파일]` | |
| `output [이름] [--show-sensitive]` | `output -json` | |
| `state list [--id ID] [주소…]` | `state list …` | |
| `state show <주소> [--show-sensitive]` | 사람: `state show <주소>`, JSON: `show -json`에서 찾음 | |
| `state rm <주소…> [--dry-run] [--yes]` | `state rm …` | `state rm`(--dry-run은 열림) |
| `state mv <원래> <새> [--dry-run] [--yes]` | `state mv …` | `state mv`(--dry-run은 열림) |
| `state push <파일> [--force] [--yes]` | `state push [-force] <파일>` | `state push`, `state push --force` |
| `state replace-provider <원래> <새> [--yes]` | `state replace-provider -auto-approve …` | `state replace-provider` |
| `providers` | `providers` | |
| `graph [--type T] [--plan F]` | `graph …` | |
| `workspace list`·`show`·`new <이름>`·`select <이름>` | `workspace …` | |
| `workspace delete <이름> [--force] [--yes]` | `workspace delete [-force] <이름>` | `workspace delete`, `workspace delete --force` |
| `import <주소> <id> [--var …] [--yes]` | `import -input=false …` | `import` |
| `taint <주소> [--yes]` | `taint <주소>` | `taint` |
| `untaint <주소>` | `untaint <주소>` | |
| `force-unlock <잠금 ID> [--yes]` | `force-unlock -force <ID>` | `force-unlock` |

모든 호출에 `-no-color`가 붙고(위 표에서 생략), `--dir`이면 맨 앞에 `-chdir=<dir>`.

처리 순서(막힌 명령): 플래그 파싱 → **`pkg/guard`(막히면 여기서 끝, terraform을 찾지도 부르지도 않는다)** → terraform 찾기 → (apply·destroy: 계획) → 확인 → 실행 → 출력.

## 출력 계약 (`--agent`)

`pkg/agent` 봉투. `--agent`면 결과와 오류 모두 stdout에 JSON(들여쓰기 2칸). `--json`(에이전트 아님)은 봉투 없이 `data`만, 오류는 stderr 한 줄.

| 명령 | `data` |
|---|---|
| `version` | `terraform version -json` 그대로 |
| `validate` | `{valid, error_count, warning_count, diagnostics[]}` |
| `fmt` | `{formatted, written, files[]}` |
| `plan` | `{operation, add, change, destroy, import, resource_changes[{address, action, reason?, previous_address?}], resource_drift[]?, output_changes[{name, action, sensitive}]?, diagnostics[], terraform_version, has_changes, plan_file?}` |
| `apply`·`destroy` | `{plan?(위 plan), applied, apply?(같은 요약 + applied[{address, action, id}]·failed[])}` — 변경이 없으면 `applied: false`, `apply` 없음 |
| `show` | `terraform show -json`(민감 값 가림) |
| `output` | `[{name, sensitive, type, value, redacted?}]` + `meta.total`. 이름을 주면 그 하나 |
| `state list` | `["주소", …]` + `meta.total` |
| `state show` | `show -json`의 그 리소스 객체(민감 값 가림) |
| `workspace list` | `[{name, current}]` + `meta.total` |
| 그 밖(`init`·`providers`·`graph`·`workspace show/new/select/delete`·`import`·`state rm/mv/push/replace-provider`·`taint`·`untaint`·`force-unlock`) | `{command, address?, id?, workspace?, dry_run?, output}` — `output`은 terraform stdout |

진단: `{severity, summary, detail?, address?, filename?, line?, column?}`. terraform의 `snippet`은 뺀다(`values`에 변수 값이 들어갈 수 있다).

실패:

```json
{"status":"error","error":{"code":"terraform","message":"terraform plan가 종료 코드 1로 끝났습니다: …","exit_code":1,"diagnostics":[…]}}
```

| `error.code` | 뜻 | 종료 코드 |
|---|---|---|
| `terraform` | terraform이 0이 아닌 코드로 끝났다(validate 오류·fmt 불일치·plan/apply 실패 포함) 또는 출력을 읽지 못했다. `exit_code`(terraform의 종료 코드)·`diagnostics`·`output`(fmt diff)이 붙는다 | 1 |
| `usage` | 명령행 오류 — 인자 수, 모르는 플래그, 함께 쓸 수 없는 플래그, `--json`인데 `--yes` 없음 | 2 |
| `not_allowed` | 허용 목록에 없어 막힘(허용 목록 파일이 깨졌을 때도 — 아무것도 열지 않는다) | 3 |
| `not_found` | terraform 실행 파일이 없다 | 4 |

사람 모드에서 terraform이 실패하면 terraform의 오류는 이미 터미널에 나왔으므로 stderr에 "terraform <명령>가 종료 코드 N로 끝났습니다" 한 줄만 더한다.

## 확인

- 단위 테스트: 가짜 `terraform` 셸 스크립트(`TERRAFORM_CLI_BIN`)가 인자를 기록하고 미리 둔 출력을 낸다 — 명령별 인자 조립, 막힘(호출 0회)·열림, 확인 프롬프트(n·EOF·y·`--yes`·`--agent`·`--json`), `-auto-approve`를 넘기지 않음, 계획 파일 절대 경로·정리. `internal/tfjson/testdata`는 terraform 1.9.8 실제 출력.
- 실제 terraform 1.9.8(`terraform_data` 리소스)로 plan·apply(계획 → 확인 → 적용)·destroy·output·state show·taint·untaint 손 확인(2026-11-04).

## 알려진 한계

- terraform이 sensitive로 표시하지 않은 값은 가리지 못한다 — 예: 민감 입력을 그대로 내는 `terraform_data.output`, 공급자가 민감 표시하지 않은 속성. `show -json` 계획의 리소스 식 `constant_value`도 출력·변수가 아니면 가리지 않는다.
- `apply`(계획 파일 없음)는 plan과 apply 두 번 terraform을 부르므로 상태 잠금도 두 번 잡는다. 그 사이 다른 apply가 끼면 저장한 계획이 낡아 terraform이 적용을 거절한다(안전한 쪽).
- `init` 등 텍스트만 내는 명령의 `--agent` 결과는 terraform 텍스트(`output`)다.

## 범위 밖

- terraform-mcp(`go-mcp-server`의 `services/terraform-mcp`) — 계획 5단계, 별도 저장소·PR.
- 원격 실행(HCP Terraform run API)·상태 백엔드 직접 접근.
