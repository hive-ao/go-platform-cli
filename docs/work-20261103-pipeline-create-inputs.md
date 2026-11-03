# pipeline create --input (GitLab spec:inputs)

**진행 중 (2026-11-03).** 하이브 할일 #d564d17e. 하이브 계획자가 넘긴 몫(모니터 보고 「automation:run-request-no-gitlab-inputs」).

## 요구

- 하이브 계획자(11-03): 「하이브 경로로 GitLab spec:inputs 파이프라인을 새로 실행할 길이 없다」 — frefins/devops-terraform은
  spec:inputs(action·profile·version·env_name·domains·images·data_mode)로 잡을 고르고, 파이프라인 변수가 `no_one_allowed`라
  `--var`는 거절된다. 그래서 하이브 할일 #0383b29c(qa action=plan 실측)가 중단됐다.
- 뒤 할일: 하이브 run-request의 GitLab inputs 지원이 이 할일을 선행으로 기다린다(하이브는 릴리스 바이너리를 catalog로 받는다).

## 지금 (실측)

- `internal/cli/pipeline/create.go` — go-gitlab v0.108.0 `Pipelines.CreatePipeline` 직접 호출. `CreatePipelineOptions`에 **`Inputs` 필드가 없다**(ref·variables만).
- `internal/cli/pipeline/schedule_api.go` — 스케줄 inputs는 `client.NewRequest`+자체 구조체(`call` 헬퍼)로 이미 보낸다. 다만 스케줄 API는
  inputs를 `[{name,value}]` 배열로 받고, 파이프라인 생성 API(`POST /projects/:id/pipeline`)는 **`inputs` 객체(`{"name": value}`)** 로 받는다 — 모양이 다르다.
- `schedule.go`의 `parseKeyValues(flag, entries)`가 KEY=VALUE 파싱(첫 `=`에서 가름)을 이미 한다. 중복 키 검사는 없다.
- spec:inputs 값은 string·number·boolean·array 형을 가진다. 형이 다른 값을 보내면 GitLab이 거절할 수 있다(문서상 형 검사가 있다 — 실측은 아래 「확인 필요」).

## 결정 (계획자 판단)

1. **`--input KEY=VALUE`(반복)는 문자열로 보낸다.** 파싱은 `parseKeyValues` 재사용.
2. **`--input-json KEY=<JSON>`(반복)을 함께 둔다** — 값을 JSON으로 파싱해 그 형 그대로 보낸다(`true`·`3`·`["a","b"]`). 문자열을 자동으로 형 변환하지 않는다:
   `"true"`가 string 입력인지 boolean 입력인지 CLI는 모른다. 잘못된 JSON은 호출 전 오류.
3. 같은 키가 `--input`·`--input-json` 전체에서 두 번 나오면 호출 전 오류. `--var`와는 함께 쓸 수 있다(둘 다 실린다).
4. **inputs가 있을 때만 자체 요청 본문으로 보낸다**(`call` 헬퍼 재사용, 응답은 `*gitlab.Pipeline`으로 읽어 기존 `newPipelineResult`). inputs가 없으면 지금 경로 그대로 —
   기존 동작이 바뀌지 않는다. 결과 출력 형식은 바꾸지 않는다.
5. 의존성은 올리지 않는다(스케줄 작업과 같은 원칙).

## 작업 항목

- [x] `internal/cli/pipeline/create.go` — `--input`·`--input-json` 플래그, 본문 구성, inputs 있을 때 자체 요청
- [x] `internal/cli/pipeline/create_test.go` — 본문에 `inputs` 객체가 형 그대로 실린다·중복 키 오류·잘못된 JSON 오류·inputs 없으면 기존 본문(httptest)
- [x] `README.md` 커맨드 표·사용 예, `skills/gitlab-cli/SKILL.md` pipeline create 줄, `docs/design.md` pipeline 절(있으면)
- [x] `CHANGELOG.md`, `changelog/20261103.md`

## 완료 기준

- `GOWORK=off go build/vet/test ./...` 통과
- httptest로 요청 본문 `{"ref":…, "variables":[…], "inputs":{…}}`를 확인한다. 실제 GitLab에는 호출하지 않는다(쓰기)
- 커밋 `feat: pipeline create --input·--input-json 추가`

## 확인 필요

- 실제 spec:inputs 프로젝트에 한 번 실행(devops-terraform action=plan) — 결정 8390bde8은 하이브 자동 답이라 실행하지 않았다. 실 GitLab 쓰기(파이프라인 생성)는 사람이 그때 직접 허락해야 한다(저장소 규칙). 허락이 오면 계획자가 실행한다
- ✅ push·PR·머지·릴리스 v0.9.0 — 결정 f10fea1a 승인. PR #10 CI success → 머지 e794cc8 → 태그 v0.9.0 push, 태그 CI success (2026-11-03)

## 남은 것

- 하이브 run-request의 GitLab inputs 지원(하이브 경로 계획자)
