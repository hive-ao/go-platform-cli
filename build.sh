#!/bin/bash
set -e

APP_NAME="gitlab-cli"
BUILD_DIR="./dist"

mkdir -p "$BUILD_DIR"

GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-arm64" ./cmd/
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-amd64" ./cmd/

echo "Build complete:"
ls -lh "$BUILD_DIR"/
echo ""
echo "Install (Apple Silicon): cp $BUILD_DIR/${APP_NAME}-darwin-arm64 /usr/local/bin/${APP_NAME}"
echo "Install (Intel):         cp $BUILD_DIR/${APP_NAME}-darwin-amd64 /usr/local/bin/${APP_NAME}"
