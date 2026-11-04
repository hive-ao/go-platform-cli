# 저장소 레지스트리 (`repo add/remove/list`) 도입

## 배경

지금은 pass-through 실행 대상을 매번 `--baseDir`로 지정해야 한다. 자주 같이 다루는 저장소 묶음을 매번 경로/glob으로 입력하는 게 번거로워서, 한 번 등록해두고 이후에는 별도 지정 없이 그 목록을 기본 대상으로 쓰고 싶다는 요청에서 시작했다. 특정 실행(예: 다른 워크스페이스 하나만 대상으로 하고 싶을 때)은 기존처럼 경로 지정으로 가능해야 한다.

## 결정 사항 (논의 순서대로)

1. **기본 동작 전환**: 대상 지정 플래그가 없으면 등록된 레지스트리 전체를 대상으로 하고, 플래그로 특정 경로를 주면 그 경로만 대상으로 한다(기존 `--baseDir` 동작 그대로 유지).
2. **git 명령은 그대로 pass-through**: 레지스트리 기반이든 경로 기반이든 실행되는 git 명령 자체는 지금과 동일하게 임의 명령을 받는다. 특정 명령으로 고정하지 않는다.
3. **명령 이름 충돌 회피**: 처음 제안한 `add`/`remove`/`list` 단독 서브커맨드는 `add`가 실제 git 명령(스테이징)과 겹쳐 pass-through로 `git-cli add -A` 같은 일상적 사용을 막아버린다는 문제가 있었다. `repo` 하위로 네임스페이스를 둬서 회피한다: `git-cli repo add <path>` / `git-cli repo remove <path>` / `git-cli repo list`.
4. **glob 지원 + 스냅샷 방식**: `repo add`는 `--baseDir`(개명 후 `--path`)와 동일하게 절대/상대/glob 경로를 받아 `internal/discover`로 실제 저장소 경로들을 그 시점에 확정(resolve)한 뒤, 확장된 각 절대경로를 레지스트리에 개별 항목으로 저장한다. 패턴 자체를 저장해뒀다가 실행마다 재평가하는 "동적" 방식은 채택하지 않는다 — 그러면 `remove`/`list`가 "패턴 단위"인지 "개별 저장소 단위"인지 애매해지고, 애초에 즉시 자동 탐색이 필요하면 `--path`가 이미 있으므로 레지스트리의 존재 이유(고정된 목록)와 맞지 않는다. 새 저장소가 같은 폴더에 추가되면 `repo add`를 다시 실행해야 반영된다.
   - Go `filepath.Glob`은 bash의 `**`(globstar) 재귀 매칭을 지원하지 않는다 — `**`는 그냥 `*`와 동일하게 한 세그먼트만 매칭된다(`--path`/`--baseDir`도 동일한 기존 제약). `./**/*`는 실질적으로 `./*/*`와 같게 동작한다는 점을 문서화한다.
5. **레지스트리 저장 위치**: `clone`이 쓰는 `~/.git-cli/config.yaml`(사람이 직접 편집하는 `groups`/`protected_branches`)과는 분리한다. 레지스트리는 `repo add`/`repo remove`가 프로그램적으로 다시 쓰는(rewrite) 파일이라, 같은 파일을 쓰면 사용자가 손으로 적어둔 주석이나 필드 순서가 깨질 위험이 있다. 별도 파일(가칭 `~/.git-cli/repos.yaml`)에 절대경로 목록만 관리한다.
6. **출력 헤더 변경**: `>>> <repo>` 형식을 제거하고, 저장소마다

   ```
   📁 <경로> | ⎇ <브랜치>
   ```

   형식으로 출력한다(레지스트리 기반이든 `--path` 기반이든 동일하게 적용). 경로에 프로젝트명이 포함되므로 정보 손실은 없다.
   - 브랜치명은 `git rev-parse --abbrev-ref HEAD` 서브프로세스 호출 대신 `.git/HEAD` 파일을 직접 읽어 파싱한다(`ref: refs/heads/<name>` → `<name>`, 아니면 detached HEAD로 보고 커밋 해시 축약 표시). 저장소마다 git 프로세스를 추가로 fork/exec 하지 않아도 되므로 저장소 수가 많을 때 유리하다. 서브모듈은 지원 대상이 아니므로 `.git`이 파일인 경우(worktree 등)만 예외 처리한다.
7. **`--agent` JSON 모드는 변경하지 않는다**: 경로/브랜치 필드를 추가하지 않는다. 기존 envelope 구조(`RepoResult` 등) 그대로 유지한다.
8. **플래그 이름 변경**: `--baseDir` → `--path`로 개명한다(더 일반적인 이름, 다른 CLI 도구에서도 흔히 쓰는 이름). breaking change이므로 README/SKILL.md/design.md의 예시를 모두 갱신해야 한다.

## 범위 (변경 대상)

- `internal/registry` (신설): `~/.git-cli/repos.yaml` 로드/저장, `Add`(glob 해석 후 절대경로 추가, 중복 제거)/`Remove`/`List`.
- `internal/discover`: `repo add`에서 재사용할 수 있도록 glob 해석 로직 노출(이미 `Find`가 이 역할을 하므로 그대로 재사용 가능한지 확인, 필요 시 내부 함수 분리).
- `internal/cli`: `repo` 부모 커맨드 + `add`/`remove`/`list` 서브커맨드 신설. 루트 커맨드의 `--baseDir` 플래그를 `--path`로 개명(파싱 로직 `splitBaseDir` 등 이름도 함께 정리). `--path` 없을 때 레지스트리 로드해서 대상으로 사용하는 분기 추가.
- `internal/runner`: 헤더 출력 포맷 변경(`>>> <repo>` → `📁 <경로> | ⎇ <브랜치>`), `.git/HEAD` 직접 읽는 브랜치 조회 함수 추가(터미널 스트리밍 경로에만 적용, agent 모드는 미적용).
- `docs/design.md`: 컴포넌트 표에 `internal/registry` 추가, 데이터 흐름에 레지스트리 기반 분기 반영, `--baseDir` → `--path` 개명 반영, 헤더 포맷 변경 및 브랜치 조회 방식(설계 결정) 기록.
- `README.md`: 사용법에 `repo add/remove/list` 추가, `--baseDir` 예시를 `--path`로 전부 교체, 출력 예시 갱신.
- `skills/git-cli/SKILL.md`: `--baseDir` 언급이 있다면 `--path`로 갱신.
- `CHANGELOG.md`, `changelog/20260803.md`: 코드 변경이므로 작성.

## 체크리스트

- [x] `internal/registry` 패키지 (로드/저장/add/remove/list, glob 해석 재사용)
- [x] `internal/cli`에 `repo add`/`repo remove`/`repo list` 서브커맨드
- [x] `--baseDir` → `--path` 개명 (루트 커맨드, 파싱 함수명)
- [x] `--path` 없을 때 레지스트리를 기본 대상으로 사용하는 분기
- [x] 헤더 포맷 변경 (`📁 <경로> | ⎇ <브랜치>`) + `.git/HEAD` 직접 읽는 브랜치 조회
- [x] agent 모드 envelope 변경 없음 확인 (회귀 테스트)
- [x] `docs/design.md` 갱신
- [x] `README.md` 갱신
- [x] `skills/git-cli/SKILL.md` 갱신 (해당 시)
- [x] `CHANGELOG.md` / `changelog/20260803.md` 작성
