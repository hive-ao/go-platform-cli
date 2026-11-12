# go-platform-cli

CLI 모노레포. 파편화된 go-*-cli를 한곳에 모아 관리한다. CLI 하나가 `cli/<이름>/`의 Go 모듈 하나다. 구조와 규칙은 [docs/design.md](docs/design.md).

## CLI

| CLI | 바이너리 | 하는 일 |
|---|---|---|
| [cli/aws](cli/aws) | `aws-ro-cli` | AWS 읽기 전용 조회(Secrets Manager 값 조회 포함) — 타입 명령에 없는 `<서비스> <작업>`은 공식 aws CLI v2로 넘긴다(`describe-`·`list-`·`get-`만, 값 노출 작업은 막음) |
| [cli/client](cli/client) | `client-cli` | HTTP(S)·TCP·UDP·TLS·DNS·WebSocket 통신(curl 대체) — HTTP DELETE는 허용 목록 |
| [cli/cloudflare](cli/cloudflare) | `cloudflare-cli` | Cloudflare 존·DNS·Workers·Pages 조회, DNS 레코드 추가 |
| [cli/docker](cli/docker) | `docker-cli` | 설치된 docker 감쌈 — 컨테이너·이미지·compose 조회·실행, rm·prune·push 등은 허용 목록 |
| [cli/dooray](cli/dooray) | `dooray-cli` | Dooray 프로젝트·업무·위키·드라이브·메신저 조회·등록·수정 |
| [cli/ga4](cli/ga4) | `ga4-cli` | GA4 계정·속성·보고서 조회 |
| [cli/git](cli/git) | `git-cli` | 여러 git 저장소에 같은 git 명령을 한꺼번에 |
| [cli/github](cli/github) | `github-cli` | GitHub 저장소·이슈·PR·라벨·Actions 관리(GHES는 프로필) |
| [cli/gitlab](cli/gitlab) | `gitlab-cli` | Self-hosted GitLab 프로젝트·MR·이슈·파이프라인 관리 |
| [cli/grafana](cli/grafana) | `grafana-cli` | Grafana 대시보드·Loki·Prometheus·알림·Tempo 조회 |
| [cli/kafka](cli/kafka) | `kafka-cli` | Kafka 클러스터·토픽·컨슈머 그룹 조회 |
| [cli/mariadb](cli/mariadb) | `mariadb-cli` | MariaDB에 SQL 한 문장 — DELETE·DROP·TRUNCATE 차단 |
| [cli/quality](cli/quality) | `quality-cli` | 커버리지 보고서에서 테스트가 지나지 않은 줄 조회 |
| [cli/slack](cli/slack) | `slack-cli` | Slack 채널·스레드·사용자 조회, 메시지 전송 |
| [cli/sonar](cli/sonar) | `sonar-cli` | SonarQube(Server·Cloud) 품질 게이트·이슈·커버리지 조회 |
| [cli/sqlite](cli/sqlite) | `sqlite-cli` | SQLite 파일 DB에 SQL 한 문장, 표 목록·스키마 — DELETE·DROP·REPLACE·VACUUM은 허용 목록 |
| [cli/terraform](cli/terraform) | `terraform-cli` | 설치된 terraform을 감싸 init·validate·fmt·plan·show·output·state 조회 — apply·destroy 등은 허용 목록 |
| [cli/youtube](cli/youtube) | `youtube-cli` | YouTube 채널·영상 업로드·재생목록·댓글·통계 |

## 되돌릴 수 없는 명령 — 허용 목록

삭제·초기화·강제 push처럼 되돌릴 수 없는 명령은 **기본으로 막혀 있다.** 사람이 `~/.config/hive-cli/allow.yaml`에 바이너리 이름 아래로 명령 경로를 넣으면 그 명령만 열린다(MCP도 같은 파일을 따른다).

```yaml
github-cli:
  - repo delete
gitlab-cli:
  - mr merge --remove-source-branch
  - pipeline schedule update --unset-var
git-cli:
  - reset --hard
docker-cli:
  - compose down --volumes
```

범용 호출 `api` 명령(aws·client·docker·git·kafka·mariadb·quality·sqlite·terraform 제외 9개 CLI)은 GET·HEAD를 그대로 보내고, POST·PUT·PATCH는 `api <METHOD>`(slack은 `api <API 메서드>`)가 있을 때만 연다. DELETE와 값 노출 경로(CI 변수 등)는 열리지 않는다. `aws-ro-cli`의 공식 aws 바이패스는 `<서비스> <작업>`(예: `ec2 authorize-security-group-ingress`)을 넣는다.

```yaml
github-cli:
  - api POST
slack-cli:
  - api chat.postMessage
```

막힌 명령은 어느 파일에 무엇을 넣으면 열리는지 메시지로 알려 준다. 규칙은 [docs/design.md](docs/design.md) 「결정」.

## 개발

- 루트에서 `make build vet test`. 개발 중 설치는 `cd cli/<이름> && ./build.sh`.
- 릴리스: `develop` → `main` 병합 때 `.github/workflows/release.yml`이 바뀐 CLI만 태그 `cli/<이름>/vX.Y.Z`를 달고, garble 빌드본을 공개 저장소 [hive-ao/hive-releases](https://github.com/hive-ao/hive-releases)의 `<공개 접두>/vX.Y.Z` Release에 올린다. 사용자는 거기서 받는다. CLI 목록·공개 접두는 [scripts/release/clis.tsv](scripts/release/clis.tsv).
