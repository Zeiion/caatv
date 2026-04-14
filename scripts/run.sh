#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

ADDR="${CAATV_ADDR:-:4545}"
DATA_DIR="${CAATV_DATA_DIR:-.caatv}"
NAME="${CAATV_NAME:-}"

echo "[caatv] starting on ${ADDR}"
if [[ -n "$NAME" ]]; then
  exec go run ./cmd/caatv-server --addr "$ADDR" --data-dir "$DATA_DIR" --name "$NAME"
else
  exec go run ./cmd/caatv-server --addr "$ADDR" --data-dir "$DATA_DIR"
fi

