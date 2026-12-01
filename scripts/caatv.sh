#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [[ -f "$SCRIPT_DIR/../go.mod" ]]; then
  REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
  APP_ROOT="$REPO_ROOT"
  HAS_SOURCE=1
elif [[ -f "$SCRIPT_DIR/go.mod" ]]; then
  REPO_ROOT="$SCRIPT_DIR"
  APP_ROOT="$SCRIPT_DIR"
  HAS_SOURCE=1
else
  REPO_ROOT=""
  APP_ROOT="$SCRIPT_DIR"
  HAS_SOURCE=0
fi

MODE="${1:-help}"
if [[ $# -gt 0 ]]; then
  shift
fi

ADDR="${CAATV_ADDR:-:4545}"
DATA_DIR="${CAATV_DATA_DIR:-.caatv}"
NAME="${CAATV_NAME:-}"
DIST_DIR="${CAATV_DIST_DIR:-}"
OPEN_BROWSER=0
FOLLOW=0
FOREGROUND=0
SKIP_INSTALL=0
REBUILD=0
TIMEOUT_SECONDS="${CAATV_HEALTH_TIMEOUT:-45}"

timestamp() {
  date +"%H:%M:%S"
}

log() {
  printf '[%s] [caatv] %s\n' "$(timestamp)" "$*" >&2
}

die() {
  log "ERROR: $*"
  exit 1
}

usage() {
  cat <<'USAGE'
CAATV unified entry

Usage:
  ./scripts/caatv.sh dev [options]
  ./scripts/caatv.sh build [options]
  ./scripts/caatv.sh package-start [options]
  ./scripts/caatv.sh tauri-dev [options]
  ./scripts/caatv.sh tauri-build [options]
  ./scripts/caatv.sh status
  ./scripts/caatv.sh logs
  ./scripts/caatv.sh stop

Modes:
  dev             Build a local dev binary, serve filesystem UI assets, and run Tailwind watch.
  build           Build the release Go package for this Linux/macOS machine.
  package-start   Start the release package; builds it first if missing or --rebuild is used.
  tauri-dev       Start the Tauri desktop shell in development mode.
  tauri-build     Build the Tauri desktop shell package.
  status          Show the managed CAATV process and useful URLs.
  logs            Follow CAATV logs.
  stop            Stop the managed CAATV process and Tailwind watcher.

Options:
  --addr VALUE       Listen address, default :4545.
  --local            Shortcut for --addr 127.0.0.1:4545.
  --lan              Shortcut for --addr :4545.
  --data-dir VALUE   Runtime data directory, default .caatv.
  --name VALUE       Device display name.
  --dist-dir VALUE   Release output directory.
  --open             Open the host console after the health check passes.
  --follow           Follow logs after startup.
  --foreground       Run the app in the foreground for debugging.
  --skip-install     Do not install npm dependencies automatically.
  --rebuild          Rebuild before package-start.
  --timeout SECONDS  Health-check timeout, default 45.
USAGE
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --addr)
      ADDR="${2:-}"
      [[ -n "$ADDR" ]] || die "--addr requires a value"
      shift 2
      ;;
    --addr=*)
      ADDR="${1#*=}"
      shift
      ;;
    --local)
      ADDR="127.0.0.1:4545"
      shift
      ;;
    --lan)
      ADDR=":4545"
      shift
      ;;
    --data-dir)
      DATA_DIR="${2:-}"
      [[ -n "$DATA_DIR" ]] || die "--data-dir requires a value"
      shift 2
      ;;
    --data-dir=*)
      DATA_DIR="${1#*=}"
      shift
      ;;
    --name)
      NAME="${2:-}"
      [[ -n "$NAME" ]] || die "--name requires a value"
      shift 2
      ;;
    --name=*)
      NAME="${1#*=}"
      shift
      ;;
    --dist-dir)
      DIST_DIR="${2:-}"
      [[ -n "$DIST_DIR" ]] || die "--dist-dir requires a value"
      shift 2
      ;;
    --dist-dir=*)
      DIST_DIR="${1#*=}"
      shift
      ;;
    --open)
      OPEN_BROWSER=1
      shift
      ;;
    --no-open)
      OPEN_BROWSER=0
      shift
      ;;
    --follow)
      FOLLOW=1
      shift
      ;;
    --no-follow)
      FOLLOW=0
      shift
      ;;
    --foreground)
      FOREGROUND=1
      shift
      ;;
    --skip-install)
      SKIP_INSTALL=1
      shift
      ;;
    --rebuild)
      REBUILD=1
      shift
      ;;
    --timeout)
      TIMEOUT_SECONDS="${2:-}"
      [[ -n "$TIMEOUT_SECONDS" ]] || die "--timeout requires a value"
      shift 2
      ;;
    --timeout=*)
      TIMEOUT_SECONDS="${1#*=}"
      shift
      ;;
    -h|--help)
      MODE="help"
      shift
      ;;
    *)
      die "unknown option: $1"
      ;;
  esac
done

command_exists() {
  command -v "$1" >/dev/null 2>&1
}

require_source() {
  [[ "$HAS_SOURCE" -eq 1 ]] || die "source checkout is required for mode '$MODE'"
}

require_command() {
  command_exists "$1" || die "missing command: $1"
}

resolve_path() {
  local base="$1"
  local value="$2"
  case "$value" in
    /*) printf '%s\n' "$value" ;;
    *) printf '%s\n' "$base/$value" ;;
  esac
}

RUNTIME_DIR="$(resolve_path "$APP_ROOT" "$DATA_DIR")"
LOG_DIR="$RUNTIME_DIR/logs"
PID_PATH="$RUNTIME_DIR/caatv.pid"
CSS_PID_PATH="$RUNTIME_DIR/caatv-css.pid"
OUT_LOG="$LOG_DIR/caatv.out.log"
ERR_LOG="$LOG_DIR/caatv.err.log"
CSS_OUT_LOG="$LOG_DIR/tailwind.out.log"
CSS_ERR_LOG="$LOG_DIR/tailwind.err.log"

base_url() {
  local value="$1"
  if [[ "$value" =~ ^https?:// ]]; then
    printf '%s\n' "${value%/}"
  elif [[ "$value" =~ ^:([0-9]+)$ ]]; then
    printf 'http://127.0.0.1:%s\n' "${BASH_REMATCH[1]}"
  elif [[ "$value" =~ ^0\.0\.0\.0:([0-9]+)$ ]]; then
    printf 'http://127.0.0.1:%s\n' "${BASH_REMATCH[1]}"
  elif [[ "$value" =~ ^\[::\]:([0-9]+)$ ]]; then
    printf 'http://127.0.0.1:%s\n' "${BASH_REMATCH[1]}"
  elif [[ "$value" =~ ^([^:]+):([0-9]+)$ ]]; then
    printf 'http://%s:%s\n' "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}"
  else
    printf 'http://127.0.0.1:4545\n'
  fi
}

HOST_BASE_URL="$(base_url "$ADDR")"
HOST_CONSOLE_URL="$HOST_BASE_URL/host"
HEALTH_URL="$HOST_BASE_URL/api/host"

open_url() {
  local url="$1"
  if [[ "$(uname -s)" == "Darwin" ]]; then
    open "$url" >/dev/null 2>&1 || true
  elif command_exists xdg-open; then
    xdg-open "$url" >/dev/null 2>&1 || true
  fi
}

ensure_runtime_dirs() {
  mkdir -p "$LOG_DIR" "$RUNTIME_DIR"
}

read_pid() {
  local path="$1"
  [[ -f "$path" ]] || return 1
  tr -d '[:space:]' < "$path"
}

pid_alive() {
  local pid="$1"
  [[ "$pid" =~ ^[0-9]+$ ]] || return 1
  kill -0 "$pid" >/dev/null 2>&1
}

stop_pid_file() {
  local path="$1"
  local label="$2"
  local pid
  pid="$(read_pid "$path" 2>/dev/null || true)"
  if [[ -z "$pid" ]]; then
    rm -f "$path"
    return
  fi
  if pid_alive "$pid"; then
    log "stopping $label pid=$pid"
    kill "$pid" >/dev/null 2>&1 || true
    for _ in $(seq 1 30); do
      pid_alive "$pid" || break
      sleep 0.1
    done
    if pid_alive "$pid"; then
      log "$label pid=$pid did not exit after SIGTERM; sending SIGKILL"
      kill -9 "$pid" >/dev/null 2>&1 || true
    fi
  fi
  rm -f "$path"
}

stop_existing() {
  ensure_runtime_dirs
  stop_pid_file "$PID_PATH" "server"
  stop_pid_file "$CSS_PID_PATH" "tailwind"
}

print_recent_logs() {
  log "recent logs:"
  for file in "$ERR_LOG" "$OUT_LOG" "$CSS_ERR_LOG" "$CSS_OUT_LOG"; do
    if [[ -f "$file" ]]; then
      printf '\n==> %s <==\n' "$file"
      tail -n 80 "$file" || true
    fi
  done
}

follow_logs() {
  local files=()
  for file in "$OUT_LOG" "$ERR_LOG" "$CSS_OUT_LOG" "$CSS_ERR_LOG"; do
    [[ -f "$file" ]] && files+=("$file")
  done
  if [[ "${#files[@]}" -eq 0 ]]; then
    log "no log files yet: $LOG_DIR"
    return
  fi
  log "following logs; Ctrl+C stops the log view, use '$0 stop' to stop the service"
  tail -n 80 -F "${files[@]}"
}

wait_for_health() {
  local pid
  pid="$(read_pid "$PID_PATH" 2>/dev/null || true)"
  for second in $(seq 1 "$TIMEOUT_SECONDS"); do
    if [[ -n "$pid" ]] && ! pid_alive "$pid"; then
      log "server process exited before it became healthy"
      print_recent_logs
      return 1
    fi
    if command_exists curl && curl -fsS --max-time 2 "$HEALTH_URL" >/dev/null 2>&1; then
      log "health check passed: $HEALTH_URL"
      return 0
    fi
    if [[ "$second" -eq 1 || $((second % 3)) -eq 0 ]]; then
      log "waiting for health ${second}/${TIMEOUT_SECONDS}s: $HEALTH_URL"
    fi
    sleep 1
  done
  log "health check timed out after ${TIMEOUT_SECONDS}s"
  print_recent_logs
  return 1
}

ensure_node_deps() {
  local required="$1"
  if ! command_exists npm; then
    if [[ "$required" == "required" ]]; then
      die "npm is required to build CSS"
    fi
    log "npm not found; using existing CSS and disabling Tailwind watch"
    return 1
  fi
  if [[ "$SKIP_INSTALL" -eq 0 && ! -d "$REPO_ROOT/node_modules/tailwindcss" ]]; then
    log "installing npm dependencies"
    (cd "$REPO_ROOT" && npm ci --no-audit --no-fund)
  fi
}

build_css_once() {
  local required="${1:-optional}"
  require_source
  ensure_node_deps "$required" || return 0
  log "building CSS"
  if ! (cd "$REPO_ROOT" && npm run build:css); then
    if [[ "$required" == "required" ]]; then
      die "CSS build failed"
    fi
    log "CSS build failed; continuing with existing ui/static/assets/app.css"
  fi
}

start_tailwind_watch() {
  require_source
  ensure_node_deps "optional" || return 0
  local tailwind_bin="$REPO_ROOT/node_modules/.bin/tailwindcss"
  if [[ ! -x "$tailwind_bin" ]]; then
    log "Tailwind binary not found; CSS watch disabled"
    return 0
  fi
  : > "$CSS_OUT_LOG"
  : > "$CSS_ERR_LOG"
  log "starting Tailwind watcher"
  (
    cd "$REPO_ROOT"
    nohup "$tailwind_bin" -i ./ui/static/assets/app.tailwind.css -o ./ui/static/assets/app.css --watch >"$CSS_OUT_LOG" 2>"$CSS_ERR_LOG" &
    echo $! > "$CSS_PID_PATH"
  )
  local css_pid
  css_pid="$(read_pid "$CSS_PID_PATH" 2>/dev/null || true)"
  if [[ -n "$css_pid" ]]; then
    log "Tailwind watcher pid=$css_pid"
  fi
}

build_dev_binary() {
  require_source
  require_command go
  local bin_dir="$RUNTIME_DIR/bin"
  local bin_path="$bin_dir/caatv-dev"
  mkdir -p "$bin_dir"
  log "building dev server binary: $bin_path"
  (cd "$REPO_ROOT" && go build -trimpath -o "$bin_path" ./cmd/caatv-server)
  printf '%s\n' "$bin_path"
}

go_env_or_uname() {
  local key="$1"
  if command_exists go; then
    go env "$key"
    return
  fi
  if [[ "$key" == "GOOS" ]]; then
    uname -s | tr '[:upper:]' '[:lower:]'
  else
    uname -m
  fi
}

release_dist_dir() {
  if [[ -n "$DIST_DIR" ]]; then
    resolve_path "$APP_ROOT" "$DIST_DIR"
    return
  fi
  local goos goarch
  goos="$(go_env_or_uname GOOS)"
  goarch="$(go_env_or_uname GOARCH)"
  printf '%s/dist/caatv-%s-%s\n' "$APP_ROOT" "$goos" "$goarch"
}

build_release() {
  require_source
  require_command go
  local dist_dir bin_path archive_path
  dist_dir="$(release_dist_dir)"
  [[ ! -L "$dist_dir" ]] || die "release directory cannot be a symbolic link: $dist_dir"
  mkdir -p "$(dirname "$dist_dir")"
  if [[ -d "$dist_dir" ]]; then
    dist_dir="$(cd "$dist_dir" && pwd -P)"
  else
    dist_dir="$(cd "$(dirname "$dist_dir")" && pwd -P)/$(basename "$dist_dir")"
  fi
  local source_path entry known_package=0
  source_path="$(cd "$REPO_ROOT" && pwd -P)"
  case "$source_path/" in
    "$dist_dir/"*) die "release directory cannot be the source directory or its parent: $dist_dir" ;;
  esac
  [[ "$dist_dir" != / ]] || die "release directory cannot be the filesystem root"
  [[ -f "$dist_dir/caatv" && -f "$dist_dir/caatv.sh" ]] && known_package=1
  if [[ -d "$dist_dir" ]]; then
    while IFS= read -r -d '' entry; do
      [[ "$known_package" -eq 1 ]] || die "refusing to replace unrelated files; choose a new --dist-dir: $dist_dir"
      case "$(basename "$entry")" in
        caatv|caatv.sh|README.md|README.en.md|README.zh-CN.md|LICENSE|SECURITY.md|THIRD_PARTY_NOTICES.md|CONTRIBUTING.md|CODE_OF_CONDUCT.md|CHANGELOG.md|PRODUCT.md|DESIGN.md|caatv_requirements_for_codex.md|todo-list.md|TODO.md|result.md|docs|licenses|mobile|design-system) ;;
        *) die "refusing to replace a directory with unrelated files or runtime data; choose a new --dist-dir: $dist_dir" ;;
      esac
    done < <(find "$dist_dir" -mindepth 1 -maxdepth 1 -print0)
  fi
  build_css_once "required"
  bin_path="$dist_dir/caatv"
  archive_path="$dist_dir.tar.gz"
  log "building release package: $dist_dir"
  rm -rf "$dist_dir"
  mkdir -p "$dist_dir"
  (cd "$REPO_ROOT" && go build -trimpath -ldflags="-s -w" -o "$bin_path" ./cmd/caatv-server)
  cp "$REPO_ROOT/README.md" "$REPO_ROOT/README.zh-CN.md" "$REPO_ROOT/LICENSE" "$REPO_ROOT/SECURITY.md" "$REPO_ROOT/THIRD_PARTY_NOTICES.md" "$REPO_ROOT/CONTRIBUTING.md" "$REPO_ROOT/CODE_OF_CONDUCT.md" "$REPO_ROOT/CHANGELOG.md" "$REPO_ROOT/PRODUCT.md" "$REPO_ROOT/DESIGN.md" "$REPO_ROOT/TODO.md" "$REPO_ROOT/result.md" "$dist_dir/"
  cp -R "$REPO_ROOT/docs" "$REPO_ROOT/licenses" "$REPO_ROOT/design-system" "$dist_dir/"
  cp "$REPO_ROOT/caatv_requirements_for_codex.md" "$REPO_ROOT/todo-list.md" "$dist_dir/"
  mkdir -p "$dist_dir/mobile"
  cp "$REPO_ROOT/mobile/README.md" "$dist_dir/mobile/README.md"
  cp "$REPO_ROOT/scripts/caatv.sh" "$dist_dir/caatv.sh"
  chmod +x "$dist_dir/caatv" "$dist_dir/caatv.sh"
  rm -f "$archive_path"
  (cd "$(dirname "$dist_dir")" && tar -czf "$(basename "$archive_path")" "$(basename "$dist_dir")")
  log "release package ready:"
  printf '  %s\n' "$bin_path"
  printf '  %s\n' "$archive_path"
}

package_binary_path() {
  if [[ -x "$SCRIPT_DIR/caatv" ]]; then
    printf '%s\n' "$SCRIPT_DIR/caatv"
    return
  fi
  local dist_dir
  dist_dir="$(release_dist_dir)"
  printf '%s\n' "$dist_dir/caatv"
}

start_server() {
  local bin_path="$1"
  local work_dir="$2"
  shift 2
  local extra_args=("$@")
  local app_args=(--addr "$ADDR" --data-dir "$RUNTIME_DIR")
  if [[ -n "$NAME" ]]; then
    app_args+=(--name "$NAME")
  fi
  if [[ "${#extra_args[@]}" -gt 0 ]]; then
    app_args+=("${extra_args[@]}")
  fi

  ensure_runtime_dirs
  : > "$OUT_LOG"
  : > "$ERR_LOG"

  if [[ "$FOREGROUND" -eq 1 ]]; then
    log "starting in foreground: $bin_path"
    log "host console: $HOST_CONSOLE_URL"
    cd "$work_dir"
    exec "$bin_path" "${app_args[@]}"
  fi

  log "starting server in background"
  log "binary: $bin_path"
  log "logs: $LOG_DIR"
  (
    cd "$work_dir"
    nohup "$bin_path" "${app_args[@]}" >"$OUT_LOG" 2>"$ERR_LOG" &
    echo $! > "$PID_PATH"
  )

  local pid
  pid="$(read_pid "$PID_PATH" 2>/dev/null || true)"
  if [[ -z "$pid" ]]; then
    die "failed to record server pid"
  fi
  log "server pid=$pid"
  wait_for_health
  log "ready"
  printf '  host console: %s\n' "$HOST_CONSOLE_URL"
  printf '  remote entry: %s\n' "$HOST_BASE_URL/"
  printf '  status: %s status\n' "$0"
  printf '  logs: %s logs\n' "$0"
  printf '  stop: %s stop\n' "$0"

  if [[ "$OPEN_BROWSER" -eq 1 ]]; then
    open_url "$HOST_CONSOLE_URL"
  fi
  if [[ "$FOLLOW" -eq 1 ]]; then
    follow_logs
  fi
}

run_dev() {
  require_source
  ensure_runtime_dirs
  stop_existing
  build_css_once "optional"
  start_tailwind_watch
  local bin_path
  bin_path="$(build_dev_binary)"
  start_server "$bin_path" "$REPO_ROOT" --assets-dir ui
}

run_package_start() {
  local bin_path
  bin_path="$(package_binary_path)"
  if [[ "$REBUILD" -eq 1 || ! -x "$bin_path" ]]; then
    log "release binary missing or rebuild requested"
    build_release
    bin_path="$(package_binary_path)"
  fi
  [[ -x "$bin_path" ]] || die "release binary not found: $bin_path"
  stop_existing
  start_server "$bin_path" "$(dirname "$bin_path")"
}

run_tauri() {
  local npm_script="$1"
  require_source
  require_command npm
  local tauri_dir="$REPO_ROOT/desktop/tauri-shell"
  [[ -d "$tauri_dir" ]] || die "missing Tauri directory: $tauri_dir"
  if [[ "$SKIP_INSTALL" -eq 0 && ! -d "$tauri_dir/node_modules" ]]; then
    log "installing Tauri npm dependencies"
    (cd "$tauri_dir" && npm ci --no-audit --no-fund)
  fi
  log "running Tauri script: npm run $npm_script"
  (cd "$tauri_dir" && npm run "$npm_script")
}

show_status() {
  local pid
  pid="$(read_pid "$PID_PATH" 2>/dev/null || true)"
  if [[ -n "$pid" ]] && pid_alive "$pid"; then
    log "server running pid=$pid"
  else
    log "server not running"
  fi
  printf '  host console: %s\n' "$HOST_CONSOLE_URL"
  printf '  runtime dir: %s\n' "$RUNTIME_DIR"
  printf '  stdout log: %s\n' "$OUT_LOG"
  printf '  stderr log: %s\n' "$ERR_LOG"
  local css_pid
  css_pid="$(read_pid "$CSS_PID_PATH" 2>/dev/null || true)"
  if [[ -n "$css_pid" ]] && pid_alive "$css_pid"; then
    printf '  tailwind: running pid=%s\n' "$css_pid"
  else
    printf '  tailwind: not running\n'
  fi
}

case "$MODE" in
  help|-h|--help)
    usage
    ;;
  dev)
    run_dev
    ;;
  build)
    build_release
    ;;
  package-start)
    run_package_start
    ;;
  tauri-dev)
    run_tauri "tauri:dev"
    ;;
  tauri-build)
    run_tauri "tauri:build"
    ;;
  status)
    show_status
    ;;
  logs)
    follow_logs
    ;;
  stop)
    stop_existing
    log "stopped"
    ;;
  *)
    usage
    die "unknown mode: $MODE"
    ;;
esac
