#!/bin/bash

# Build script for GopherEvals examples
# This script builds and optionally runs all examples in the examples directory

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
BUILD_DIR="build/examples"
EXAMPLES_DIR="examples"
BINARY_NAME="gopherevals"

# Parse command line arguments
RUN_EXAMPLES=false
VERBOSE=false
SPECIFIC_EXAMPLE=""

while [[ $# -gt 0 ]]; do
    case $1 in
        --run|-r)
            RUN_EXAMPLES=true
            shift
            ;;
        --verbose|-v)
            VERBOSE=true
            shift
            ;;
        --example|-e)
            SPECIFIC_EXAMPLE="$2"
            shift 2
            ;;
        --help|-h)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  -r, --run          Run examples after building"
            echo "  -v, --verbose      Enable verbose output"
            echo "  -e, --example NAME Build/run specific example"
            echo "  -h, --help         Show this help message"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            exit 1
            ;;
    esac
done

# Function to print colored messages
print_msg() {
    local color=$1
    local msg=$2
    echo -e "${color}${msg}${NC}"
}

# Function to build an example
build_example() {
    local example_dir=$1
    local example_name=$(basename "$example_dir")
    
    if [ ! -f "$example_dir/main.go" ]; then
        print_msg "$YELLOW" "  ⚠ Skipping $example_name (no main.go found)"
        return
    fi
    
    print_msg "$BLUE" "  Building $example_name..."
    
    local output_path="$BUILD_DIR/$example_name"
    
    if [ "$VERBOSE" = true ]; then
        go build -v -o "$output_path" "$example_dir/main.go"
    else
        go build -o "$output_path" "$example_dir/main.go" 2>/dev/null
    fi
    
    if [ $? -eq 0 ]; then
        print_msg "$GREEN" "  ✓ Built: $output_path"
        return 0
    else
        print_msg "$RED" "  ✗ Failed to build $example_name"
        return 1
    fi
}

# Function to run an example
run_example() {
    local example_name=$1
    local example_binary="$BUILD_DIR/$example_name"
    
    if [ ! -f "$example_binary" ]; then
        print_msg "$RED" "  ✗ Binary not found: $example_binary"
        return 1
    fi
    
    print_msg "$BLUE" "  Running $example_name..."
    
    # Check if config file exists for this example
    local config_file="$EXAMPLES_DIR/$example_name/config.yaml"
    if [ -f "$config_file" ]; then
        "$example_binary" -c "$config_file"
    else
        "$example_binary"
    fi
    
    if [ $? -eq 0 ]; then
        print_msg "$GREEN" "  ✓ $example_name completed successfully"
    else
        print_msg "$RED" "  ✗ $example_name failed"
    fi
}

# Main execution
main() {
    print_msg "$BLUE" "=== GopherEvals Examples Build Script ==="
    
    # Create build directory
    mkdir -p "$BUILD_DIR"
    
    # Build main binary first if needed
    if [ ! -f "build/$BINARY_NAME" ]; then
        print_msg "$YELLOW" "Main binary not found, building..."
        make build
    fi
    
    # Get list of examples to build
    if [ -n "$SPECIFIC_EXAMPLE" ]; then
        EXAMPLES=("$EXAMPLES_DIR/$SPECIFIC_EXAMPLE")
    else
        EXAMPLES=("$EXAMPLES_DIR"/*/.)
    fi
    
    # Build examples
    print_msg "$BLUE" "\n📦 Building Examples..."
    
    local build_count=0
    local fail_count=0
    
    for example_dir in "${EXAMPLES[@]}"; do
        example_dir=${example_dir%/.}  # Remove trailing /.
        
        if [ -d "$example_dir" ] && [ "$example_dir" != "$EXAMPLES_DIR/datasets" ] && [ "$example_dir" != "$EXAMPLES_DIR/providers" ]; then
            if build_example "$example_dir"; then
                ((build_count++))
            else
                ((fail_count++))
            fi
        fi
    done
    
    print_msg "$GREEN" "\n✓ Built $build_count examples"
    if [ $fail_count -gt 0 ]; then
        print_msg "$RED" "✗ Failed to build $fail_count examples"
    fi
    
    # Run examples if requested
    if [ "$RUN_EXAMPLES" = true ]; then
        print_msg "$BLUE" "\n🚀 Running Examples..."
        
        for example_dir in "${EXAMPLES[@]}"; do
            example_dir=${example_dir%/.}
            
            if [ -d "$example_dir" ] && [ "$example_dir" != "$EXAMPLES_DIR/datasets" ] && [ "$example_dir" != "$EXAMPLES_DIR/providers" ]; then
                example_name=$(basename "$example_dir")
                
                if [ -f "$BUILD_DIR/$example_name" ]; then
                    print_msg "$YELLOW" "\n--- Running: $example_name ---"
                    run_example "$example_name"
                    echo ""  # Add spacing between examples
                fi
            fi
        done
    fi
    
    print_msg "$GREEN" "\n✓ Build script completed"
    
    # Show next steps
    if [ "$RUN_EXAMPLES" = false ]; then
        print_msg "$BLUE" "\nNext steps:"
        echo "  • Run all examples:     $0 --run"
        echo "  • Run specific example:  $0 --run --example 1_basic_cli"
        echo "  • View built binaries:   ls -la $BUILD_DIR/"
    fi
}

# Run main function
main