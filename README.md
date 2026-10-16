# git-cli

여러 git 저장소에 동일한 git 명령을 일괄 실행하는 CLI 도구.

## 기능

- **pass-through**: 실제 git 명령을 그대로 입력하면 실행 대상 저장소 전체에 실행
- **저장소 레지스트리**: `git-cli repo add <path|glob>`으로 자주 다루는 저장소를 등록해두면, `--path` 없이 실행할 때 등록된 저장소 전체가 기본 대상이 된다 (`repo remove`/`repo list`로 관리)
- **특정 실행**: `--path`(절대/상대/glob 경로)를 주면 등록 여부와 무관하게 이번 실행만 그 경로 하위의 `.git` 저장소를 대상으로 삼는다
- **일괄 clone**: 아직 로컬에 없는 저장소는 자동 탐색이 불가능하므로, 설정 파일의 `base_url` 기반으로 clone
- **push 자동 차단**: `disable_push: true` 설정 시 clone 후 push 자동 차단
- **보호 브랜치 위험 명령 차단**: `main`/`master`/`develop`(기본값, 설정으로 추가 가능) 브랜치를 대상으로 한 `push --force`/`push --delete`, `reset --hard`, `clean -f`, `branch -D`는 git-cli에서 아예 실행할 수 없다
- **AI 에이전트 모드**: `--agent` 플래그를 주면 확인 프롬프트 없이 JSON 봉투로 결과를 출력한다 (Claude Code, n8n 같은 자동화 도구 연동용)

## 설치

```bash
./build.sh
```

arm64/amd64 바이너리를 모두 `dist/`에 빌드하고, 현재 실행 중인 아키텍처에 맞는 바이너리를 `~/.local/bin/git-cli`로 자동 설치한다(`sudo` 불필요). `~/.local/bin`이 `PATH`에 없다면 셸 설정에 추가해야 한다.

> Gatekeeper 경고 시: `xattr -dr com.apple.quarantine ~/.local/bin/git-cli`

## 릴리스 (GitHub Release)

`git tag v*`를 push하면 GitHub Actions(`.github/workflows/ci.yml`)가 darwin·linux × arm64/amd64 바이너리를 빌드해 이 저장소의 GitHub Release에 `git-cli-darwin-arm64`·`git-cli-darwin-amd64`·`git-cli-linux-arm64`·`git-cli-linux-amd64`로 올린다(linux는 `CGO_ENABLED=0` 정적 빌드). main push만으로는 발행되지 않는다. 이 CLI는 비공개 SDK에 의존하지 않아 별도 토큰이 필요 없다.

## 사용법 — pass-through (등록된 저장소 또는 --path)

설정 파일이 필요 없다. `--path`를 주면 그 경로 하위에서, 생략하면 `repo add`로 등록해둔 저장소 전체에서 `.git` 저장소를 찾아 그대로 git 명령을 실행한다.

```bash
git-cli pull                                    # repo add로 등록한 저장소 전체 대상
git-cli --path ~/workspace/frontend pull        # 이번 실행만 다른 경로 기준
git-cli --path "~/workspace/*/frontend" status  # glob 패턴
git-cli log --oneline -5
git-cli checkout main
git-cli reset --hard
git-cli clean -fd
git-cli remote set-url --push origin no_push
```

> `push --force`/`push --delete`가 `main`/`master`/`develop`(또는 설정에 추가한 브랜치)을 대상으로 하면 실행 자체가 차단된다. 자세한 내용은 아래 "보호 브랜치" 참고.

등록된 저장소가 하나도 없고 `--path`도 주지 않으면 에러로 안내한다 — `repo add`로 등록하거나 `--path`를 지정해야 한다.

### `--path` 탐색 규칙

- 절대경로, 상대경로, glob 패턴(`*`, `?` 등) 모두 지원한다.
- glob이 여러 경로에 매칭되면 매칭된 각 경로마다 아래 규칙을 적용한다.
- 매칭된 경로 자체가 git 저장소(`.git` 존재)면 그 경로 자체가 실행 대상이다.
- 아니라면 그 바로 아래 하위 폴더들 중 `.git`이 있는 폴더들을 실행 대상으로 삼는다(더 깊이 재귀하지 않는다).
- `**`는 bash의 globstar처럼 재귀 매칭되지 않는다 — 그냥 `*`와 동일하게 한 경로 세그먼트만 매칭된다(`./**/*`는 실질적으로 `./*/*`와 같다).

```
git-cli --path .                       # . 자체가 저장소면 단일 대상, 아니면 . 바로 아래 하위 폴더들
git-cli --path ~/workspace/frontend    # frontend 바로 아래 저장소들
git-cli --path "~/workspace/*/frontend"  # glob으로 전개된 각 frontend 폴더마다 위 규칙 적용
```

## 사용법 — 저장소 레지스트리 (repo add/remove/list)

자주 다루는 저장소 묶음을 매번 `--path`로 입력하기 번거로울 때, 한 번 등록해두면 이후 `--path` 없이 그 목록 전체를 기본 대상으로 쓸 수 있다.

```bash
git-cli repo add ~/workspace/frontend/*   # glob 매칭 결과를 그 시점 스냅샷으로 등록
git-cli repo add ~/workspace/backend      # 단일 경로도 가능 (하위 저장소들이 등록됨)
git-cli repo list                         # 등록된 저장소 확인
git-cli repo remove ~/workspace/frontend/project-a
```

- `repo add`는 glob을 그 실행 시점에만 해석해서 절대경로로 저장한다(스냅샷). 나중에 같은 폴더에 저장소가 추가되면 자동으로 반영되지 않으니 `repo add`를 다시 실행해야 한다. 즉시 최신 상태가 필요하면 `--path`를 계속 쓴다.
- 등록 목록은 `~/.git-cli/repos.yaml`에 저장되며, `clone`이 쓰는 `~/.git-cli/config.yaml`과는 별개 파일이다.
- `repo list`는 등록됐지만 더 이상 디스크에 없는 경로를 경고와 함께 보여준다(등록 자체는 유지). pass-through 실행 시에도 같은 경로는 경고만 출력하고 건너뛴다.
- 최상위 `add` 대신 `repo add`로 네임스페이스를 둔 이유: 최상위 `add`는 실제 git 명령(`git add`, 스테이징)과 겹쳐서 `git-cli add -A` 같은 pass-through 사용을 막아버리기 때문이다.

## 사용법 — clone (설정 파일 필요)

`git clone`은 저장소가 로컬에 없는 상태에서 URL이 필요하므로 `--path` 자동 탐색이나 레지스트리로 대체할 수 없다. `clone`만 설정 파일을 사용하는 유일한 명령이다.

```bash
git-cli clone                        # ~/.git-cli/config.yaml 사용
git-cli --config ./git-cli.yaml clone
git-cli -g fe clone                  # groups[].name이 "fe"인 그룹만 clone
```

설정 파일 탐색: `--config <path>` 지정 → 없으면 `~/.git-cli/config.yaml`.

서로 다른 `base_url`/`workspace`를 가진 프로젝트 묶음을 `groups` 배열로 관리한다:

```yaml
groups:
  - name: fe
    base_url: "https://gitlab.example.com/frontend/"
    workspace: "/path/to/frontend"
    disable_push: true   # clone 시 push 자동 차단 (기본값: true)
    projects:
      - project-a
      - project-b

  - name: be
    base_url: "https://gitlab.example.com/backend/"
    workspace: "/path/to/backend"
    projects:
      - service-a
```

`name`은 `-g <name>` 옵션으로 특정 그룹만 clone할 때 사용한다.

### 단일 그룹 형식 (간단한 경우)

`groups` 없이 최상위에 바로 작성하면 이름 없는 단일 그룹으로 동작한다:

```yaml
base_url: "https://gitlab.example.com/mygroup/"
workspace: "."       # 프로젝트 디렉토리 기준 경로
disable_push: true   # 기본값: true
projects:
  - project-a
  - project-b
```

## push 차단 / 해제

`disable_push: true`로 clone하면 `git remote set-url --push origin no_push`가 적용되어 push가 차단된다.

차단을 해제하려면 `pushurl` 설정을 제거한다. 제거하면 fetch URL(`origin`)을 push에도 그대로 사용하므로, 프로젝트마다 URL이 달라도 동일 명령으로 일괄 적용 가능:

```bash
git-cli config --unset remote.origin.pushurl
```

이미 차단되지 않은 프로젝트는 `error: no such key` 메시지가 출력되지만 무시해도 된다.

> **특정 브랜치만 push를 완전히 막고 싶다면**: git 로컬 설정(`pushurl`)으로는 브랜치 단위 제어가 불가능하다. 서버에서 강제하려면 GitLab Protected Branches(서버 설정)를 사용한다. git-cli 자체의 보호 브랜치 강제/삭제 push 차단은 아래 참고 — 단, git-cli를 거치지 않고 직접 `git push`를 실행하면 이 차단은 적용되지 않는다.

## 보호 브랜치 (강제/삭제 push 및 위험한 로컬 명령 차단)

`main`/`master`/`develop`을 대상으로 한 `push --force`(`-f`, `--force-with-lease`)와 `push --delete`(`-d`, `:<branch>` 삭제 구문 포함)는 git-cli에서 아예 실행할 수 없다. 확인 프롬프트가 아니라 완전 차단이다 — 여러 저장소에 한 번에 실행되는 pass-through 특성상, 실수로 공유 브랜치를 강제로 덮어쓰거나 지우면 다른 사람이 이미 pull한 히스토리까지 되돌리기 어렵게 망가지기 때문이다. 정말 필요하면 해당 저장소에서 git을 직접 실행한다.

브랜치 이름을 명시하지 않은 `git-cli push --force`처럼 대상이 암묵적인 경우, 저장소별 **현재 브랜치**를 확인해 판단한다 — 즉 여러 저장소를 한 번에 force-push해도 그중 `main`에 체크아웃된 저장소만 차단되고 나머지는 정상 실행된다.

같은 이유로 `reset --hard`, `clean -f`(`-fd`, `-fdx`, `--force` 등 force 플래그를 포함한 모든 조합), `branch -D`(`--delete --force`와 동일)도 보호 브랜치를 대상으로 하면 차단된다 — 여러 저장소에 한 번에 실행되는 pass-through 도구에서는 저장소 하나에서 직접 실행할 때보다 실수의 파급력이 훨씬 크기 때문이다. `reset --hard`/`clean -f`는 저장소의 **현재 브랜치**가 보호 브랜치일 때 차단되고(두 명령 모두 브랜치명을 인자로 받지 않는다), `branch -D`는 **삭제하려는 브랜치명**이 보호 브랜치 목록에 있을 때 차단된다(다른 브랜치에서 `git-cli branch -D main`을 실행하는 경우 등 — 현재 체크아웃된 브랜치 자체는 git이 이미 삭제를 거부한다).

기본 보호 브랜치(`main`/`master`/`develop`)에 브랜치를 추가하려면 `~/.git-cli/config.yaml`에 `protected_branches`를 적는다(기본값을 대체하지 않고 추가된다). 이 목록은 push 차단과 위 로컬 명령 차단에 공통으로 쓰인다. pass-through에서는 이 경로가 고정이며 `--config`로 바꿀 수 없다(`--config`는 `clone` 전용):

```yaml
protected_branches:
  - release
  - hotfix
```

## AI 에이전트 모드

`--agent` 플래그(`--json`을 함께 줘도 되지만 별도 동작은 없다 — 에이전트 모드는 항상 JSON을 출력한다)를 주면 확인 프롬프트 없이 JSON 봉투로 결과를 stdout에 출력한다. pass-through와 `clone` 둘 다 지원한다.

```bash
git-cli --path ~/workspace/frontend status --agent
git-cli clone --agent
```

> 자동화 호출은 `--path`를 명시하는 것을 권장한다. 실행 환경에 `repo add`로 등록된 목록이 없을 수 있기 때문이다. `RepoResult`에는 `path`/`branch` 필드가 없다 — 헤더 포맷 변경(아래 "출력 예시")은 사람이 보는 터미널 출력에만 적용되고 JSON 스키마는 그대로다.

성공(명령 자체가 실행됨 — 저장소 일부가 실패해도 이 상태다):

```json
{
  "status": "success",
  "data": [
    { "repo": "project-a", "success": true, "stdout": "..." },
    { "repo": "project-b", "success": false, "stderr": "..." },
    { "repo": "project-c", "success": false, "blocked": true, "blocked_branch": "main", "stderr": "..." }
  ],
  "meta": { "total": 3 }
}
```

실패(명령 자체를 실행할 수 없음 — `--path` 매칭 실패(또는 등록된 저장소 없음), git 미설치, config 파싱 실패 등):

```json
{ "status": "error", "error": { "code": "command_failed", "message": "..." } }
```

`data` 배열 안의 저장소별 `success`/`blocked` 필드로 개별 결과를 판단해야 한다 — envelope의 `status`는 명령 자체가 실행됐는지만 나타내고, 일부 저장소 실패는 실패로 취급하지 않는다(자세한 이유는 `docs/design.md`의 "AI 에이전트 모드" 참고). `clone --agent`는 `data`에 `{"project":..., "cloned":..., "skipped":..., "push_disabled":...}` 형태의 결과를 담는다.

## 출력 예시

```
📁 project-a | ⎇ main
Already up to date.

📁 project-b | ⎇ main
From https://gitlab.example.com/mygroup/project-b
  abc1234..def5678  main -> origin/main
Updating abc1234..def5678
Fast-forward
```

## Agent Skill

`skills/git-cli/SKILL.md`로 [Agent Skills](https://agentskills.io) 오픈 스펙을 따르는 Skill을 제공한다(Claude Code 등에서 사용). git-cli는 전역 설치형이라, 다른 프로젝트에서 작업할 때도 자동 인식되게 하려면 Claude Code의 개인 스킬 디렉터리에 연결한다.

```bash
ln -s "$(pwd)/skills/git-cli" ~/.claude/skills/git-cli
```

## 소스에서 빌드

```bash
git clone ...
cd go-git-cli
go mod tidy
./build.sh
```

Go 1.24+ 필요.
