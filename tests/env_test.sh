#!/bin/bash
# Environment variable test script

echo "=== Environment Variable Test ==="
echo "Script name: $0"
echo "Script PID: $$"
echo "Current time: $(date)"
echo ""
echo "--- Caddy Event Environment Variables ---"
echo "EVENT_TYPE: ${EVENT_TYPE:-Not set}"
echo "DOMAIN: ${DOMAIN:-Not set}"
echo "CERT_FILE: ${CERT_FILE:-Not set}"
echo "KEY_FILE: ${KEY_FILE:-Not set}"
echo "TIMESTAMP: ${TIMESTAMP:-Not set}"
echo "CUSTOM_VAR: ${CUSTOM_VAR:-Not set}"
echo ""
echo "--- System Environment Variables ---"
echo "PATH: $PATH"
echo "PWD: $PWD"
echo "USER: $USER"
echo ""
echo "--- Event Data Validation ---"
if [ -n "$CERT_FILE" ] && [ -f "$CERT_FILE" ]; then
    echo "✅ Certificate file exists: $CERT_FILE"
    echo "File size: $(ls -lh "$CERT_FILE" | awk '{print $5}')"
else
    echo "⚠️  Certificate file does not exist or not specified"
fi

if [ -n "$KEY_FILE" ] && [ -f "$KEY_FILE" ]; then
    echo "✅ Private key file exists: $KEY_FILE"
    echo "File size: $(ls -lh "$KEY_FILE" | awk '{print $5}')"
else
    echo "⚠️  Private key file does not exist or not specified"
fi

echo "=== Test Complete ==="

# Write key environment variables to file for test assertion
mkdir -p "$(dirname "$0")/../tests/logs"
{
  echo "EVENT_TYPE=${EVENT_TYPE:-}"
  echo "DOMAIN=${DOMAIN:-}"
  echo "CERT_FILE=${CERT_FILE:-}"
  echo "KEY_FILE=${KEY_FILE:-}"
  echo "TIMESTAMP=${TIMESTAMP:-}"
  echo "CUSTOM_VAR=${CUSTOM_VAR:-}"
} > "$(dirname "$0")/../tests/logs/env_vars.txt"