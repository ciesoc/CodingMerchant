#!/usr/bin/env bash
set -euo pipefail

APP_NAME="coding-merchant"
CLI_NAME="cm-cli"
BUILD_ID="20261203"
CHANNEL="Canary"
OUT_DIR="dist"

PLATFORMS=(
  "windows/amd64"
  "windows/arm64"
  "linux/amd64"
  "linux/arm64"
)

rm -rf "${OUT_DIR}"
mkdir -p "${OUT_DIR}"

echo "=================================================="
echo " Coding Merchant (${CHANNEL} · Build ${BUILD_ID})"
echo " Zero-CGO Cross-Platform Build"
echo "=================================================="

for platform in "${PLATFORMS[@]}"; do
  GOOS="${platform%/*}"
  GOARCH="${platform#*/}"
  EXT=""
  if [ "${GOOS}" = "windows" ]; then
    EXT=".exe"
  fi

  TARGET_DIR="${OUT_DIR}/${GOOS}_${GOARCH}"
  mkdir -p "${TARGET_DIR}"

  echo "[BUILD] ${GOOS}/${GOARCH} -> ${TARGET_DIR}"

  CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
    go build -trimpath -ldflags="-s -w" \
    -o "${TARGET_DIR}/${APP_NAME}${EXT}" ./cmd/server

  CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
    go build -trimpath -ldflags="-s -w" \
    -o "${TARGET_DIR}/${CLI_NAME}${EXT}" ./cmd/cli
done

echo "[DONE] All 4 target platforms built successfully under ./${OUT_DIR}/"
