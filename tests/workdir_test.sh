#!/bin/bash
# Working directory test script

echo "=== Working Directory Test ==="
echo "Script name: $0"
echo "Script PID: $$"
echo "Current time: $(date)"
echo ""
echo "--- Directory Information ---"
echo "Current working directory: $(pwd)"
echo "Script directory: $(dirname "$0")"
echo "HOME directory: $HOME"
echo ""
echo "--- File List ---"
echo "Current directory files:"
ls -la | head -10
echo ""
echo "--- Environment Variables ---"
echo "PWD: $PWD"
echo "OLDPWD: ${OLDPWD:-Not set}"
echo ""
echo "--- Test File Operations ---"
# Try to create test file
test_file="workdir_test_$(date +%s).txt"
echo "Creating test file: $test_file"
echo "Test content - Created time: $(date)" > "$test_file"

# Write working directory marker for test assertion
mkdir -p "$(dirname "$0")/../tests/logs"
pwd > "$(dirname "$0")/../tests/logs/workdir_pwd.txt"

if [ -f "$test_file" ]; then
    echo "✅ Successfully created file: $test_file"
    echo "File contents:"
    cat "$test_file"
    echo ""
    echo "Deleting test file..."
    rm "$test_file"
    echo "✅ Test file deleted"
else
    echo "❌ Failed to create file"
fi

echo "=== Working Directory Test Complete ==="