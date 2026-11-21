# go-aws-cli

`go-integrations-sdk/pkg/aws`(공식 `aws-sdk-go-v2` 기반 조회 클라이언트) 위에 얹은 읽기 전용 CLI다. 바이너리 이름은 공식 `aws` 명령과 겹치지 않게 `aws-ro-cli`다. 사람이 쓰는 모드와, n8n·Claude Code·MCP 서버가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**기본은 조회 전용이다.** 타입 명령(아래 「명령」)은 조회만 한다. 타입 명령에 없는 `<서비스> <작업>`은 공식 `aws` CLI v2로 넘기되(「공식 aws 바이패스」) 조회 작업만 그대로 보내고, 쓰기 작업은 사람이 `allow.yaml`에 적은 것만 열린다. S3 객체 본문·SSM 복호화 값·시크릿 값 등 값을 내보내는 작업은 `allow.yaml`로도 열리지 않는다. 시크릿 값을 읽는 길은 `secrets get`(Secrets Manager) 하나뿐이다.

## 빌드 및 설치

공식 aws CLI v2(`aws`)가 `PATH`에 있어야 바이패스가 돈다 — 없으면 실행 전에 「공식 aws CLI v2가 필요합니다」와 설치 주소를 알리고 `error`(종료 코드 1)로 끝난다. 타입 명령은 aws CLI 없이 동작한다.

```bash
./build.sh
```

arm64/amd64 바이너리를 `dist/`에 빌드하고 현재 아키텍처의 것을 `~/.local/bin/aws-ro-cli`로 설치한다(`~/.local/bin`이 `PATH`에 있어야 한다).

### 로컬 개발

SDK는 `pkg/aws/v0.2.0` 태그로 고정돼 있어 `go.work` 없이 빌드된다. 비공개 모듈이라 `GOPRIVATE=github.com/hive-ao/*`가 필요하다.

SDK를 함께 고칠 때만 저장소 루트에 `go.work`를 둔다(`.gitignore`에 있어 커밋되지 않는다).

```text
go 1.25.0

use .

replace github.com/hive-ao/go-integrations-sdk/pkg/aws v0.2.0 => ../go-integrations-sdk/pkg/aws
```

```bash
go build ./... && go vet ./... && gofmt -l . && go test ./...
```

## 인증

자격증명은 **aws-ro-cli 설정 파일의 프로필만** 쓴다 — `~/.aws-ro-cli/config.yaml`(권한 600, `--config`로 경로를 바꾼다). 환경변수 `AWS_*`, `~/.aws/credentials`·`~/.aws/config`, SSO, 인스턴스 역할은 보지 않는다.

`AWS_CLI_CONFIG_DATA` 환경변수에 설정 파일과 같은 YAML 내용을 넣으면 설정 파일(`--config` 포함)을 읽지 않고 그 값으로 동작한다 — 디스크에 설정을 남기지 않고 쓸 때 쓴다. 개별 환경변수·플래그가 그 위에 덮고, 빈 값은 없는 것으로 본다. 이 값이 있으면 설정을 파일에 저장하는 명령은 종료 코드 2로 거절한다.

```yaml
default:
  profile: default        # --profile·AWS_RO_CLI_PROFILE이 없을 때 쓸 프로필
profiles:
  default:
    access_key_id: AKIA…
    secret_access_key: …
    region: ap-northeast-2
  prod:
    access_key_id: AKIA…
    secret_access_key: …
    region: ap-northeast-2
```

프로필은 `--profile` → `AWS_RO_CLI_PROFILE` → `default.profile` → `default` 순으로 고른다. 그 프로필이 없거나 `access_key_id`·`secret_access_key`가 비면 `auth`(종료 코드 2)로 끝나고 메시지에 넣을 명령을 알려 준다. `--region`은 그 호출만 프로필의 `region`을 덮고, 둘 다 비면 `invalid_argument`(종료 코드 3)다.

프로필은 `config init`으로 넣는다. 키는 플래그로 받지 않는다 — 환경변수 `AWS_RO_CLI_ACCESS_KEY_ID`·`AWS_RO_CLI_SECRET_ACCESS_KEY`로 넘기거나, 비어 있으면 터미널에서 숨김 입력으로 받는다. 이 두 환경변수는 `config init`의 입력일 뿐, 다른 명령은 읽지 않는다. 그 프로필만 쓰고 다른 프로필과 `default.profile`은 그대로 둔다(`default.profile`이 없을 때만 `default`로 채운다). `--region`을 생략하면 기존 리전을 두고, 없으면 `ap-northeast-2`다.

```bash
aws-ro-cli config init --profile prod --region ap-northeast-2
aws-ro-cli config profile list            # NAME·REGION·DEFAULT (키는 출력하지 않는다)
aws-ro-cli config profile list --agent    # {"status":"success","data":[{"name","region","default"}]}
```

| 환경변수 | 플래그 | 설명 |
|---|---|---|
| — | `--config` | 설정 파일 경로 (기본 `~/.aws-ro-cli/config.yaml`) |
| `AWS_RO_CLI_PROFILE` | `--profile` | 설정 파일의 프로필 |
| — | `--region` | 이 호출만 쓸 리전 (기본은 프로필의 `region`) |
| `AWS_RO_CLI_AGENT_MODE` | `--agent` | 항상 JSON |

그 밖의 전역 플래그: `--timeout`(기본 30s), `--json`, `--yaml`.

## 명령

| 명령 | API | 설명 |
|---|---|---|
| `config init [--profile] [--region]` | — | 프로필의 키·리전을 설정 파일에 저장 |
| `config profile list` | — | 프로필 이름·리전·기본 여부 (키 없음) |
| `whoami` | STS GetCallerIdentity | 지금 어느 계정·역할인지 |
| `ec2 list [--state] [--tag k=v] [--limit]` | EC2 DescribeInstances | 인스턴스. `--state`는 쉼표 구분, `--tag`는 반복(AND) |
| `ecs services <cluster> [--limit]` | ECS ListServices+DescribeServices | 원하는 수·실행 수·배포 상태 |
| `ecs tasks <cluster> [--service] [--limit]` | ECS ListTasks+DescribeTasks | 태스크 상태·중지 사유 |
| `codedeploy deployments <app> <group> [--limit]` | CodeDeploy ListDeployments+BatchGetDeployments | 배포 그룹의 최근 배포(최신 순) — 상태·시각·생성 주체·리비전·오류. 기본 10건, 최대 100건 |
| `ecr repos <name>...` | ECR DescribeRepositories | 이름 필수(권한이 리포 ARN으로 좁혀짐). 없는 리포는 `found=false`로 표시 |
| `ecr images <repo> [--limit]` | ECR DescribeImages | 이미지의 태그·digest·push 시각(최신 순). 기본 20건, 최대 1000건 |
| `ecr policy <repo>... [--registry-id]` | ECR GetRepositoryPolicy | 리포별 정책 원문. 행마다 `status`로 `policy`·`no_policy`(정책 없음)·`no_repository`(리포 없음)를 구분. 필요 권한 `ecr:GetRepositoryPolicy` |
| `logs tail <group> [--since 15m] [--filter] [--limit]` | CloudWatch Logs FilterLogEvents | 기본 최근 15분·100줄 |
| `s3 ls <bucket> [--prefix] [--limit]` | S3 ListObjectsV2 | 키·크기·수정 시각 |
| `rds list [--limit]` | RDS DescribeDBInstances | DB 인스턴스 |
| `ssm list [--path] [--limit]` | SSM DescribeParameters | 이름·타입·버전·수정 시각 (값 없음) |
| `secrets list [--prefix] [--limit]` | Secrets Manager ListSecrets | 이름·설명·변경 시각 (값 없음). 필요 권한 `secretsmanager:ListSecrets` |
| `secrets get <secret-id> [--key <JSON 키>]` | Secrets Manager GetSecretValue | 값만 표준 출력(파이프용). `--key`는 JSON 객체 시크릿의 키 하나만 — JSON이 아니거나 키가 없으면 `invalid_argument`(오류에 값을 싣지 않는다). `--agent`는 `{name, version_id, [key], value}`. 바이너리 시크릿은 지원하지 않는다. 필요 권한 `secretsmanager:GetSecretValue` |

목록은 기본 50건, 최대 500건(`--limit`) — `codedeploy deployments`만 기본 10건·최대 100건, `ecr images`는 기본 20건·최대 1000건.

```bash
aws-ro-cli whoami --profile dev --region ap-northeast-2
aws-ro-cli ec2 list --state running --tag env=prod
aws-ro-cli ecs services my-cluster --agent
aws-ro-cli codedeploy deployments my-app my-group --limit 3 --agent
aws-ro-cli ecr repos my/repo other/repo --agent
aws-ro-cli ecr images my/repo --limit 3 --agent
aws-ro-cli ecr policy my/repo other/repo --agent
aws-ro-cli logs tail /ecs/my-app --since 1h --filter ERROR --limit 50
aws-ro-cli ssm list --path /app/prod/
aws-ro-cli secrets list --prefix abfi/
aws-ro-cli secrets get abfi/dev/application --key SOME_KEY
```

## 공식 aws 바이패스

타입 명령이 없는 `<서비스> <작업>`은 공식 `aws`로 넘긴다. 같은 이름의 타입 명령(`ec2 list`·`s3 ls`·`secrets get` …)이 있으면 타입 명령이 이기고, `config`·`whoami` 같은 aws-ro-cli 자체 명령은 넘기지 않는다.

```bash
aws-ro-cli ec2 describe-security-group-rules --filters Name=group-id,Values=sg-0123456789abcdef0
aws-ro-cli iam list-roles --query 'Roles[].RoleName' --profile prod
aws-ro-cli ec2 describe-security-groups --group-ids sg-0123 --agent
```

- **인증**: aws를 부를 때 자식 프로세스 환경에서 `AWS_*`를 모두 지우고 고른 프로필의 `AWS_ACCESS_KEY_ID`·`AWS_SECRET_ACCESS_KEY`·`AWS_REGION`·`AWS_DEFAULT_REGION`만 넣는다. `AWS_CONFIG_FILE`·`AWS_SHARED_CREDENTIALS_FILE`은 `/dev/null`, `AWS_PAGER=""`, `AWS_EC2_METADATA_DISABLED=true`라 사람의 `~/.aws`·SSO·인스턴스 역할로 새지 않는다.
- **플래그**: `--config`·`--profile`·`--region`·`--timeout`·`--json`·`--yaml`·`--agent`는 aws-ro-cli 것으로 읽고 aws에 넘기지 않는다(aws의 `--profile`은 쓸 수 없다). 그 밖의 플래그(`--filters`·`--query`·`--output` …)는 그대로 넘긴다.
- **출력**: 일반 모드는 aws의 표준 출력·표준 오류·종료 코드를 그대로 넘긴다(`--json`·`--yaml`은 `--output json|yaml`). `--agent`는 `--output json`으로 받아 `{"status":"success","data":<aws JSON>}`에 싣는다. 실패는 aws 표준 오류의 마지막 줄을 메시지로 `auth`(AccessDenied·UnauthorizedOperation·UnrecognizedClient·ExpiredToken 등)·`not_found`·`quota`·`network`·`invalid_argument`·`timeout`·`error`로 분류한다.

### 거름

허용 목록 방식이라 새 서비스가 생겨도 기본이 막힌다. 위에서부터 차례로 판정한다.

| 판정 | 대상 | 결과 |
|---|---|---|
| 막는 전역 플래그 | `--endpoint-url`(자격증명이 다른 호스트로 나감), `--ca-bundle`·`--no-verify-ssl`(TLS 검사 약화), `--cli-input-json`·`--cli-input-yaml`(값 노출 플래그를 그 안에 숨길 수 있음). 줄임 표기(`--endpoint`)도 같은 플래그로 본다 | `not_allowed`, `allow.yaml`로도 안 열림 |
| 값·자격증명 노출 작업 | `secretsmanager get-secret-value`·`batch-get-secret-value`, `ssm get-parameter`·`get-parameters`·`get-parameters-by-path`·`get-parameter-history`의 `--with-decryption`, `kms decrypt`·`generate-data-key*`, `sts assume-role*`·`get-session-token`·`get-federation-token`, `ecr get-login-password`·`get-authorization-token`, `ecr-public get-authorization-token`, `codeartifact get-authorization-token`, `eks get-token`, `rds generate-db-auth-token`, `s3api get-object*`, `s3 presign`, `sso get-role-credentials`, `cognito-identity get-credentials-for-identity`, `redshift get-cluster-credentials*`, `redshift-serverless get-credentials`, `lightsail get-instance-access-details`·`get-relational-database-master-user-password`, `glue get-connection*`(비밀번호), `lambda get-function*`(코드 URL·환경변수, `get-function-configuration` 포함), `ec2 get-password-data`, `ec2 describe-launch-template-versions`(UserData)·`autoscaling describe-launch-configurations`(UserData)·`ec2 get-launch-template-data`·`describe-spot-fleet-requests`·`describe-spot-instance-requests`(UserData), `ec2 describe-instance-attribute`의 `--attribute userData`(`=` 형태·접두 줄임 포함), `apigateway get-api-key`·`get-api-keys`의 `--include-value(s)` | `not_allowed`, `allow.yaml`로도 안 열림 |
| 조회 작업 | 작업 이름이 `describe-`·`list-`·`get-`으로 시작, `logs filter-log-events`·`logs tail`·`s3 ls` | 그대로 보냄 |
| 그 밖의 작업(쓰기 등) | 위에 없는 모든 작업 | `~/.config/hive-cli/allow.yaml`의 `aws-ro-cli`에 `"<서비스> <작업>"`이 정확히 있을 때만 보냄, 아니면 `not_allowed` |

```yaml
aws-ro-cli:
  - ec2 authorize-security-group-ingress
```

`not_allowed`는 종료 코드 7이고 aws는 실행하지 않는다. 허용 파일은 사람이 고치며 에이전트는 고치지 않는다.

## AI 에이전트 모드

`--agent`(또는 `AWS_RO_CLI_AGENT_MODE=true`)면 항상 JSON이다.

```json
{"status": "success", "data": {"instances": [{"id": "i-0abc", "state": "running"}]}, "meta": {"total": 1}}
```

오류는 stderr에 `{"status":"error","error":{"code":"…","message":"…"}}`로 나온다.

| code | 원인 | 종료 코드 |
|---|---|---|
| `auth` | 설정에 프로필·키 없음, 키 만료·무효, AccessDenied 등 권한 거부 | 2 |
| `invalid_argument` | 잘못된 `--tag`, 리전 없음, 검증 오류 | 3 |
| `not_found` | 없는 버킷·로그 그룹·클러스터 등 | 4 |
| `quota` | 스로틀링·한도 초과 | 5 |
| `timeout` · `network` | 제한 시간 초과 · 연결 실패 | 6 |
| `not_allowed` | 바이패스에서 막힌 작업·플래그, `allow.yaml`에 없는 쓰기 작업 | 7 |
| `error` | 그 밖(aws CLI 없음 등) | 1 |

바이패스를 일반 모드로 돌리면 aws가 낸 종료 코드(1·2·252·254·255 …)를 그대로 돌려준다.

## 릴리스

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리 네 개(`aws-ro-cli-<os>-<arch>`)를 빌드해 Release에 올린다. linux 바이너리는 `CGO_ENABLED=0`이다. 비공개 SDK는 시크릿 `SDK_GITHUB_TOKEN`으로 받는다.
