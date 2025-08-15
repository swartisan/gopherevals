#!/bin/bash

# Script to reorganize and validate examples
# This ensures all examples follow consistent structure and naming

set -e

echo "🔧 Reorganizing GopherEvals Examples"
echo "===================================="

# Define the new structure
declare -A EXAMPLE_MAPPING=(
    ["1-basic-cli"]="02-basic-cli"
    ["2-programmatic"]="03-programmatic"
    ["3-configuration"]="04-configuration"
    ["4-built-in-evaluators"]="07-built-in-evaluators"
    ["5-custom-evaluators"]="08-custom-evaluators"
    ["6-llm-as-judge"]="09-llm-as-judge"
    ["7-openai-provider"]="05-providers/openai"
    ["8-bedrock-provider"]="05-providers/bedrock"
    ["9-multiple-providers"]="05-providers/multi"
    ["10-dataset-formats"]="14-dataset-formats"
    ["11-synthetic-datasets"]="15-synthetic-data"
    ["12-dataset-analysis"]="16-dataset-analysis"
    ["13-experiments"]="17-experiments"
    ["14-analytics"]="18-analytics"
    ["15-comparison"]="19-comparison"
    ["16-tracing"]="21-tracing"
    ["17-monitoring"]="20-monitoring"
    ["18-rag-evaluation"]="10-rag-evaluation"
    ["19-agent-evaluation"]="11-agent-evaluation"
    ["20-code-evaluation"]="13-code-evaluation"
    ["6-conversational-evaluation"]="12-conversational"
)

# Create new directory structure
echo "📁 Creating new directory structure..."

# Getting Started
mkdir -p 01-quickstart
mkdir -p 02-basic-cli
mkdir -p 03-programmatic

# Configuration
mkdir -p 04-configuration
mkdir -p 05-providers/{openai,bedrock,multi}
mkdir -p 06-profiles

# Evaluators
mkdir -p 07-built-in-evaluators
mkdir -p 08-custom-evaluators
mkdir -p 09-llm-as-judge

# Advanced Evaluations
mkdir -p 10-rag-evaluation
mkdir -p 11-agent-evaluation
mkdir -p 12-conversational
mkdir -p 13-code-evaluation

# Data Management
mkdir -p 14-dataset-formats
mkdir -p 15-synthetic-data
mkdir -p 16-dataset-analysis

# Experiments & Analytics
mkdir -p 17-experiments
mkdir -p 18-analytics
mkdir -p 19-comparison

# Production
mkdir -p 20-monitoring
mkdir -p 21-tracing
mkdir -p 22-deployment
mkdir -p 23-ci-cd

# Integration Examples
mkdir -p 24-langchain
mkdir -p 25-api-server
mkdir -p 26-batch-processing

echo "✅ Directory structure created"

# Function to create a template README if missing
create_readme_template() {
    local dir=$1
    local title=$2
    
    if [ ! -f "$dir/README.md" ]; then
        cat > "$dir/README.md" << EOF
# $title

## Overview
This example demonstrates $title with GopherEvals.

## Prerequisites
- Go 1.24+
- API keys configured (if using external providers)

## Running the Example

### Using CLI
\`\`\`bash
gopherevals run -c config.yaml
\`\`\`

### Using Go
\`\`\`bash
go run main.go
\`\`\`

## What This Example Shows
- TODO: Add description

## Files
- \`config.yaml\` - Configuration file
- \`main.go\` - Go implementation
- \`dataset.jsonl\` - Sample test data

## Expected Output
TODO: Add expected output

## Learn More
- [Documentation](../../README.md)
EOF
        echo "  📝 Created README.md for $dir"
    fi
}

# Function to create a basic config.yaml if missing
create_config_template() {
    local dir=$1
    
    if [ ! -f "$dir/config.yaml" ]; then
        cat > "$dir/config.yaml" << EOF
# Configuration for this example

model:
  provider: openai
  name: gpt-3.5-turbo

dataset:
  path: dataset.jsonl

evaluators:
  - name: faithfulness

output:
  format: json
  path: results.json
EOF
        echo "  📄 Created config.yaml for $dir"
    fi
}

# Create templates for new examples
echo ""
echo "📝 Creating template files for new examples..."

create_readme_template "01-quickstart" "Quick Start"
create_readme_template "06-profiles" "Configuration Profiles"
create_readme_template "22-deployment" "Production Deployment"
create_readme_template "23-ci-cd" "CI/CD Integration"
create_readme_template "24-langchain" "LangChain Integration"
create_readme_template "25-api-server" "Evaluation API Server"
create_readme_template "26-batch-processing" "Batch Processing"

# Validate existing examples
echo ""
echo "🔍 Validating existing examples..."

validate_example() {
    local dir=$1
    local issues=0
    
    # Check for README
    if [ ! -f "$dir/README.md" ]; then
        echo "  ⚠️  $dir: Missing README.md"
        ((issues++))
    fi
    
    # Check for either config.yaml or main.go
    if [ ! -f "$dir/config.yaml" ] && [ ! -f "$dir/main.go" ]; then
        echo "  ⚠️  $dir: Missing config.yaml or main.go"
        ((issues++))
    fi
    
    # Check for go.mod if main.go exists
    if [ -f "$dir/main.go" ] && [ ! -f "$dir/go.mod" ]; then
        echo "  ℹ️  $dir: Has main.go but missing go.mod"
    fi
    
    if [ $issues -eq 0 ]; then
        echo "  ✅ $dir: Valid"
    fi
}

# Validate all directories
for dir in */; do
    if [ -d "$dir" ] && [ "$dir" != "shared-data/" ]; then
        validate_example "${dir%/}"
    fi
done

# Create index file for examples
echo ""
echo "📚 Creating examples index..."

cat > EXAMPLES_INDEX.md << 'EOF'
# Examples Index

## By Difficulty

### 🟢 Beginner
- [01-quickstart](01-quickstart/) - Start here!
- [02-basic-cli](02-basic-cli/) - CLI basics
- [07-built-in-evaluators](07-built-in-evaluators/) - Standard evaluators

### 🟡 Intermediate  
- [03-programmatic](03-programmatic/) - Go API usage
- [08-custom-evaluators](08-custom-evaluators/) - Custom metrics
- [10-rag-evaluation](10-rag-evaluation/) - RAG systems

### 🔴 Advanced
- [11-agent-evaluation](11-agent-evaluation/) - Agent behaviors
- [17-experiments](17-experiments/) - Experiment tracking
- [22-deployment](22-deployment/) - Production deployment

## By Use Case

### LLM Evaluation
- [07-built-in-evaluators](07-built-in-evaluators/)
- [09-llm-as-judge](09-llm-as-judge/)

### RAG Systems
- [10-rag-evaluation](10-rag-evaluation/)

### Agents
- [11-agent-evaluation](11-agent-evaluation/)

### Production
- [20-monitoring](20-monitoring/)
- [21-tracing](21-tracing/)
- [22-deployment](22-deployment/)

## By Feature

### Providers
- [05-providers/openai](05-providers/openai/)
- [05-providers/bedrock](05-providers/bedrock/)

### Data
- [14-dataset-formats](14-dataset-formats/)
- [15-synthetic-data](15-synthetic-data/)

### Analytics
- [17-experiments](17-experiments/)
- [18-analytics](18-analytics/)
EOF

echo "✅ Examples index created"

# Create test script for all examples
echo ""
echo "🧪 Creating test script..."

cat > test-all-examples.sh << 'EOF'
#!/bin/bash

# Test all examples to ensure they work

set -e

echo "🧪 Testing All Examples"
echo "======================"

FAILED=0
PASSED=0

test_example() {
    local dir=$1
    echo ""
    echo "Testing $dir..."
    
    if [ -f "$dir/main.go" ]; then
        if (cd "$dir" && go build -o /tmp/test-binary main.go 2>/dev/null); then
            echo "  ✅ Go build successful"
            ((PASSED++))
        else
            echo "  ❌ Go build failed"
            ((FAILED++))
        fi
    elif [ -f "$dir/config.yaml" ]; then
        # Just validate YAML syntax
        if python3 -c "import yaml; yaml.safe_load(open('$dir/config.yaml'))" 2>/dev/null; then
            echo "  ✅ Config valid"
            ((PASSED++))
        else
            echo "  ❌ Invalid config"
            ((FAILED++))
        fi
    else
        echo "  ⏭️  Skipped (no testable files)"
    fi
}

# Test each example
for dir in */; do
    if [ -d "$dir" ] && [ "$dir" != "shared-data/" ]; then
        test_example "${dir%/}"
    fi
done

echo ""
echo "==============================="
echo "Results: $PASSED passed, $FAILED failed"

if [ $FAILED -gt 0 ]; then
    exit 1
fi
EOF

chmod +x test-all-examples.sh

echo "✅ Test script created"

echo ""
echo "✨ Example reorganization complete!"
echo ""
echo "Next steps:"
echo "1. Review the new structure"
echo "2. Run ./test-all-examples.sh to validate"
echo "3. Update any broken references in documentation"