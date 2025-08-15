# Basic CLI Usage

This example demonstrates the simplest way to use GopherEvals through the command-line interface.

## Files

- `config.yaml` - Basic configuration with OpenAI model
- `simple-dataset.jsonl` - Sample test cases
- `run.sh` - Quick start script

## Prerequisites

```bash
export OPENAI_API_KEY="your-key-here"
```

## Usage

```bash
# Run with default config
../../gopherevals run -c config.yaml

# Run with verbose output
../../gopherevals run -c config.yaml -v

# Save results to file
../../gopherevals run -c config.yaml -o results.json
```

## Expected Output

```
🚀 Starting evaluation run...
📊 Dataset: simple-dataset.jsonl (3 test cases)
🤖 Model: gpt-3.5-turbo
⚡ Evaluators: JSONValidity, ExactMatch

✅ Test case 1/3: PASSED (Score: 1.00)
✅ Test case 2/3: PASSED (Score: 1.00)  
❌ Test case 3/3: FAILED (Score: 0.50)

📈 Summary:
- Total test cases: 3
- Passed: 2 (66.7%)
- Failed: 1 (33.3%)
- Average score: 0.83
- Total time: 2.3s
```

## Configuration Explained

The `config.yaml` demonstrates basic configuration options:

```yaml
model:
  provider: "openai"
  config:
    model: "gpt-3.5-turbo"
    api_key: "${OPENAI_API_KEY}"

dataset:
  path: "simple-dataset.jsonl"
  format: "jsonl"

evaluators:
  - name: "JSONValidity"
  - name: "ExactMatch"
    config:
      ignore_case: true
      trim_space: true

output:
  console: true
  format: "table"
```

## Next Steps

- Try different models in [`../7-openai-provider/`](../7-openai-provider/)
- Add custom evaluators in [`../5-custom-evaluators/`](../5-custom-evaluators/)
- Use LLM judges in [`../6-llm-as-judge/`](../6-llm-as-judge/)