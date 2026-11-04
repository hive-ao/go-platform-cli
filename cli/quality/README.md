# go-quality-cli

프로젝트 빌드가 만든 **커버리지 보고서**를 읽어, 테스트가 지나가지 않은 줄을 알려 주는 CLI(`quality-cli`).
`go-integrations-sdk/pkg/coverage` 위에 얹었다. 테스트를 실행하지 않고 읽기만 한다.

지원 형식(내용으로 자동 판별, `--format`으로 강제): JaCoCo XML · Cobertura XML · lcov · Go coverprofile.

## 흐름

1. 보고서를 만든다(셸): `./gradlew test jacocoTestReport` · `go test -coverprofile=cover.out ./...` · `npx vitest run --coverage`
2. `quality-cli coverage uncovered` — 기준 브랜치 대비 바뀐 줄 중 실행 안 된 줄
3. 그 줄을 지나는 테스트를 쓰고 1부터 다시

## 명령

| 명령 | 설명 |
|---|---|
| `coverage summary` | 전체·파일별 줄 커버리지(낮은 순) |
| `coverage uncovered [--base origin/main]` | 바뀐 줄 중 실행 안 된 줄을 파일별 줄 범위(`Foo.java: 12-15, 40`)로, 바뀐 실행 가능 줄 대비 커버리지와 함께 |

공통 플래그: `--path`(저장소 루트 또는 하위, 기본 `.`) · `--report <경로>`(여러 번) · `--format` · `--limit`(기본 50개 파일) · `--json`.

전역 플래그 `--agent`(위치 무관): 결과를 stdout에 `{"status":"ok","data":…}`로, 실패를 `{"status":"error","error":{"code":"…","message":"…"}}`로 낸다(MCP 서버가 `--agent --json`을 붙여 호출한다). 오류 코드: `invalid_argument`(종료 3) · `not_found`(보고서 없음, 종료 4) · `error`(종료 1).

- 보고서 위치를 안 주면 저장소에서 흔한 위치를 찾는다: `build/reports/jacoco/test/jacocoTestReport.xml` · `target/site/jacoco/jacoco.xml` · `coverage/lcov.info` · `coverage/cobertura-coverage.xml` · `cover.out` · `coverage.out`. 없으면 보고서를 먼저 만들라는 오류를 낸다.
- 바뀐 줄은 `git diff --unified=0 $(git merge-base <base> HEAD)` 한 번으로 계산해 커밋된 변경과 미커밋 변경을 함께 본다. 추적 전 새 파일은 파일 전체를 바뀐 줄로 본다.
- 소스 본문은 출력하지 않는다 — 줄 범위를 보고 로컬 파일을 연다.
- 보고서에 없는 바뀐 파일은 개수만 알린다(JSON은 `unmatchedFiles`로 목록).

## 빌드

```bash
./build.sh   # dist/에 darwin 바이너리를 만들고 ~/.local/bin/quality-cli로 설치
```

릴리스에는 `quality-cli-{darwin,linux}-{arm64,amd64}` 바이너리가 올라간다. linux에서는 릴리스의 `quality-cli-linux-<arch>`를 받아 쓴다.

SDK(`go-integrations-sdk/pkg/coverage`)를 함께 고칠 때만 gitignore된 `go.work`로 `../go-integrations-sdk/pkg/coverage`를 오버레이한다. 평소에는 `go.work` 없이 빌드된다(비공개 모듈이라 `GOPRIVATE=github.com/hive-ao/*` 필요).
