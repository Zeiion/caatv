#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

DIST_DIR="${CAATV_DIST_DIR:-dist/caatv-windows-amd64}"
ZIP_PATH="${DIST_DIR}.zip"

rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR"

echo "[caatv] building windows package in ${DIST_DIR}"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o "${DIST_DIR}/caatv.exe" ./cmd/caatv-server

cp README.md "${DIST_DIR}/README.md"
cp scripts/start-caatv.bat "${DIST_DIR}/start-caatv.bat"
cp scripts/start-caatv.ps1 "${DIST_DIR}/start-caatv.ps1"

if command -v zip >/dev/null 2>&1; then
  rm -f "$ZIP_PATH"
  parent_dir="$(dirname "$DIST_DIR")"
  base_name="$(basename "$DIST_DIR")"
  (
    cd "$parent_dir"
    zip -rq "${base_name}.zip" "$base_name"
  )
  echo "[caatv] zip ready: ${ZIP_PATH}"
else
  echo "[caatv] zip command not found, skipped zip packaging"
fi

echo "[caatv] package ready: ${DIST_DIR}/caatv.exe"

