#!/bin/bash
# Environment variable test

set -euo pipefail

# Get project root directory
ROOT_DIR=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT_DIR"

echo "=== Environment Variable Test ==="
echo "Project root directory: $ROOT_DIR"
echo "Current working directory: $(pwd)"

# Clean previous logs
rm -rf tests/logs/*
mkdir -p tests/logs

# Start Caddy
echo "Starting Caddy..."
BIN="./caddy"
CFG="tests/configs/env_vars_test.json"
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
if [ -f "tests/logs/env_vars.txt" ]; then
    echo "✅ Environment variable file generated"
    echo "File contents:"
    cat "tests/logs/env_vars.txt"
    
    # Verify environment variables
    if grep -q "EVENT_TYPE=started" "tests/logs/env_vars.txt"; then
        echo "✅ EVENT_TYPE correct"
    else
        echo "❌ EVENT_TYPE incorrect"
        exit 1
    fi
    
    if grep -q "CUSTOM_VAR=hello" "tests/logs/env_vars.txt"; then
        echo "✅ CUSTOM_VAR correct"
    else
        echo "❌ CUSTOM_VAR incorrect"
        exit 1
    fi
    
    echo "✅ Environment variable test passed"
else
    echo "❌ Environment variable file not generated"
    echo "Caddy logs:"
    cat "$LOG_DIR/caddy.log"
    exit 1
fi
