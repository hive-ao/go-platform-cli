#!/bin/bash
set -e

APP_NAME="google-cli"
BUILD_DIR="./dist"
INSTALL_DIR="$HOME/.local/bin"

mkdir -p "$BUILD_DIR" "$INSTALL_DIR"

GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-arm64" ./cmd/
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-amd64" ./cmd/

echo "Build complete:"
ls -lh "$BUILD_DIR"/

ARCH="$(uname -m)"
case "$ARCH" in
  arm64) SRC="$BUILD_DIR/${APP_NAME}-darwin-arm64" ;;
  *)     SRC="$BUILD_DIR/${APP_NAME}-darwin-amd64" ;;
esac

"$(dirname "$0")/../../scripts/install-bin.sh" "$SRC" "$INSTALL_DIR/${APP_NAME}"
echo ""
echo "Installed: $INSTALL_DIR/${APP_NAME} (from $SRC)"
echo "OAuth 클라이언트를 설정(~/.google-cli/config.yaml)에 넣은 뒤 '${APP_NAME} auth login'을 실행하세요."
