# mariadb-cli가 자기 설정 파일에서 접속값을 읽는다

할일: `15bf2cd8`. hive-node-packages 계획자가 N1 `#06ec2bf6`을 분석하다 발견해 넘겼다. 소비처는 go-mcp-server G1 `#aa59659a`(mariadb-mcp `config schema·get·apply·verify`)다.
구조와 결정은 [../design.md](../design.md)의 「설정 파일」 줄, 「결정」 표의 설정 파일 세 줄, 「명령」 절에 있다. 이 문서는 그 위에서 할 일만 적는다.

## 왜

- 하이브 표준(hive `docs/design-mcp-cli-standard.md` 원칙 1·4): 원본 CLI는 하이브를 모르고 자기 설정 파일로만 능력을 낸다. 래퍼가 `config apply`로 그 파일을 쓴다.
- 지금 mariadb-cli는 플래그 > 환경변수 > 기본값뿐이다. 그래서 래퍼가 쓸 파일이 없다.

## 결정 (계획자 판단)

- 경로는 `~/.mariadb-cli/config.yaml`이고 `--config`로 바꿀 수 있다. 모양은 sonar-cli와 같다(`cli/sonar/internal/config`): `default` + `profiles.<이름>`, 고르는 순서 `--profile` > `MARIADB_CLI_PROFILE` > `default`. 프로필은 섞지 않는다.
- 키는 `host·port·user·password·database·timeout`(초)이다.
- 우선순위는 플래그 > 환경변수(`MARIADB_*`) > 설정 파일 > 기본값이다. 기존에 환경변수만 쓰던 사용자는 그대로 동작한다.
- 기본 경로에 파일이 없으면 오류가 아니다. `--config`로 준 파일이 없거나, YAML이 깨졌거나, 없는 프로필을 고르면 오류다.
- 파일 권한이 그룹·기타에 열려 있으면 stderr에 경고를 낸다. 거절하지는 않는다.
- 쓰기 명령(`config init` 등)은 만들지 않는다. 파일은 래퍼가 쓴다.
- `--timeout` 플래그는 명시했을 때만(`Changed`) 설정 파일보다 앞선다. 지금은 플래그 기본값이 그대로 쓰이므로, 파일의 `timeout`이 먹히게 고친다.

## 소유 파일

- `cli/mariadb/internal/config/config.go`(+ 필요하면 같은 패키지에 `file.go`), `config_test.go`
- `cli/mariadb/internal/cli/query/query.go`(플래그 `--config`·`--profile`, 도움말 문구) — `--config`·`--profile`을 루트 persistent 플래그로 둘지는 `root.go`를 보고 작업자가 정한다
- `cli/mariadb/go.mod`, `cli/mariadb/go.sum`(`gopkg.in/yaml.v3`를 direct로)
- `cli/mariadb/README.md`(설정 절), 그 CLI의 Agent Skill이 있으면 그 문서
- `CHANGELOG.md`, `changelog/20261105.md`(그날 파일)

## 완료 기준

- 단위 테스트로 확인한다:
  - 파일만으로 접속값이 채워진다.
  - 환경변수·플래그가 파일을 이긴다.
  - `--profile`이나 `MARIADB_CLI_PROFILE`로 프로필이 골라진다.
  - 없는 프로필, 깨진 YAML, 없는 `--config` 경로는 오류다.
  - 기본 경로에 파일이 없으면 지금과 똑같이 동작한다.
  - 파일의 `timeout`이 적용된다.
- 가드가 설정 읽기보다 먼저 돈다(거절 문장이면 설정 파일 오류보다 가드 오류가 먼저 나온다).
- 저장소 루트에서 `make build vet test`가 통과한다.
- 커밋은 `feat: mariadb-cli 설정 파일(~/.mariadb-cli/config.yaml)에서 접속값 읽기`. 실제 DB 접속 실측은 하지 않는다.

## 릴리스

- `mariadb-cli/` 태그는 main 머지 때 release.yml이 단다. main 머지 범위는 사람 결정으로 올라가 있다(go-platform-cli 계획자 f7bfbf56, 18개 CLI 동시 태그 문제). 이 할일은 커밋까지만 한다.
- 태그가 나오면 계획자가 G1 `#aa59659a`와 이 할일 스레드에 태그 이름을 적는다.

## 진행 상태

- [ ] 구현
- [ ] 릴리스 태그
