# go-aws-cli

`go-integrations-sdk/pkg/aws`(공식 `aws-sdk-go-v2` 기반 조회 클라이언트) 위에 얹은 읽기 전용 CLI다. 바이너리 이름은 공식 `aws` 명령과 겹치지 않게 `aws-ro-cli`다. 사람이 쓰는 모드와, n8n·Claude Code·MCP 서버가 호출하는 AI 에이전트 모드(`--agent`)를 함께 지원한다.

**조회 전용이다.** 생성·수정·삭제는 없다. S3 객체 본문과 SSM 파라미터 값은 읽지 않는다. 쓰기 기능은 필요가 생길 때 하나씩 더한다.

## 빌드 및 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 `dist/`에 빌드하고 현재 아키텍처의 것을 `~/.local/bin/aws-ro-cli`로 설치한다(`~/.local/bin`이 `PATH`에 있어야 한다).

### 로컬 개발

SDK는 `pkg/aws/v0.1.0` 태그로 고정돼 있어 `go.work` 없이 빌드된다. 비공개 모듈이라 `GOPRIVATE=github.com/hive-ao/*`가 필요하다.

SDK를 함께 고칠 때만 저장소 루트에 `go.work`를 둔다(`.gitignore`에 있어 커밋되지 않는다).

```text
go 1.25.0

use .

replace github.com/hive-ao/go-integrations-sdk/pkg/aws v0.1.0 => ../go-integrations-sdk/pkg/aws
```

```bash
go build ./... && go vet ./... && gofmt -l . && go test ./...
```

## 인증

AWS 표준 자격증명 체인을 쓴다 — 환경변수, `~/.aws/credentials`·`~/.aws/config`의 프로필, SSO, 인스턴스 역할. 이 도구는 자격증명을 저장하지 않고 설정 파일도 없다.

| 환경변수 | 플래그 | 설명 |
|---|---|---|
| `AWS_PROFILE` | `--profile` | 공유 설정의 프로필 |
| `AWS_REGION` | `--region` | 리전 (프로필에 설정돼 있으면 생략) |
| `AWS_RO_CLI_AGENT_MODE` | `--agent` | 항상 JSON |

그 밖의 전역 플래그: `--timeout`(기본 30s), `--json`, `--yaml`.

## 명령

| 명령 | API | 설명 |
|---|---|---|
| `whoami` | STS GetCallerIdentity | 지금 어느 계정·역할인지 |
| `ec2 list [--state] [--tag k=v] [--limit]` | EC2 DescribeInstances | 인스턴스. `--state`는 쉼표 구분, `--tag`는 반복(AND) |
| `ecs services <cluster> [--limit]` | ECS ListServices+DescribeServices | 원하는 수·실행 수·배포 상태 |
| `ecs tasks <cluster> [--service] [--limit]` | ECS ListTasks+DescribeTasks | 태스크 상태·중지 사유 |
| `logs tail <group> [--since 15m] [--filter] [--limit]` | CloudWatch Logs FilterLogEvents | 기본 최근 15분·100줄 |
| `s3 ls <bucket> [--prefix] [--limit]` | S3 ListObjectsV2 | 키·크기·수정 시각 |
| `rds list [--limit]` | RDS DescribeDBInstances | DB 인스턴스 |
| `ssm list [--path] [--limit]` | SSM DescribeParameters | 이름·타입·버전·수정 시각 (값 없음) |

목록은 기본 50건, 최대 500건(`--limit`).

```bash
aws-ro-cli whoami --profile dev --region ap-northeast-2
aws-ro-cli ec2 list --state running --tag env=prod
aws-ro-cli ecs services my-cluster --agent
aws-ro-cli logs tail /ecs/my-app --since 1h --filter ERROR --limit 50
aws-ro-cli ssm list --path /app/prod/
```

## AI 에이전트 모드

`--agent`(또는 `AWS_RO_CLI_AGENT_MODE=true`)면 항상 JSON이다.

```json
{"status": "success", "data": {"instances": [{"id": "i-0abc", "state": "running"}]}, "meta": {"total": 1}}
```

오류는 stderr에 `{"status":"error","error":{"code":"…","message":"…"}}`로 나온다.

| code | 원인 | 종료 코드 |
|---|---|---|
| `auth` | 자격증명 없음·만료, AccessDenied 등 권한 거부 | 2 |
| `invalid_argument` | 잘못된 `--tag`, 리전 없음, 없는 프로필, 검증 오류 | 3 |
| `not_found` | 없는 버킷·로그 그룹·클러스터 등 | 4 |
| `quota` | 스로틀링·한도 초과 | 5 |
| `timeout` · `network` | 제한 시간 초과 · 연결 실패 | 6 |
| `error` | 그 밖 | 1 |

## 릴리스

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리 네 개(`aws-ro-cli-<os>-<arch>`)를 빌드해 Release에 올린다. linux 바이너리는 `CGO_ENABLED=0`이다. 비공개 SDK는 시크릿 `SDK_GITHUB_TOKEN`으로 받는다.
