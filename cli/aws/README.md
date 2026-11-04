# go-aws-cli

`go-integrations-sdk/pkg/aws`(공식 `aws-sdk-go-v2` 기반 조회 클라이언트) 위에 얹은 읽기 전용 CLI다. 바이너리 이름은 공식 `aws` 명령과 겹치지 않게 `aws-ro-cli`다. 사람이 쓰는 모드와, n8n·Claude Code·MCP 서버가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**조회 전용이다.** 생성·수정·삭제는 없다. S3 객체 본문과 SSM 파라미터 값은 읽지 않는다. 값을 읽는 것은 `secrets get`(Secrets Manager) 하나뿐이다. 쓰기 기능은 필요가 생길 때 하나씩 더한다.

## 빌드 및 설치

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
| `error` | 그 밖 | 1 |

## 릴리스

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리 네 개(`aws-ro-cli-<os>-<arch>`)를 빌드해 Release에 올린다. linux 바이너리는 `CGO_ENABLED=0`이다. 비공개 SDK는 시크릿 `SDK_GITHUB_TOKEN`으로 받는다.
