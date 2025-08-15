#!/bin/bash

# Script to test all examples and report build status
echo "🧪 Testing All Examples"
echo "======================"

FAILED_EXAMPLES=()
PASSED_EXAMPLES=()
SKIPPED_EXAMPLES=()

# Function to test example
test_example() {
    local example_dir="$1"
    local example_name="$2"
    
    if [ ! -d "$example_dir" ]; then
        echo "⚠️  Skipping $example_name (directory not found)"
        SKIPPED_EXAMPLES+=("$example_name")
        return
    fi
    
    if [ ! -f "$example_dir/main.go" ]; then
        echo "⚠️  Skipping $example_name (no main.go)"
        SKIPPED_EXAMPLES+=("$example_name")
        return
    fi
    
    echo -n "Testing $example_name... "
    cd "$example_dir"
    
    # Try to tidy modules if go.mod exists
    if [ -f "go.mod" ]; then
        go mod tidy &>/dev/null
    fi
    
    # Build the example
    if go build -o example_binary main.go &>/dev/null; then
        echo "✅ PASS"
        PASSED_EXAMPLES+=("$example_name")
    else
        echo "❌ FAIL"
        FAILED_EXAMPLES+=("$example_name")
        # Try to get error details
        go build -o example_binary main.go 2>&1 | head -3
    fi
    
    # Clean up
    rm -f example_binary
    cd - &>/dev/null
}

# Get the script directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_ROOT="$( cd "$SCRIPT_DIR/.." && pwd )"

cd "$PROJECT_ROOT"

# Test all examples in examples/ directory
echo ""
echo "📁 Testing Examples"
echo "==================="

# Main examples with main.go files
test_example "examples/01-quickstart" "01-quickstart"
test_example "examples/2-programmatic" "2-programmatic"
test_example "examples/4-built-in-evaluators" "4-built-in-evaluators"
test_example "examples/5-custom-evaluators" "5-custom-evaluators"
test_example "examples/6-conversational-evaluation" "6-conversational-evaluation"
test_example "examples/7-openai-provider" "7-openai-provider"
test_example "examples/9-multiple-providers" "9-multiple-providers"
test_example "examples/19-agent-evaluation" "19-agent-evaluation"

# Note: examples_new directory contains experimental code that references
# non-existent pkg/gophereval package - skipping these for now
# test_example "examples_new/programmatic" "new-programmatic"
# test_example "examples_new/rag_evaluation" "new-rag-evaluation"

# Summary
echo ""
echo "📊 Test Summary"
echo "==============="
echo "✅ Passed: ${#PASSED_EXAMPLES[@]}"
echo "❌ Failed: ${#FAILED_EXAMPLES[@]}"
echo "⚠️  Skipped: ${#SKIPPED_EXAMPLES[@]}"

if [ ${#PASSED_EXAMPLES[@]} -gt 0 ]; then
    echo ""
    echo "✅ Passed Examples:"
    for example in "${PASSED_EXAMPLES[@]}"; do
        echo "   - $example"
    done
fi

if [ ${#FAILED_EXAMPLES[@]} -gt 0 ]; then
    echo ""
    echo "❌ Failed Examples:"
    for example in "${FAILED_EXAMPLES[@]}"; do
        echo "   - $example"
    done
fi

if [ ${#SKIPPED_EXAMPLES[@]} -gt 0 ]; then
    echo ""
    echo "⚠️  Skipped Examples:"
    for example in "${SKIPPED_EXAMPLES[@]}"; do
        echo "   - $example"
    done
fi

# Exit with appropriate code
if [ ${#FAILED_EXAMPLES[@]} -gt 0 ]; then
    echo ""
    echo "❌ Some examples failed to build!"
    exit 1
else
    echo ""
    echo "🎉 All runnable examples build successfully!"
    exit 0
fi