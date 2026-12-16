#!/bin/bash
set -e

APP_NAME="brave-cli"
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

echo ""
echo "토큰은 'brave-cli auth login' 또는 BRAVE_CLI_TOKEN 환경변수로 지정하세요."
