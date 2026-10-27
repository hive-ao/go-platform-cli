# ECR 리포 정책 조회 — `ecr policy`

- 할일: #85914f62 (선행: go-integrations-sdk #05f41508 → 구현 #827fcf65, 커밋 3b0dcff)
- 상태: 계획 완료, SDK 태그 대기 — 3b0dcff는 `feat/aws-ecr-policy` 브랜치에만 있고 `pkg/aws/v0.5.0` 태그가 없다(머지·태그는 사람)

## 요구

> "aws-ro-cli 조회기능이 없으면 개발해야지." (사용자 2026-10-27, go-devopsman 결정 답)

쓰임: 개발 계정 058264221858 리포 6개(frefins/backend-total·frontend-total·nice-tunnel·ephemeral-env-mariadb·ephemeral-env-activemq, test/redis)의 정책이 frefins-stg ECS 실행 역할의 pull과 EPH CI의 `ecr:DescribeRepositories`를 허용하는지 go-devopsman 계획자가 본다.

넘긴 쪽 추천: `ecr policy --repo <이름>(여러 번) [--registry-id <계정>]`, 정책 원문 출력, 정책 없으면 found=false, 기존 repos·images와 같은 모양.

## 결정 (계획자 판단)

- 명령: `aws-ro-cli ecr policy <repo>... [--registry-id <계정>]` — 넘긴 쪽 추천의 `--repo` 반복 대신 **위치 인자**로 받는다. 이미 있는 `ecr repos <name>...`와 같은 모양이 기준이다(추천의 「기존과 같은 모양」을 따른 것).
- SDK `GetECRRepositoryPolicy(ctx, repo, registryID)`는 리포 하나씩이다 — CLI가 인자 순서대로 부른다.
- 결과 세 갈래를 구분한다: ① 정책 있음(found=true, 원문 `text`) ② 정책 없음(found=false — SDK가 오류 없이 준다) ③ 리포 없음(SDK가 `IsNotFound` 오류) — ③은 전체를 실패시키지 않고 그 행에 리포가 없다는 것이 드러나게 한다. 그 밖의 오류(AccessDenied 등)는 그대로 실패한다.
- `--agent` JSON은 `{policies:[…]}`. 정책 원문은 문자열 그대로 담는다(파싱·요약하지 않는다). 사람 표 출력에서 원문을 어떻게 보일지는 작업자가 정한다.
- go.mod의 pkg/aws를 v0.4.0 → **v0.5.0**으로 올린다. 태그가 없으면 go.mod를 고치지 않고 `todo abort --note "결정 필요: pkg/aws v0.5.0 태그"`.
- AccessDenied(`ecr:GetRepositoryPolicy`)면 IAM은 사람 몫 — abort 메모에 리포 이름과 함께 적는다.

## 소유 파일

`internal/cli/ecr/ecr.go`·`ecr_test.go` · `go.mod`·`go.sum` · `README.md` 「명령」 표·예시 · `CHANGELOG.md`·`changelog/20261027.md`

## 완료 기준

- [ ] `aws-ro-cli --profile frefins --agent ecr policy frefins/backend-total test/redis` 가 실제 정책 JSON(또는 found=false)을 낸다
- [ ] 없는 리포 이름을 섞어도 나머지 결과가 나온다
- [ ] `go test ./...` 통과 → 커밋 → `build.sh`로 `~/.local/bin` 설치 → 할일 스레드에 결과(리포별 found)를 남긴다(go-devopsman 계획자가 구독 중)
