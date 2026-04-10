#!/bin/bash
set -e

# Determine target triple
if [ -n "$1" ]; then
  TARGET_TRIPLE="$1"
else
  # Auto-detect current platform
  ARCH=$(uname -m)
  OS=$(uname -s)
  case "$OS" in
    Darwin)
      case "$ARCH" in
        arm64) TARGET_TRIPLE="aarch64-apple-darwin" ;;
        x86_64) TARGET_TRIPLE="x86_64-apple-darwin" ;;
      esac
      ;;
    Linux)
      case "$ARCH" in
        x86_64) TARGET_TRIPLE="x86_64-unknown-linux-gnu" ;;
        aarch64) TARGET_TRIPLE="aarch64-unknown-linux-gnu" ;;
      esac
      ;;
  esac
fi

if [ -z "$TARGET_TRIPLE" ]; then
  echo "Could not determine target triple. Pass it as argument."
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
SIDECAR_DIR="$PROJECT_DIR/sidecar"
OUTPUT_DIR="$PROJECT_DIR/src-tauri/binaries"

mkdir -p "$OUTPUT_DIR"

echo "Building Go sidecar for $TARGET_TRIPLE..."
cd "$SIDECAR_DIR"
CGO_ENABLED=0 go build -ldflags="-s -w" -o "$OUTPUT_DIR/anishelf-go-$TARGET_TRIPLE" .

echo "Built: $OUTPUT_DIR/anishelf-go-$TARGET_TRIPLE"
ls -lh "$OUTPUT_DIR/anishelf-go-$TARGET_TRIPLE"
