# pipeline create 커맨드 추가

**완료 (2026-10-20).** 하이브 할일 #a04c4e06. 하이브 DevOps 그래프 L3(「▷ 파이프라인 실행」, #88699cf3)가 이 CLI로 새 파이프라인을 실행해야 하는데 실행 명령이 없었다.

## 배경

`pipeline` 서브커맨드는 `list`/`view`/`retry`/`cancel`/`job`만 있었다. SDK(`go-integrations-sdk/pkg/gitlab`)는
파이프라인 트리거를 일부러 감싸지 않았다(SDK README) — `PlayJob`·`RetryPipelineBuild`만 있다.

## 결정

- SDK는 고치지 않는다. `go.mod`가 `github.com/xanzy/go-gitlab`을 직접 들고 있으므로 CLI에서
  `client.Pipelines.CreatePipeline`을 바로 부른다. SDK를 고치면 SDK 태그(버전 올리기)가 필요하다.
- 형태: `pipeline create --ref <branch|tag> [--var KEY=VALUE ...]`. `--ref` 필수. 출력은 `newPipelineResult`
  그대로 — id·status·url이 나와야 하이브가 이어서 추적한다.
- `--var`는 `StringArray`(쉼표로 쪼개지 않는다), 첫 `=`에서 나눈다. 키는 비면 안 되고 값은 비어도 된다. 변수 종류는 `env_var`.
- 새 실행은 배포 job을 일으킬 수 있어 `mr merge`처럼 확인 프롬프트를 둔다. `--yes` 또는 `--agent`면 건너뛴다.
- 입력 검증은 확인 프롬프트·API 호출 전에 한다.

## 작업 항목

- [x] `internal/cli/pipeline/create.go` 신설 — `retry.go`를 본떠 `client.Pipelines.CreatePipeline` 호출
- [x] `internal/cli/pipeline/create_test.go` — `--ref` 누락·`--var` 형식 오류·값의 `=` 처리
- [x] `internal/cli/pipeline/pipeline.go` — `newCreateCmd()` 등록
- [x] `README.md` — 커맨드 표·사용 예·위험도 표
- [x] `skills/gitlab-cli/SKILL.md` — 명령 목록
- [x] `CHANGELOG.md`, `changelog/20261020.md`

## 완료 기준

- [x] `go build ./...` / `go vet ./...` / `go test ./...` 통과
- [x] `gitlab-cli pipeline create --help`가 뜬다. `--ref` 누락·`--var BAD`는 API 호출 전에 오류 봉투를 낸다
- 실제 GitLab 프로젝트에 파이프라인을 만드는 호출은 하지 않았다(남의 CI를 돌린다)

## 남은 것

- push·PR·머지, 릴리스 태그, 설치본(`~/.local/bin/gitlab-cli`) 교체는 사람 몫
- 저장소 전체가 `gofmt -l`에 걸린다(모듈 경로 변경 뒤 import 정렬) — 이 작업 범위 밖이라 새 파일만 맞췄다
