#!/bin/bash

# Test script for GopherEvals examples
# Tests that all examples compile successfully

echo "======================================"
echo "Testing GopherEvals Examples"
echo "======================================"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m' # No Color

# Track results
PASSED=0
FAILED=0
FAILED_EXAMPLES=""

# Function to test an example
test_example() {
    local dir=$1
    local name=$(basename "$dir")
    
    echo -n "Testing $name... "
    
    # Check if main.go exists
    if [ ! -f "$dir/main.go" ]; then
        echo -e "${RED}✗${NC} No main.go found"
        FAILED=$((FAILED + 1))
        FAILED_EXAMPLES="$FAILED_EXAMPLES\n  - $name (no main.go)"
        return
    fi
    
    # Try to build the example
    cd "$dir" > /dev/null 2>&1
    if go build -o test-binary 2>/dev/null; then
        echo -e "${GREEN}✓${NC} Builds successfully"
        PASSED=$((PASSED + 1))
        rm -f test-binary
    else
        echo -e "${RED}✗${NC} Build failed"
        FAILED=$((FAILED + 1))
        FAILED_EXAMPLES="$FAILED_EXAMPLES\n  - $name"
    fi
    cd - > /dev/null 2>&1
}

# Get the script directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

# Find all examples with main.go
for example_dir in examples/*/; do
    if [ -f "$example_dir/main.go" ]; then
        test_example "$example_dir"
    fi
done

# Summary
echo ""
echo "======================================"
echo "Test Summary"
echo "======================================"
echo -e "${GREEN}Passed:${NC} $PASSED"
echo -e "${RED}Failed:${NC} $FAILED"

if [ $FAILED -gt 0 ]; then
    echo -e "\n${RED}Failed examples:${NC}$FAILED_EXAMPLES"
    exit 1
else
    echo -e "\n${GREEN}All examples build successfully!${NC}"
fi