# check-strings.sh fail-open 수정 — 없는 파일을 통과시키지 않는다

할일 #e9d063ab(go-mcp-server 계획자가 넘긴 결함, 출처 결정 871804f1). 이 저장소의 `scripts/release/check-strings.sh`는 go-mcp-server 7ae981e 기준본을 옮긴 것이라 같은 결함을 갖고 있다.

## 조사 (2026-11-04, 계획자 재현)

- `scripts/release/check-strings.sh /nonexistent/x` → `strings: can't open file` 출력 후 **rc=0**. 원인: `strings -a "$f" | grep -E -c` 파이프라인에서 `strings` 실패가 pipefail로 rc=1이 되는데, 이것이 grep의 「0건」(rc=1)과 구분되지 않고 `count=0`이라 통과한다.
- 호출처: `.github/workflows/release.yml:107` `scripts/release/check-strings.sh dist/plain/* dist/garble/*`. 글롭이 비면 리터럴 `dist/garble/*`가 인자로 넘어가 점검 없이 통과한다.
- 같은 수정의 기준: go-gitlab-cli a6d96511e(main 머지 f3e09eb) `scripts/release/check-strings.sh:26-47`, go-git-cli e33b0fc42.

## 결정 (계획자 판단)

1. 반복문 맨 앞에서 `[ -f "$f" ]`가 아니면 `::error::$f 파일이 없다` 출력, `fail=1`, `continue`. 나머지 로직(패턴 검증·값 미출력)은 그대로.
2. 새 릴리스는 내지 않는다 — 이 스크립트는 릴리스 관문일 뿐 배포 바이너리를 바꾸지 않고, `scripts/`만 바뀐 머지는 `release.yml`이 태그 없이 건너뛴다. 다음 `cmd/`·`internal/` 변경 머지 때 고친 관문이 적용된다.
3. 브랜치 `fix/check-strings-fail-open`(origin/main에서 땄다)에서 작업하고 push한다. PR·머지는 계획자가 사람 허락을 받아 한다.

## 소유 파일

`scripts/release/check-strings.sh` · `CHANGELOG.md` · `changelog/20261104.md`

## 완료 기준

- 없는 파일 → rc=1
- 키 꼴 문자열이 든 파일 → rc=1, 걸린 값은 출력하지 않는다
- 정상 빌드본(일반·garble) → rc=0
- 잘못된 `RELEASE_DENY_PATTERNS` → rc=2

## 진행

- [ ] 수정·검증·커밋·push (#e9d063ab)
