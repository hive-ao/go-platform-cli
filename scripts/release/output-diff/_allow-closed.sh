#!/usr/bin/env bash
# 출력 대조 스크립트가 source한다. 허용 목록 위치는 환경변수로 바꿀 수 없으므로(pkg/guard) 대조가
# 개발자의 실제 ~/.config/hive-cli/allow.yaml에 좌우되지 않게, 그 파일이 있으면 멈춘다.
# 홈은 $HOME이 아니라 계정 정보(passwd)에서 읽는다 — pkg/guard.Path와 같다.
home="$(eval echo "~$(id -un)")"
if [ -e "$home/.config/hive-cli/allow.yaml" ]; then
  echo "허용 목록 $home/.config/hive-cli/allow.yaml 이 있어 출력 대조가 달라질 수 있다 — 옮겨 두고 다시 실행하라" >&2
  exit 2
fi
