# Dataset Format Examples

This example demonstrates all supported dataset formats and advanced dataset management features.

## Files

- `jsonl-example.jsonl` - JSON Lines format (recommended)
- `json-example.json` - Standard JSON format
- `csv-example.csv` - CSV format with headers
- `complex-dataset.jsonl` - Advanced features demo
- `main.go` - Programmatic dataset operations

## Supported Formats

### 1. JSONL Format (Recommended)
```jsonl
{"id": "1", "input": "Question here", "expected_output": "Expected answer", "context": {"domain": "tech"}}
{"id": "2", "input": "Another question", "expected_output": "Another answer"}
```

### 2. JSON Format
```json
{
  "name": "test-dataset",
  "test_cases": [
    {
      "id": "1",
      "input": "Question here",
      "expected_output": "Expected answer",
      "context": {"domain": "tech"}
    }
  ]
}
```

### 3. CSV Format
```csv
id,input,expected_output,context_domain
1,"Question here","Expected answer","tech"
2,"Another question","Another answer","general"
```

## Dataset Features

### Basic Structure
- `id`: Unique identifier for each test case
- `input`: The prompt or question for the model
- `expected_output`: Optional expected response
- `context`: Additional metadata (optional)

### Advanced Features
- **Nested context data**: Complex metadata structures
- **Multi-turn conversations**: Sequential inputs/outputs
- **Domain categorization**: Organize tests by topic
- **Difficulty levels**: Grade test complexity
- **Custom evaluation criteria**: Per-test-case evaluation rules

## Usage Examples

### CLI Usage
```bash
# JSONL format
../../gopherevals run -c jsonl-config.yaml

# JSON format  
../../gopherevals run -c json-config.yaml

# CSV format
../../gopherevals run -c csv-config.yaml
```

### Programmatic Usage
```go
// Load different formats
jsonlDataset, _ := dataset.LoadFromJSONL("data.jsonl")
jsonDataset, _ := dataset.LoadFromJSON("data.json")  
csvDataset, _ := dataset.LoadFromCSV("data.csv")

// Create dataset programmatically
dataset := &core.Dataset{
    Name: "custom-dataset",
    TestCases: []core.TestCase{
        {
            ID: "1",
            Input: "Test input",
            ExpectedOutput: "Expected output",
            Context: map[string]interface{}{
                "domain": "technology",
                "difficulty": "medium",
            },
        },
    },
}
```

## Advanced Dataset Patterns

### Multi-turn Conversations
```jsonl
{"id": "1", "input": "Hello", "expected_output": "Hi there!", "context": {"turn": 1, "conversation_id": "conv1"}}
{"id": "2", "input": "How are you?", "expected_output": "I'm doing well, thanks!", "context": {"turn": 2, "conversation_id": "conv1", "previous_context": "greeting"}}
```

### Domain-Specific Context
```jsonl
{"id": "1", "input": "Explain photosynthesis", "expected_output": "Process by which plants convert light to energy", "context": {"domain": "biology", "grade_level": "high_school", "topic": "plant_biology"}}
```

### Evaluation Criteria per Test
```jsonl
{"id": "1", "input": "Write JSON", "expected_output": "{\"valid\": true}", "context": {"evaluators": ["JSONValidity", "ExactMatch"], "custom_threshold": 0.9}}
```

## Best Practices

1. **Use JSONL for large datasets** - Better memory efficiency
2. **Include meaningful IDs** - Helps with tracking and debugging  
3. **Add context metadata** - Enables advanced filtering and analysis
4. **Keep inputs focused** - One concept per test case
5. **Use consistent formatting** - Makes datasets easier to maintain

## Next Steps

- Generate synthetic data in [`../11-synthetic-datasets/`](../11-synthetic-datasets/)
- Analyze datasets in [`../12-dataset-analysis/`](../12-dataset-analysis/)
- Use with experiments in [`../13-experiments/`](../13-experiments/)