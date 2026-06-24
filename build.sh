#!/bin/bash
set -e

APP_NAME="dooray-cli"
BUILD_DIR="./dist"

mkdir -p "$BUILD_DIR"

OS="$(uname -s)"
ARCH="$(uname -m)"

case "$OS" in
  Darwin)
    GOOS=darwin
    case "$ARCH" in
      arm64) GOARCH=arm64 ;;
      *)     GOARCH=amd64 ;;
    esac
    ;;
  Linux)
    GOOS=linux
    GOARCH=amd64
    ;;
  *)
    echo "Unsupported OS: $OS"
    exit 1
    ;;
esac

OUT="$BUILD_DIR/${APP_NAME}-${GOOS}-${GOARCH}"

GOOS=$GOOS GOARCH=$GOARCH go build -ldflags="-s -w" -o "$OUT" ./cmd/
cp "$OUT" "./${APP_NAME}"

echo "Build complete: $OUT"
echo "Copied to: ./${APP_NAME}"
