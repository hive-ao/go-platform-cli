#!/bin/bash
set -e

APP_NAME="gitlab-cli"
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

CONFIG_DIR="$HOME/.gitlab-cli"
CONFIG_FILE="$CONFIG_DIR/config.yaml"

if [ ! -f "$CONFIG_FILE" ] && [ -t 0 ]; then
  echo ""
  echo "설정 파일이 없습니다 ($CONFIG_FILE)."
  echo "필수 정보만 입력받아 최소 설정을 생성합니다. 나머지 옵션은 config.yaml.example을 참고해 직접 추가하세요."
  read -r -p "GitLab 호스트 URL (예: https://gitlab.example.com): " GITLAB_CLI_SETUP_HOST
  read -r -s -p "Personal Access Token: " GITLAB_CLI_SETUP_TOKEN
  echo ""

  mkdir -p "$CONFIG_DIR"
  cat > "$CONFIG_FILE" <<EOF
# ~/.gitlab-cli/config.yaml
# build.sh가 생성한 최소 설정. project/output/agent 등 나머지 옵션은
# config.yaml.example을 참고해 필요할 때 직접 추가한다.

default:
  host: "${GITLAB_CLI_SETUP_HOST}"
  token: "${GITLAB_CLI_SETUP_TOKEN}"
  timeout: 30
EOF
  chmod 600 "$CONFIG_FILE"

  echo "설정 파일 생성됨: $CONFIG_FILE"
elif [ ! -f "$CONFIG_FILE" ]; then
  echo ""
  echo "설정 파일이 없습니다 ($CONFIG_FILE). 비대화형 실행이라 생성을 건너뜁니다."
  echo "config.yaml.example을 참고해 직접 생성하세요."
fi
