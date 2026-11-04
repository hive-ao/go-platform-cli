# Secrets Manager 시크릿 조회 — `secrets list`·`secrets get`

- 원문: #f7f9866d (abfi-simulator 계획자가 넘김)
- 선행: go-integrations-sdk `pkg/aws` Secrets Manager 조회 추가 + 새 태그(v0.6.0 예상) — 넘긴 몫 id는 「할일」 줄
- 할일: #d3ab819d (선행 go-integrations-sdk #21dfc8e0)
- 상태: ✅ 완료(7292972) — IAM 부여 뒤 완료 기준 실측 통과

## 요구

> "aws 가 아닌 go-aws-cli 로해라. 개발해서 사용한다." (사용자 2026-10-27, abfi-simulator 쪽 답)

쓰임: abfi-simulator 계획자가 dev 회사 외부 연동 설정을 채우려고 `abfi/dev/application` 시크릿의 키 `DOORAY_MESSENGER_CREDENTIAL` 값을 읽는다. AI는 공식 `aws` CLI를 칠 수 없다.

넘긴 쪽 추천: `secrets list [--prefix]`(값 없음)·`secrets get <secret-id> [--key <JSON 키>]`, 값은 표준 출력으로만, 읽기 전용 유지.

## 결정 (계획자 판단)

- 넘긴 쪽 추천 그대로 간다: `aws-ro-cli secrets list [--prefix] [--limit]` · `aws-ro-cli secrets get <secret-id> [--key <JSON 키>]`.
- 이 도구의 「값은 읽지 않는다」 범위를 **Secrets Manager `get`에 한해** 넓힌다(사람 원문이 근거). SSM 값·S3 본문은 그대로 읽지 않는다. README 머리 문장과 「명령」 표를 이에 맞춘다.
- `secrets get` 출력:
  - 사람 모드: 값만 표준 출력에 그대로(끝 줄바꿈 하나, 표·머리 없음) — `| curl --data @-`처럼 파이프로 받는다.
  - `--key`: SecretString을 JSON 객체로 파싱해 그 키의 값만. 값이 문자열이면 따옴표 없이 원문, 아니면 JSON 표현. SecretString이 JSON이 아니거나 키가 없으면 `invalid_argument`(종료 코드 3)이고 메시지에 **값을 싣지 않는다**(키 목록도 싣지 않는다 — 키 이름만 확인하려면 `--key` 없이 본다).
  - `--agent` JSON: `{name, version_id, value}` — `--key`면 `{name, version_id, key, value}`.
  - SecretBinary만 있는 시크릿은 `invalid_argument`(이 도구는 문자열만 다룬다).
- 값은 로그·오류 메시지·파일에 남기지 않는다. 디버그 출력이 있으면 거기서도 뺀다.
- `secrets list`: ListSecrets — 이름·설명·마지막 변경 시각(값 없음). `--prefix`는 이름 접두 필터. 목록 기본 50·최대 500 규칙을 따른다.
- 시크릿 없음(ResourceNotFound)은 `not_found`류 기존 오류 분류를 따른다. AccessDenied(`secretsmanager:GetSecretValue`·`ListSecrets`)면 IAM은 사람 몫 — `todo abort --note "결정 필요: <프로필 frefins>에 <권한> 부여"`로 넘긴다.
- SDK는 go-integrations-sdk `pkg/aws`에 Secrets Manager 조회가 들어간 새 태그가 나온 뒤 go.mod를 그 태그로 올린다. 태그가 없으면 go.mod를 고치지 않고 `todo abort --note "결정 필요: pkg/aws 새 태그"`.
- SDK API(go-integrations-sdk #c698ac9b): `ListSecrets(ctx, SecretsOptions{Prefix,Limit}) []Secret` · `GetSecretValue(ctx, secretID, versionStage) SecretValue{Name,ARN,VersionID,VersionStages,CreatedDate,SecretString,Binary}`. SecretString은 원문 그대로 오므로 `--key` JSON 추출은 CLI가 한다. versionStage는 빈 값(AWSCURRENT)으로 부른다.

## 소유 파일

`internal/cli/secrets/`(새) · `internal/cli/root.go`(명령 등록) · `go.mod`·`go.sum` · `README.md` 머리 문장·「명령」 표·예시 · `CHANGELOG.md`·`changelog/20261027.md`(날짜는 작업일)

## 완료 기준

- [x] `aws-ro-cli --profile frefins secrets get abfi/dev/application --key DOORAY_MESSENGER_CREDENTIAL`가 값을 낸다(할일 스레드엔 값을 적지 말고 성공·길이만)
- [x] `secrets list --prefix abfi/`가 이름 목록을 낸다
- [x] 없는 키·JSON 아닌 값·없는 시크릿이 값 노출 없이 오류로 끝난다
- [x] `go test ./...` 통과 → 커밋 → `build.sh`로 `~/.local/bin/aws-ro-cli` 설치 → 할일 스레드에 결과

## 사후 기록

- 2026-10-27 계획자 확인 중 zsh MULTIOS(`2>&1 >/dev/null | …`)로 `DOORAY_MESSENGER_CREDENTIAL` 값이 세션 대화 기록에 노출됐다. 사람 답: 토큰 재발급 안 함 — "그냥 써라." 값이 든 임시 파일은 삭제됨.
