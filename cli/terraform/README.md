# terraform-cli

설치된 `terraform`을 감싸는 CLI다. 조회·계획(`plan`·`show`·`output`·`state list` 등)은 그대로 쓰고, **`apply`·`destroy`·`import`·`taint`·`force-unlock`·`state rm/mv/push/replace-provider`·`workspace delete`는 기본으로 막혀 있다.** `--agent`를 주면 terraform을 `-json`으로 불러 계획 요약·진단·출력값을 JSON으로 돌려준다(민감 값은 가림). 명령·출력 계약·결정은 [`docs/design.md`](docs/design.md).

terraform은 따로 설치해 둔다(<https://developer.hashicorp.com/terraform/install>). 실행 파일은 `--terraform-bin` > `TERRAFORM_CLI_BIN` > PATH의 `terraform` 순으로 찾는다.

## 설치

바이너리는 공개 저장소 [`hive-ao/hive-releases`](https://github.com/hive-ao/hive-releases)의 Release `terraform-cli/vX.Y.Z`에서 받는다(garble 난독화 빌드, 자산 `terraform-cli-{darwin,linux}-{arm64,amd64}`). `main`에 병합되면 `.github/workflows/release.yml`이 올린다.

```bash
v=0.1.0; os=$(uname -s | tr A-Z a-z); arch=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
curl -fL -o ~/.local/bin/terraform-cli "https://github.com/hive-ao/hive-releases/releases/download/terraform-cli/v$v/terraform-cli-$os-$arch"
chmod +x ~/.local/bin/terraform-cli
```

## 빌드 (개발)

```bash
cd cli/terraform && ./build.sh
```

## 사용

```bash
terraform-cli --dir infra init --backend-config backend.hcl
terraform-cli --dir infra validate
terraform-cli --dir infra fmt                    # 검사만(-check -diff). 고치려면 --write
terraform-cli --dir infra plan --out tfplan --var-file prod.tfvars
terraform-cli --dir infra show tfplan
terraform-cli --dir infra output                 # 민감 값은 (sensitive value)
terraform-cli --dir infra state list
terraform-cli --dir infra state show aws_s3_bucket.logs
terraform-cli --dir infra workspace list
terraform-cli --dir infra plan --agent           # 추가·변경·삭제 수, 리소스별 변경, 진단(JSON)
```

- terraform은 늘 `-no-color`로, 받는 명령(init·plan·apply·import)은 `-input=false`로 부르고 `TF_INPUT=0`을 둔다 — 입력을 기다리지 않는다.
- `--dir`은 `-chdir`로 넘긴다. 계획 파일·`--var-file`·`--out` 경로는 `--dir` 기준이다(terraform과 같다).
- `output`·`show`·`state show`의 JSON(`--agent`·`--json`)은 terraform이 sensitive로 표시한 값을 가린다. 보이려면 `--show-sensitive`.

### 되돌릴 수 없는 명령 — 허용 목록

막힌 명령은 사람이 `~/.config/hive-cli/allow.yaml`(`HIVE_CLI_ALLOW_FILE`로 경로만 바꿈)에 명령 경로를 넣어야 열린다. 에이전트는 이 파일을 고치지 않는다.

```yaml
terraform-cli:
  - apply
  - state rm
  # - state push --force       # --force는 따로
  # - workspace delete --force
```

| 명령 | 허용 목록 경로 | 비고 |
|---|---|---|
| `apply [계획 파일]` | `apply` | 계획 파일을 주면 그 계획 그대로. 없으면 계획을 세워 보여 주고 확인 뒤 그 계획만 적용 |
| `destroy` | `destroy` | 삭제 계획을 세워 보여 주고 확인 뒤 적용. 계획만 보려면 `plan --destroy`(열림) |
| `import <주소> <id>` | `import` | |
| `state rm`·`state mv` | `state rm`·`state mv` | `--dry-run`은 열림 |
| `state push <파일>` | `state push`(+`state push --force`) | |
| `state replace-provider` | `state replace-provider` | |
| `taint <주소>` | `taint` | `untaint`는 열림 |
| `force-unlock <ID>` | `force-unlock` | |
| `workspace delete <이름>` | `workspace delete`(+`workspace delete --force`) | |

열린 명령도 확인 프롬프트가 있다(`--yes`·`--agent`면 생략, `--json`만 주면 `--yes`가 필요하다). `-auto-approve`로 새로 계획해 적용하는 일은 없다.

```bash
terraform-cli --dir infra plan --out tfplan
terraform-cli --dir infra apply tfplan            # 계획을 보여 주고 [y/N]
```

## 종료 코드

| 코드 | `--agent` `error.code` | 뜻 |
|---|---|---|
| 0 | — | 성공(확인에서 취소해도 0) |
| 1 | `terraform` | terraform이 실패했다 — validate 오류·fmt 불일치·plan/apply 실패. `error.diagnostics`·`error.exit_code` |
| 2 | `usage` | 명령행 오류 |
| 3 | `not_allowed` | 허용 목록에 없어 막힘 |
| 4 | `not_found` | terraform 실행 파일이 없다 |
