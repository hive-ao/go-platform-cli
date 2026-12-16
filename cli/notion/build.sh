#!/bin/bash
set -e

APP_NAME="notion-cli"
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

CONFIG_FILE="$HOME/.notion-cli/config.yaml"

if [ ! -f "$CONFIG_FILE" ] && [ -t 0 ]; then
  echo ""
  echo "설정 파일이 없습니다 ($CONFIG_FILE). 로그인을 진행합니다."
  "$INSTALL_DIR/${APP_NAME}" auth login
elif [ ! -f "$CONFIG_FILE" ]; then
  echo ""
  echo "설정 파일이 없습니다 ($CONFIG_FILE). 비대화형 실행이라 생성을 건너뜁니다."
  echo "'${APP_NAME} auth login'을 실행하거나 NOTION_CLI_TOKEN 환경변수로 직접 지정하세요."
fi
