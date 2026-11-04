#!/usr/bin/env python3
"""옮겨 온 CLI의 변경 로그를 루트 변경 로그에 합친다(이전 작업 전용 — 이전이 끝나면 지운다).

사용: scripts/migrate/merge-changelog.py <이름>                (저장소 루트에서)
      scripts/migrate/merge-changelog.py <이름> --resync <옛 저장소 작업 트리>
        루트에서 <이름> 항목(CHANGELOG.md의 `- <이름>: …`, changelog/의 `## <이름>`·`## <이름> — …` 절)을
        걷어 내고 옛 저장소 최신판의 CHANGELOG.md·changelog/로 다시 합친다(마지막 동기화용, 원본은 지우지 않는다).

- cli/<이름>/changelog/YYYYMMDD.md → changelog/YYYYMMDD.md 끝에 붙인다. `## 제목`은 `## <이름> — 제목`,
  `##`이 없는 본문은 `## <이름>` 아래에 둔다.
- cli/<이름>/CHANGELOG.md의 날짜 절 항목 → CHANGELOG.md 같은 날짜 절 끝에 `- <이름>: …`로 붙인다.
  문단(줄바꿈으로 감싼 글)은 한 항목으로 잇는다. 날짜 절은 최신이 위.
- 합친 뒤 원본 파일은 지운다(git rm은 호출한 쪽에서).
"""
import os
import re
import sys

DATE_H2 = re.compile(r'^## (\d{4}-\d{2}-\d{2})(?:\s.*)?$')  # '## 2026-10-27 (2)' 같은 꼬리도 같은 날짜


def merge_detail(name, src, dst):
    lines = open(src, encoding='utf-8').read().splitlines()
    if not lines or not re.match(r'^# \d{4}-\d{2}-\d{2}\s*$', lines[0]):
        sys.exit(f'{src}: 첫 줄이 "# YYYY-MM-DD"가 아니다')
    title, body = lines[0], lines[1:]
    while body and not body[0].strip():
        body.pop(0)
    while body and not body[-1].strip():
        body.pop()
    if not body:
        return
    out = []
    if not body[0].startswith('## '):
        out.append(f'## {name}')
        out.append('')
    for ln in body:
        if ln.startswith('## '):
            ln = f'## {name} — {ln[3:]}'
        out.append(ln)
    if os.path.exists(dst):
        cur = open(dst, encoding='utf-8').read().rstrip('\n')
        text = cur + '\n\n' + '\n'.join(out) + '\n'
    else:
        text = title + '\n\n' + '\n'.join(out) + '\n'
    open(dst, 'w', encoding='utf-8').write(text)


def parse_summary(path):
    """CHANGELOG.md → (머리 줄들, [(날짜, [항목 줄 묶음…])…])"""
    lines = open(path, encoding='utf-8').read().splitlines()
    head, sections, cur = [], [], None
    for ln in lines:
        m = DATE_H2.match(ln)
        if m:
            cur = (m.group(1), [])
            sections.append(cur)
        elif cur is None:
            head.append(ln)
        else:
            cur[1].append(ln)
    return head, [(d, entries(b)) for d, b in sections]


def entries(body):
    """날짜 절 본문 → 항목 목록. 항목 = 줄 묶음(첫 줄은 '- '로 시작하거나 문단 첫 줄)."""
    out, cur = [], None
    for ln in body:
        if not ln.strip():
            cur = None
            continue
        if ln.startswith('- '):
            cur = [ln]
            out.append(cur)
        elif cur is not None:
            cur.append(ln)
        else:
            cur = [ln]
            out.append(cur)
    return out


def prefix_entry(name, e):
    first = e[0]
    if first.startswith('- '):
        return [f'- {name}: {first[2:]}'] + e[1:]
    # 감싼 문단은 한 줄로 잇는다.
    text = ' '.join(x.strip() for x in e)
    return [f'- {name}: {text}']


def merge_summary(name, src, dst):
    _, src_secs = parse_summary(src)
    head, dst_secs = parse_summary(dst)
    by_date = {d: es for d, es in dst_secs}
    for d, es in src_secs:
        by_date.setdefault(d, []).extend(prefix_entry(name, e) for e in es)
    out = list(head)
    while out and not out[-1].strip():
        out.pop()
    for d in sorted(by_date, reverse=True):
        out += ['', f'## {d}']
        for e in by_date[d]:
            out += e
    open(dst, 'w', encoding='utf-8').write('\n'.join(out) + '\n')


def strip_detail(name, path):
    """changelog/<날짜>.md에서 <이름> 절을 걷어 낸다. 남는 것이 제목뿐이면 파일을 지운다."""
    lines = open(path, encoding='utf-8').read().split('\n')
    out, skip = [], False
    for ln in lines:
        if ln.startswith('## '):
            skip = ln == f'## {name}' or ln.startswith(f'## {name} — ')
        elif ln.startswith('# '):
            skip = False
        if not skip:
            out.append(ln)
    text = '\n'.join(out)
    text = re.sub(r'\n{3,}', '\n\n', text).rstrip('\n') + '\n'
    if all(not l.strip() or l.startswith('# ') for l in text.split('\n')):
        os.remove(path)
    else:
        open(path, 'w', encoding='utf-8').write(text)


def strip_summary(name, path):
    head, secs = parse_summary(path)
    keep = []
    for d, es in secs:
        es = [e for e in es if not e[0].startswith(f'- {name}: ')]
        if es:
            keep.append((d, es))
    out = list(head)
    while out and not out[-1].strip():
        out.pop()
    for d, es in keep:
        out += ['', f'## {d}']
        for e in es:
            out += e
    open(path, 'w', encoding='utf-8').write('\n'.join(out) + '\n')


def resync(name, src):
    for f in sorted(os.listdir('changelog')):
        strip_detail(name, f'changelog/{f}')
    strip_summary(name, 'CHANGELOG.md')
    d = f'{src}/changelog'
    if os.path.isdir(d):
        for f in sorted(os.listdir(d)):
            if not re.match(r'^\d{8}\.md$', f):
                sys.exit(f'{d}/{f}: 이름이 YYYYMMDD.md가 아니다')
            merge_detail(name, f'{d}/{f}', f'changelog/{f}')
    for f in ('CHANGELOG.md', 'changelog.md'):
        if os.path.exists(f'{src}/{f}'):
            merge_summary(name, f'{src}/{f}', 'CHANGELOG.md')


def main():
    if len(sys.argv) == 4 and sys.argv[2] == '--resync':
        resync(sys.argv[1], sys.argv[3])
        return
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    name = sys.argv[1]
    base = f'cli/{name}'
    d = f'{base}/changelog'
    if os.path.isdir(d):
        os.makedirs('changelog', exist_ok=True)
        for f in sorted(os.listdir(d)):
            if not re.match(r'^\d{8}\.md$', f):
                sys.exit(f'{d}/{f}: 이름이 YYYYMMDD.md가 아니다')
            merge_detail(name, f'{d}/{f}', f'changelog/{f}')
    for f in ('CHANGELOG.md', 'changelog.md'):
        if os.path.exists(f'{base}/{f}'):
            merge_summary(name, f'{base}/{f}', 'CHANGELOG.md')


if __name__ == '__main__':
    main()
