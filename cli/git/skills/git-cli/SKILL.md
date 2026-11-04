---
name: git-cli
description: Use when the user needs to run the same git command across many local repositories at once (e.g. "pull all frontend repos", "check status of every repo under workspace/backend") or bulk-clone a configured group of projects. Invokes git-cli in --agent mode for a JSON envelope with per-repo results. Force-push, push --delete, reset --hard, clean -f, and branch -D are always blocked when the target's current branch is protected (main/master/develop by default) — do not try to work around this, use plain git directly in that one repo instead if the user truly wants it.
---

# git-cli

`--path` 하위(또는 `repo add`로 등록해둔 저장소 목록)에서 발견한 여러 git 저장소에 동일한 git 명령을 그대로(pass-through) 실행하는 CLI. `clone`만 설정 파일이 필요하다.

## 사전 확인

```bash
which git-cli
```

pass-through(`pull`/`status`/`log`/`checkout` 등)는 설정 파일이 필요 없다 — `--path`만 있으면 된다. `clone`만 `~/.git-cli/config.yaml`(또는 `--config`)이 필요하다.

**에이전트 호출에서는 `--path`를 항상 명시적으로 준다.** `--path`를 생략하면 `repo add`로 등록된 저장소 목록(`~/.git-cli/repos.yaml`)이 기본 대상이 되는데, 자동화 실행 환경에는 이 등록 목록이 없을 수 있어 "등록된 저장소가 없습니다" 에러로 실패할 수 있다.

## 항상 `--agent` 플래그를 쓴다

`--agent`를 켜면 확인 프롬프트 없이 JSON 봉투를 stdout에 출력한다.

## 사용법

```bash
git-cli --path <path|glob> <git-command...> --agent   # pass-through (경로 명시 권장)
git-cli [--config <path>] [-g <group>] clone --agent   # 설정 기반 일괄 clone
```

`--path`는 절대/상대/glob 패턴(`~/workspace/*/frontend`)을 지원하며, 매칭된 경로가 저장소가 아니면 바로 아래 하위 폴더 중 `.git`이 있는 것들을 대상으로 삼는다(재귀하지 않음).

`repo add`/`repo remove`/`repo list`로 저장소 등록 목록을 관리할 수 있지만, 최상위 `add`가 아니라 `repo` 하위 서브커맨드라는 점에 주의한다(최상위 `add`는 실제 `git add`와 겹친다).

## JSON 계약

**중요**: envelope의 `status: "success"`는 "명령 자체가 실행됐다"는 뜻이지 "모든 저장소가 성공했다"는 뜻이 아니다 — 반드시 `data` 배열 안 개별 항목의 `success`/`blocked` 필드로 저장소별 결과를 판단한다.

```json
// pass-through 성공(저장소 일부 실패해도 이 상태)
{
  "status": "success",
  "data": [
    { "repo": "project-a", "success": true, "stdout": "..." },
    { "repo": "project-b", "success": false, "stderr": "..." },
    { "repo": "project-c", "success": false, "blocked": true, "blocked_branch": "main", "stderr": "..." }
  ],
  "meta": { "total": 3 }
}

// 명령 자체를 실행할 수 없음(--path 매칭 실패, 등록된 저장소 없음, git 미설치, config 파싱 실패 등)
{ "status": "error", "error": { "code": "command_failed", "message": "..." } }
```

`clone --agent`는 `data`에 `{"project":..., "cloned":..., "skipped":..., "push_disabled":...}` 형태로 담긴다.

## 항상 차단되는 것 (보호 브랜치)

대상 저장소의 **현재 체크아웃된 브랜치**가 `main`/`master`/`develop`(또는 `protected_branches`에 추가한 브랜치)이면 아래 명령은 확인 프롬프트가 아니라 완전히 차단된다:

| 명령 | 판단 기준 |
|---|---|
| `push --force`(`-f`, `--force-with-lease`) / `push --delete`(`-d`, `:<branch>`) | 저장소의 현재 브랜치 |
| `reset --hard` | 저장소의 현재 브랜치 |
| `clean -f`(`-fd`, `-fdx`, `--force` 조합 전부) | 저장소의 현재 브랜치 |
| `branch -D` | **삭제하려는** 브랜치명 |

여러 저장소에 한 번에 실행되므로, 그중 보호 브랜치에 체크아웃된 저장소만 차단되고 나머지는 정상 실행된다. 우회 방법은 없다 — 정말 필요하면 그 저장소에서 git을 직접 실행하라고 사용자에게 안내한다.

## 대표 워크플로우

```bash
# 여러 프론트엔드 저장소 상태 확인 후 일괄 pull
git-cli --path ~/workspace/frontend status --agent
git-cli --path ~/workspace/frontend pull --agent

# 그룹 설정 기반 clone
git-cli -g fe clone --agent
```
