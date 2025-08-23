#!/bin/bash
# Error abort test

set -euo pipefail

# Get project root directory
ROOT_DIR=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT_DIR"

echo "=== Error Abort Test ==="
echo "Project root directory: $ROOT_DIR"
echo "Current working directory: $(pwd)"

# Clean previous logs
rm -rf tests/logs/*
mkdir -p tests/logs

# Start Caddy
echo "Starting Caddy..."
BIN="./caddy"
CFG="tests/configs/abort_on_error_test.json"
LOG_DIR="tests/logs"

# Ensure Caddy is executable
if [ ! -x "$BIN" ]; then
    echo "Error: Caddy binary file does not exist or is not executable: $BIN"
    exit 1
fi

# Start Caddy
echo "Starting Caddy with config file: $CFG"
"$BIN" run --config "$CFG" > "$LOG_DIR/caddy.log" 2>&1 &
CADDY_PID=$!

# Wait for Caddy to start
echo "Waiting for Caddy to start..."
sleep 3

# Check if Caddy started successfully
if ! curl -s http://localhost:8080 > /dev/null 2>&1; then
    echo "Error: Caddy failed to start"
    echo "Caddy logs:"
    cat "$LOG_DIR/caddy.log"
    kill $CADDY_PID 2>/dev/null || true
    exit 1
fi

echo "Caddy started successfully, port 8080 accessible"

# Send HTTP request to trigger event
echo "Sending HTTP request to trigger event..."
curl -s http://localhost:8080 > /dev/null

# Wait for event processing
echo "Waiting for event processing..."
sleep 2

# Stop Caddy
echo "Stopping Caddy..."
kill $CADDY_PID 2>/dev/null || true
wait $CADDY_PID 2>/dev/null || true

# Check results
echo "Checking test results..."
if [ ! -f "tests/logs/should_not_run.txt" ]; then
    echo "✅ Error abort function working properly, second handler not executed"
    echo "✅ Error abort test passed"
else
    echo "❌ Error abort function abnormal, second handler was executed"
    echo "File contents:"
    cat "tests/logs/should_not_run.txt"
    exit 1
fi