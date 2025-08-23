#!/bin/bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "$0")/.." && pwd)

run() {
  echo "\n==== RUN $1 ===="
  bash "$ROOT_DIR/tests/$1"
}

run test_all_events.sh || true
run test_env_vars.sh
run test_shell_mode.sh
run test_workdir.sh
run test_timeout.sh
run test_abort_on_error.sh
run test_placeholder_assert.sh

if [ "${RUN_TLS_TESTS:-0}" = "1" ]; then
  echo "\nRUN_TLS_TESTS=1 detected, running TLS-related tests..."
  run test_tls_events.sh || true
else
  echo "\nSkipping TLS-related tests. Set RUN_TLS_TESTS=1 to enable."
fi

echo "\nNon-TLS tests finished."


