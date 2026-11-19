# github-cli·gitlab-cli — git credential helper 하위 명령

원문: 하이브 할일 #1ace04d6(gitlab) · #3d5e691d(github) — hive 계획자가 넘김, 사람 승인됨(결정 b5ed0d30·56b5fe06)
하이브 쪽: `hive/docs/tasks/20261119-executor-ui.md` U5 `#3e834859`(등록은 하이브 몫) · 설계 `hive/docs/design-executor.md` §15

## 요구 (사람 원문, 2026-11-19)

- 「아니 gitcli 가 있는 데 왜 hivectl 로 한다는 거냐? 그리고 gitcli 가 윈도우 실행기에도 설치가 되어있을텐데?」 — 하이브 실행기 PC(윈도우 등)가 체크아웃 없는 프로젝트를 git clone 할 때, 그 PC에 하이브가 깔고 토큰을 넣어 둔 github-cli·gitlab-cli가 토큰을 내준다.
- 원문 끝 기준: `credential.https://<호스트>.helper '!<이 CLI> credential'`로 등록하면 git이 `get`에 username·password(토큰)를 받아 private 저장소 clone이 된다. `store`·`erase`는 아무것도 하지 않는다(토큰을 디스크에 새로 쓰지 않는다). 정한 명령 이름·호출 모양을 완료 메모에 적는다.

## 사실 (코드 확인)

- 두 CLI 모두 설정은 `internal/config`(`Load`·`Profiles`)가 읽는다 — 프로필마다 `host`·`token`. gitlab `host`는 `https://gitlab.example.com` 같은 URL, github `host`는 비면 github.com(GHE면 URL).
- gitlab 루트 `PersistentPreRunE`는 `--debug`만 본다, github 루트는 `PersistentPreRunE`가 없다 — 하위 명령이 설정을 강제로 읽지 않는다.
- git credential helper 규약: `!cmd` 형태면 git이 셸로 `cmd <action>`을 부른다(action = `get`·`store`·`erase`). 입력은 stdin의 `key=value` 줄(`protocol`·`host`·`path`·`username` …), 빈 줄이나 EOF에서 끝난다. `get` 응답은 stdout `key=value` 줄이다. 아무것도 안 내면 git이 다음 helper·프롬프트로 넘어간다.

## 결정 (계획자 판단)

1. **이름·모양(두 CLI 같게)**: `github-cli credential <get|store|erase>` · `gitlab-cli credential <get|store|erase>`. 등록 예:
   - `git config --global credential.https://github.com.helper '!github-cli credential'`
   - `git config --global credential.https://gitlab.example.com.helper '!gitlab-cli credential'`
2. **get**: stdin을 읽어 `protocol`이 `https`가 아니면 아무것도 안 낸다. 프로필 중 `host`가 요청 `host`(포트 포함)와 같은 것을 고른다 — 활성 프로필(`--profile`·환경변수·`default.profile`과 플래그·환경변수 토큰 오버라이드를 다른 명령과 같은 `Load` 경로로 푼 것)이 맞으면 그것, 아니면 이름 순 첫 번째. 맞는 프로필이 없거나 토큰이 비면 **아무것도 안 내고 종료 코드 0**(git이 다음 helper로).
   - 출력: `username=<u>` · `password=<token>` 두 줄. username은 요청에 있으면 그대로, 없으면 gitlab `oauth2` · github `x-access-token`(둘 다 PAT로 HTTPS 인증되는 관례 값).
3. **store·erase·모르는 action**: stdin을 읽고 버린 뒤 출력 없이 0. 디스크에 아무것도 쓰지 않는다.
4. **이 명령만의 제약**: `pkg/output`·`--agent` 봉투·페이저·색을 타지 않는다(stdout은 git 규약 그대로). HTTP 호출 없음. 토큰을 stderr·로그·`--debug`에 내지 않는다. 설정 파일이 없으면 오류가 아니라 「맞는 프로필 없음」과 같다. 지우는 일이 아니므로 `pkg/guard` 없음.
5. **공용 모듈을 만들지 않는다** — 규약 처리는 60줄 안팎이라 각 CLI `internal/cli/credential/`에 둔다. 새 `pkg/*` 모듈은 `go.work`·`Makefile PKGS`·`scripts/release/clis.tsv`까지 늘리고 두 조각을 직렬로 묶는다. 모양은 이 문서 1~4가 같게 잡는다.
6. **조각**: A gitlab · B github — 고칠 파일이 겹치지 않아 동시에 간다.
7. **버전 올리기·릴리스는 할일에 넣지 않는다**(사람 몫). 실행기 PC는 릴리스된 바이너리를 받으므로 하이브 U5 실측 전에 github-cli·gitlab-cli 새 태그가 필요하다 — 두 조각이 끝나면 계획자가 그때 묻는다.

## 완료 기준

- 단위: stdin 파싱, host 매칭(포트·GHE·없는 host·빈 토큰·https 아님), store·erase 무출력이 테스트로 통과. `make build vet test` 통과.
- 실측: 빌드한 바이너리로 `git -c credential.helper= -c 'credential.https://<호스트>.helper=!<바이너리 절대경로> credential' ls-remote https://<호스트>/<접근 가능한 private 저장소>.git`이 프롬프트 없이 refs를 낸다. `printf 'protocol=https\nhost=<호스트>\n\n' | <바이너리> credential get`이 두 줄을 낸다(결과를 완료 메모에 쓸 땐 토큰을 가린다).
- 각 CLI `README.md`·`skills/`에 명령과 등록 예 한 줄.

## 진행

- [x] A — gitlab-cli `credential` — be346d9 (#289da66b)
- [x] B — github-cli `credential` — b89bb0f (#0b44a7f3)

## ✅ 결과 (2026-11-19)

- 호출 모양: `github-cli credential <get|store|erase>` · `gitlab-cli credential <get|store|erase>`, 등록 `'!<CLI> credential'`.
- 작업자 가정: 활성 프로필(`Load`, 플래그·환경변수 오버라이드 포함)이 host와 맞으면 우선, 아니면 이름 순 첫째 일치. gitlab은 기본 포트 `:443`을 생략과 같게 비교, github은 GHE URL에서 `host[:port]`를 뽑는다.
- 실측: 바이너리 `go build -o`가 작업자 세션 권한으로 막혀 `go run ./cmd credential`을 helper로 대신 썼다. github `ls-remote https://github.com/hive-ao/go-platform-cli.git HEAD`, gitlab `ls-remote https://gitlab.frefins.link/frefins/abfi-content.git HEAD`(private) 둘 다 프롬프트 없이(`GIT_TERMINAL_PROMPT=0`) ref를 냈다. `credential get`은 `username=oauth2`(gitlab)·`x-access-token`(github)과 토큰 두 줄.
- 남은 것: 하이브 U5 실측 전에 github-cli·gitlab-cli 새 태그 릴리스(사람 몫, 결정 7).

## 릴리스 (2026-11-19)

- 사람 결정(「채택」): github-cli·gitlab-cli 새 태그를 릴리스해 실행기 PC에 배포한다.
- plan.sh 미리보기(develop `1be4bb0`, ff 뒤 main HEAD와 같음): github v0.7.0 · gitlab v0.12.0 — 둘 다 feat라 minor.
- 계획자의 `git push origin develop develop:main`이 자동 모드 분류기에 거절됐다 → 사람이 실행한다. 순서: develop·main ff push → 별도 워크트리(origin/main)에서 `REPAIR_CHECK=1 PUBLIC_RELEASE_REPO=hive-ao/hive-releases scripts/release/plan.sh > plan.json` → `PUBLIC_TOKEN=$(gh auth token) scripts/release/publish.sh plan.json`.
- 다음: 릴리스 뒤 하이브 U5 실측(실행기 PC에서 credential 하위 명령).
- ✅ 결과(사람 「이번만 허용」): 계획자가 `develop`·`main` ff push(`2663cf5`) → 태그 `cli/github/v0.7.0`·`cli/gitlab/v0.12.0`, 비공개 Release, 공개 `hive-ao/hive-releases`의 `github-cli/v0.7.0`·`gitlab-cli/v0.12.0` 모두 올렸다.
- 절차 함정 두 가지(위 순서를 고친다): ① `garble`이 `~/go/bin`에 있어 `PATH="$HOME/go/bin:$PATH"`가 없으면 빌드가 실패한다(이때는 태그를 만들지 않는다). ② `PUBLIC_RELEASE_REPO`는 `plan.sh`뿐 아니라 **`publish.sh`에도** 줘야 한다 — 안 주면 공개 Release를 조용히 건너뛴다. 빠뜨렸으면 plan.json의 `create_tag`를 false로 바꿔 `SKIP_TEST=1`로 다시 돌린다(만들기·올리기가 멱등이다).
