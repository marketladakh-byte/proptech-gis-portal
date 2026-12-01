#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

TIER="all"
COLLECT_ONLY=0
SKIP_IF_DOWN=0
JUNIT_PATH=""
EXTRA_ARGS=()

while [[ $# -gt 0 ]]; do
  case "$1" in
    --tier)
      TIER="${2:-all}"
      shift 2
      ;;
    --collect-only)
      COLLECT_ONLY=1
      shift
      ;;
    --skip-if-down)
      SKIP_IF_DOWN=1
      shift
      ;;
    --junit)
      JUNIT_PATH="${2:-}"
      shift 2
      ;;
    *)
      EXTRA_ARGS+=("$1")
      shift
      ;;
  esac
done

if [[ "$SKIP_IF_DOWN" -eq 1 ]]; then
  export E2E_SKIP_IF_DOWN=1
fi

if [[ -x "$SCRIPT_DIR/.venv/bin/python" ]]; then
  PY_BIN="$SCRIPT_DIR/.venv/bin/python"
else
  PY_BIN="python3"
fi

PYTEST_ARGS=()

case "$TIER" in
  all)
    ;;
  1|2|3|4)
    PYTEST_ARGS+=("-m" "tier${TIER}")
    ;;
  *)
    echo "Invalid --tier value: $TIER (expected all, 1, 2, 3, or 4)" >&2
    exit 2
    ;;
esac

if [[ "$COLLECT_ONLY" -eq 1 ]]; then
  PYTEST_ARGS+=("--collect-only" "-q")
fi

if [[ -n "$JUNIT_PATH" ]]; then
  PYTEST_ARGS+=("--junitxml=${JUNIT_PATH}")
fi

if [[ ${#EXTRA_ARGS[@]} -gt 0 ]]; then
  PYTEST_ARGS+=("${EXTRA_ARGS[@]}")
fi

exec "$PY_BIN" -m pytest "${PYTEST_ARGS[@]}"
