#!/bin/bash
# 사용법: install-bin.sh <빌드한 바이너리> <설치 경로>
#
# 설치 경로를 제자리에서 덮어쓰지 않고, 같은 폴더의 임시 이름으로 복사한 뒤 mv -f로 바꿔치기한다.
# macOS는 이미 실행된 적 있는 파일을 cp로 덮으면 옛 서명 정보로 새 내용을 막아 exit 137로 죽인다.
# 바꿔치기는 새 inode라 영향이 없고, 도는 중인 옛 프로세스도 그대로 산다.
# 끝에 설치한 바이너리를 --help로 한 번 실행해, 실행되지 않으면 exit≠0으로 끝낸다.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "사용법: $0 <빌드한 바이너리> <설치 경로>" >&2
  exit 2
fi

SRC="$1"
DEST="$2"

mkdir -p "$(dirname "$DEST")"
TMP="$(mktemp "${DEST}.new.XXXXXX")"
trap 'rm -f "$TMP"' EXIT

cp "$SRC" "$TMP"
chmod 755 "$TMP"
mv -f "$TMP" "$DEST"
trap - EXIT

rc=0
"$DEST" --help >/dev/null 2>&1 || rc=$?
if [ "$rc" -ne 0 ]; then
  echo "설치 실패: $DEST 가 실행되지 않습니다(--help 종료 코드 $rc)." >&2
  exit 1
fi
