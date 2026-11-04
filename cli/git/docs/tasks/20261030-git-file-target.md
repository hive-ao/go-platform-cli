# `--path`가 직접 가리킨 경로의 `.git` 파일(서브모듈·worktree)을 저장소로 인정

## 배경

요구(사람, 하이브 #e1be513f): "abfi-integration 프로젝트 git 이 있는 데 없다고 한다."

- `/Volumes/Develop/workspace/frefins/abfi/abfi-backend/abfi-integration`은 서브모듈이라 `.git`이 파일(`gitdir: ../.git/modules/abfi-integration`)이다. `git rev-parse --git-dir`은 정상이다.
- 하이브가 부르는 `git-cli --path <경로> --agent status --porcelain=v2 --branch -uno`가 `baseDir 하위에서 git 저장소를 찾지 못했습니다`로 실패한다.
- 원인: `internal/discover/discover.go` `IsGitRepo`가 `.git`이 **디렉터리**일 때만 참이다.

## 결정 (계획자 판단)

1. **직접 가리킨 경로는 `.git` 파일도 인정한다.** `--path`·`repo add`의 glob이 매칭한 경로 자체, 그리고 레지스트리에 등록된 경로(`registry.FilterExisting`)는 `.git`이 디렉터리이거나 **`gitdir: ` 접두로 시작하는 파일**이면 저장소다.
   - 근거: 사람이 경로를 직접 지정했으므로 중첩 오탐 위험이 없다. 레지스트리 항목도 `repo add`가 직접 매칭으로 넣은 것이라 같은 규칙이어야 한다 — 안 그러면 `repo add`로 넣은 서브모듈이 다음 실행에서 「사라진 저장소」로 빠진다.
2. **바로 아래 하위 폴더 스캔은 지금처럼 `.git` 디렉터리만 본다.** 저장소 안 서브모듈·중첩 `.git` 오탐 방지 근거(`docs/design.md` 「설계 결정」)는 그대로다.
3. **`clone`의 「이미 있음」 판정(`runner.Clone`·`CloneAgent`)은 바꾸지 않는다** — 범위 밖.
4. **헤더 브랜치(`internal/runner/branch.go` `branchLabel`)는 `.git` 파일의 `gitdir:`를 따라가 그 디렉터리의 `HEAD`를 읽는다.** 상대 경로면 `dir` 기준으로 푼다. 읽을 수 없으면 지금처럼 `?`. 여전히 파일 읽기만 하고 git 프로세스를 띄우지 않는다.
   - 근거: worktree(`gitdir: <main>/.git/worktrees/<name>`)와 서브모듈 모두 그 gitdir 안에 자기 `HEAD`가 있다. 한 줄 더 읽는 비용으로 `?` 대신 실제 브랜치가 보인다.
5. **보호 브랜치 가드(`pushguard.currentBranch`·`localguard`)는 `git rev-parse`라 서브모듈에서도 맞게 돈다 — 고치지 않는다.** 서브모듈 경로에서 브랜치를 바르게 읽는지만 테스트로 확인한다.
6. 함수 이름·분리 방식(새 함수 vs 인자)은 작업자가 정한다. 다만 하위 폴더 스캔이 쓰는 판정과 직접 경로가 쓰는 판정이 코드에서 구분돼 보여야 한다.

## 범위 (변경 대상)

- `internal/discover/discover.go` — 직접 경로 판정 추가, `Find`의 매칭 경로 자체 분기에 적용. 하위 스캔은 그대로.
- `internal/registry/registry.go` — `FilterExisting`이 직접 경로 판정을 쓴다.
- `internal/runner/branch.go` — `gitdir:` 따라가기, 주석의 「서브모듈은 지원 대상이 아니다」 정리.
- 위 패키지의 테스트.
- `CHANGELOG.md`, `changelog/20261030.md`.
- (계획자가 이미 고침) `docs/design.md` 「`--path` 자동 탐색」·「저장소 헤더 출력」 문장.

## 완료 기준

- abfi-integration 경로에서 `git-cli --path /Volumes/Develop/workspace/frefins/abfi/abfi-backend/abfi-integration --agent status --porcelain=v2 --branch -uno`가 `status: "success"`, `data[0].repo: "."`로 온다.
- `.git` 디렉터리인 경로, 하위 폴더 스캔 결과(하위 폴더 안 `.git` 파일은 여전히 무시)는 지금과 같다.
- 서브모듈·worktree 경로의 터미널 헤더에 실제 브랜치가 보인다.
- `go build ./...`·`go test ./...`·`go vet ./...` 통과.
- `./build.sh`로 `~/.local/bin/git-cli` 설치본을 갱신한다(하이브가 이 설치본을 부른다).

## 체크리스트

- [x] 직접 경로 `.git` 파일 인정 (`discover`, `registry`)
- [x] `branchLabel` gitdir 따라가기
- [x] 테스트·빌드·설치본 갱신
- [x] 변경 로그

## ✅ 결과

- 커밋 3b42d38(`fix/git-file-target`). 직접 경로 판정은 `discover.IsGitTarget`, 하위 스캔은 `IsGitRepo`(디렉터리만) 그대로.
- 실측(계획자 재확인): abfi-integration에서 `--path <그 경로> --agent status …` → `status: success`, cwd가 그 저장소면 `data[0].repo: "."`(`repo`는 cwd 기준 상대경로 — 기존 동작). 상위 `abfi-backend`(디렉터리 `.git`)도 그대로 자기 자신 하나로 잡힌다.
- 설치본 `~/.local/bin/git-cli` 갱신됨. push·PR은 안 했다.
