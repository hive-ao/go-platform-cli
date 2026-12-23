# go-platform-cli

CLI 모노레포. 파편화된 go-*-cli를 한곳에 모아 관리한다. CLI 하나가 `cli/<이름>/`의 Go 모듈 하나다. 구조와 규칙은 [docs/design.md](docs/design.md).

## CLI

| CLI | 바이너리 | 하는 일 |
|---|---|---|
| [cli/apple](cli/apple) | `apple-cli` | 맥의 메일·메모·캘린더(osascript)·iCloud 드라이브 읽기·쓰기(macOS 전용, 인증은 맥 권한) — `mail send`·덮어쓰기는 허용 목록 |
| [cli/aws](cli/aws) | `aws-ro-cli` | AWS 읽기 전용 조회(Secrets Manager 값 조회 포함) — 타입 명령에 없는 `<서비스> <작업>`은 공식 aws CLI v2로 넘긴다(`describe-`·`list-`·`get-`만, 값 노출 작업은 막음) |
| [cli/client](cli/client) | `client-cli` | HTTP(S)·TCP·UDP·TLS·DNS·WebSocket 통신(curl 대체) — HTTP DELETE는 허용 목록 |
| [cli/brave](cli/brave) | `brave-cli` | Brave Search API 웹·뉴스·이미지·동영상 검색, 자동완성, 요약 |
| [cli/cloudflare](cli/cloudflare) | `cloudflare-cli` | Cloudflare 존·DNS·Workers·Pages 조회, DNS 레코드 추가 |
| [cli/docker](cli/docker) | `docker-cli` | 설치된 docker 감쌈 — 컨테이너·이미지·compose 조회·실행, rm·prune·push 등은 허용 목록 |
| [cli/dooray](cli/dooray) | `dooray-cli` | Dooray 프로젝트·업무·위키·드라이브·메신저 조회·등록·수정 |
| [cli/ga4](cli/ga4) | `ga4-cli` | GA4 계정·속성·보고서 조회 |
| [cli/git](cli/git) | `git-cli` | 여러 git 저장소에 같은 git 명령을 한꺼번에 |
| [cli/github](cli/github) | `github-cli` | GitHub 저장소·이슈·PR·라벨·Actions 관리(GHES는 프로필) |
| [cli/gitlab](cli/gitlab) | `gitlab-cli` | Self-hosted GitLab 프로젝트·MR·이슈·파이프라인 관리 |
| [cli/google](cli/google) | `google-cli` | 구글 지메일·챗·캘린더·드라이브·킵·문서·시트·슬라이드·할일·연락처·설문지·미트·서치콘솔·광고 조회(OAuth) — 삭제·보내기·공유는 허용 목록 |
| [cli/grafana](cli/grafana) | `grafana-cli` | Grafana 대시보드·Loki·Prometheus·알림·Tempo 조회 |
| [cli/kafka](cli/kafka) | `kafka-cli` | Kafka 클러스터·토픽·컨슈머 그룹 조회 |
| [cli/mariadb](cli/mariadb) | `mariadb-cli` | MariaDB에 SQL 한 문장 — DELETE·DROP·TRUNCATE 차단 |
| [cli/notion](cli/notion) | `notion-cli` | Notion 검색·페이지·블록·데이터베이스·댓글·사용자 조회·작성 — archive는 허용 목록 |
| [cli/msgraph](cli/msgraph) | `m365-cli` | Microsoft 365 메일·캘린더·To Do·OneDrive·OneNote(Graph) — 보내기·초대 응답·공유 링크·덮어쓰기는 허용 목록 |
| [cli/quality](cli/quality) | `quality-cli` | 커버리지 보고서에서 테스트가 지나지 않은 줄 조회 |
| [cli/slack](cli/slack) | `slack-cli` | Slack 채널·스레드·사용자 조회, 메시지 전송 |
| [cli/sonar](cli/sonar) | `sonar-cli` | SonarQube(Server·Cloud) 품질 게이트·이슈·커버리지 조회 |
| [cli/sqlite](cli/sqlite) | `sqlite-cli` | SQLite 파일 DB에 SQL 한 문장, 표 목록·스키마 — DELETE·DROP·REPLACE·VACUUM은 허용 목록 |
| [cli/telegram](cli/telegram) | `telegram-cli` | 텔레그램 봇 API(메시지·파일·채팅·웹훅)와 사용자 계정 API(MTProto — 대화·메시지·검색·연락처) — 메시지 삭제·세션 폐기는 허용 목록 |
| [cli/terraform](cli/terraform) | `terraform-cli` | 설치된 terraform을 감싸 init·validate·fmt·plan·show·output·state 조회 — apply·destroy 등은 허용 목록 |
| [cli/weather](cli/weather) | `weather-cli` | Open-Meteo(키 없음) 날씨 예보·대기질·과거 관측·지명 찾기 — 읽기 전용 |
| [cli/youtube](cli/youtube) | `youtube-cli` | YouTube 채널·영상 업로드·재생목록·댓글·통계 |

## 설치

릴리스(`cli/<이름>/vX.Y.Z`)마다 [Releases](https://github.com/hive-ao/go-platform-cli/releases)에 실행 파일 외에 패키지가 함께 올라간다 — `<bin>`은 위 표의 바이너리 이름, `<ver>`는 `v`를 뗀 버전이다. 맥 전용 CLI는 darwin 자산만 있고 deb·rpm이 없다. 패키지는 이 기능이 들어간 뒤의 릴리스부터 붙는다(그 전 릴리스는 `<bin>-<os>-<arch>` 실행 파일 4개뿐).

```bash
# Homebrew(맥·리눅스) — 탭에 올라간 CLI만. formula 이름이 바이너리 이름이라 homebrew-core와 섞이지 않는다
brew install hive-ao/tap/<bin>

# Debian·Ubuntu(amd64·arm64)
curl -fsSLO https://github.com/hive-ao/go-platform-cli/releases/download/cli/<이름>/v<ver>/<bin>_<ver>_amd64.deb
sudo apt install ./<bin>_<ver>_amd64.deb

# RHEL·Fedora(x86_64·aarch64)
sudo dnf install https://github.com/hive-ao/go-platform-cli/releases/download/cli/<이름>/v<ver>/<bin>-<ver>-1.x86_64.rpm

# 그 밖 — tar.gz(<bin>과 LICENSE 두 파일)
curl -fsSL https://github.com/hive-ao/go-platform-cli/releases/download/cli/<이름>/v<ver>/<bin>-v<ver>-<os>-<arch>.tar.gz | tar -xz
install -m 0755 <bin> ~/.local/bin/
```

받은 파일은 같은 Release의 `SHA256SUMS`로 검증한다(`sha256sum -c`, 맥은 `shasum -a 256 -c`). 설치 위치는 deb·rpm이 `/usr/bin/<bin>`이고 의존성은 없다.

## 되돌릴 수 없는 명령 — 허용 목록

삭제·초기화·강제 push처럼 되돌릴 수 없는 명령은 **기본으로 막혀 있다.** 사람이 `~/.config/hive-cli/allow.yaml`에 바이너리 이름 아래로 명령 경로를 넣으면 그 명령만 열린다(MCP도 같은 파일을 따른다).

```yaml
github-cli:
  - repo delete
gitlab-cli:
  - pipeline schedule update --unset-var
git-cli:
  - reset --hard
docker-cli:
  - compose down --volumes
apple-cli:
  - mail send
```

범용 호출 `api` 명령(apple·aws·client·docker·git·kafka·mariadb·quality·sqlite·terraform 제외 10개 CLI)은 GET·HEAD를 그대로 보내고, POST·PUT·PATCH는 `api <METHOD>`(slack은 `api <API 메서드>`)가 있을 때만 연다. DELETE와 값 노출 경로(CI 변수 등)는 열리지 않는다. `aws-ro-cli`의 공식 aws 바이패스는 `<서비스> <작업>`(예: `ec2 authorize-security-group-ingress`)을 넣는다.

```yaml
github-cli:
  - api POST
slack-cli:
  - api chat.postMessage
telegram-cli:
  - bot delete
  - api sendMessage
```

막힌 명령은 어느 파일에 무엇을 넣으면 열리는지 메시지로 알려 준다. 규칙은 [docs/design.md](docs/design.md) 「결정」.

## 개발

- 루트에서 `make build vet test`. 개발 중 설치는 `cd cli/<이름> && ./build.sh`.
- 릴리스: `develop` → `main` 병합 때 `.github/workflows/release.yml`이 바뀐 CLI만 태그 `cli/<이름>/vX.Y.Z`를 달고, 빌드와 패키지(tar.gz·deb·rpm·Homebrew formula·`SHA256SUMS`)를 이 저장소 [Releases](https://github.com/hive-ao/go-platform-cli/releases)에 올린다. 저장소가 공개라 로그인 없이 받는다. CLI 목록과 CLI별 빌드 대상(`targets` 열)은 [scripts/release/clis.tsv](scripts/release/clis.tsv).
- 릴리스 스크립트 시험: `scripts/release/plan_test.sh`·`package_test.sh`·`tap-sync_test.sh`(`package_test.sh`는 nfpm이 필요하다 — `make nfpm-install`).
- 탭(`hive-ao/homebrew-tap`)에는 Actions가 올리지 않는다. 탭 클론에서 `scripts/release/tap-sync.sh <CLI…>`로 최신 Release의 formula를 넣고 커밋한 뒤 push는 사람이 한다.

## 라이선스

[MIT](LICENSE)
