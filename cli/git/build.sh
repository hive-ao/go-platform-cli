#!/bin/bash
set -e

APP_NAME="git-cli"
BUILD_DIR="./dist"
INSTALL_DIR="$HOME/.local/bin"

mkdir -p "$BUILD_DIR" "$INSTALL_DIR"

GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-arm64" ./cmd/
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-amd64" ./cmd/

echo "Build complete:"
ls -lh "$BUILD_DIR"/

LOCAL_OS="$(go env GOOS)"
LOCAL_ARCH="$(go env GOARCH)"
TMP_BIN=""

if [ "$LOCAL_OS" = "darwin" ]; then
  SRC="$BUILD_DIR/${APP_NAME}-darwin-${LOCAL_ARCH}"
else
  # 배포 대상은 macOS뿐이라 dist/에는 darwin 바이너리만 둔다.
  # WSL/Linux 등에서 실행하면 로컬 개발용으로만 현재 플랫폼 바이너리를 임시로 빌드해 설치한다.
  TMP_BIN="$(mktemp)"
  GOOS="$LOCAL_OS" GOARCH="$LOCAL_ARCH" go build -ldflags="-s -w" -o "$TMP_BIN" ./cmd/
  SRC="$TMP_BIN"
fi

"$(dirname "$0")/../../scripts/install-bin.sh" "$SRC" "$INSTALL_DIR/${APP_NAME}"
[ -n "$TMP_BIN" ] && rm -f "$TMP_BIN"
echo ""
echo "Installed: $INSTALL_DIR/${APP_NAME} (from $SRC)"
case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) echo "PATH에 $INSTALL_DIR 이(가) 없습니다. 셸 설정에 추가하세요." ;;
esac
