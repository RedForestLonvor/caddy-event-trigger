#!/bin/bash
set -euo pipefail

# Write progress to log file for external assertion when timeout kills only partial lines
LOG_FILE="${1:-tests/logs/timeout_progress.txt}"
DIRNAME=$(dirname "$LOG_FILE")
mkdir -p "$DIRNAME"

# Only output progress numbers for test assertion
for i in {1..30}; do
  echo "$i" > "$LOG_FILE"
  sleep 1
done