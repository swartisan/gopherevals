# Quick Start Example

Get started with GopherEvals in under 5 minutes! This example shows the simplest way to evaluate an LLM's output.

## What This Example Does

Evaluates a simple Q&A model using:
- Basic faithfulness check (is the answer accurate?)
- JSON validity (if the output should be JSON)
- Answer relevancy (does the answer address the question?)

## Prerequisites

- Go 1.24+ installed
- OpenAI API key (or use mock model for testing)

## Setup

1. **Set your API key** (skip for mock testing):
```bash
export OPENAI_API_KEY="your-api-key"
```

2. **Install GopherEvals**:
```bash
go get github.com/swartisan/gopherevals
```

## Running the Example

### Option 1: Using the CLI

```bash
# Run with configuration file
gopherevals run -c config.yaml

# Run with inline options
gopherevals run \
  --model openai:gpt-3.5-turbo \
  --dataset dataset.jsonl \
  --evaluator faithfulness \
  --output results.json
```

### Option 2: Using Go Code

```bash
go run main.go
```

## Understanding the Results

The evaluation will output:
- **Overall score**: Percentage of tests that passed
- **Individual scores**: Score for each test case
- **Detailed feedback**: Why each test passed or failed

Example output:
```json
{
  "summary": {
    "total_tests": 3,
    "passed": 2,
    "failed": 1,
    "pass_rate": 0.67
  },
  "results": [
    {
      "test_id": "test-1",
      "input": "What is the capital of France?",
      "output": "The capital of France is Paris.",
      "scores": {
        "faithfulness": 1.0,
        "relevancy": 0.95
      },
      "passed": true
    }
  ]
}
```

## Next Steps

1. **Try different evaluators**: Edit `config.yaml` to add more evaluators
2. **Use your own data**: Replace `dataset.jsonl` with your test cases
3. **Customize thresholds**: Adjust passing scores in the configuration

## Learn More

- [Built-in Evaluators](../07-built-in-evaluators/)
- [Custom Evaluators](../08-custom-evaluators/)
- [Configuration Guide](../04-configuration/)