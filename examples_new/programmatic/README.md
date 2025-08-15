# Programmatic Usage Example

This example demonstrates how to use GopherEvals as a Go library with the new GopherEval-inspired API. This is the most powerful way to integrate evaluation into your Go applications.

## Features Demonstrated

- **GopherEval-inspired API** - Simple, intuitive testing interface
- **Multiple evaluator types** - Rule-based and LLM-as-judge metrics  
- **Fluent builder patterns** - Clean, readable metric configuration
- **Dataset management** - Loading and iterating over test cases
- **Quick measurement** - Fast single-metric evaluation
- **Error handling** - Proper Go error handling patterns

## Files

- `main.go` - Complete programmatic example
- `go.mod` - Go module configuration
- `test_cases.jsonl` - Sample test dataset

## Usage

```bash
# Initialize Go module and run
go mod tidy
go run main.go
```

## Key Concepts

### 1. GopherEval-style Testing
```go
gophereval.AssertTest(t, testCase,
    gophereval.AnswerRelevancy(0.7, judgeModel),
    gophereval.Faithfulness(0.8, judgeModel),
    gophereval.JSONValidity(),
)
```

### 2. Fluent Builder Patterns
```go
exactMatch := gophereval.ExactMatch().
    IgnoreCase().
    TrimSpace().
    Build()
```

### 3. Dataset Operations
```go
dataset := gophereval.NewDataset("example").
    AddTestCase(testCase1).
    AddTestCase(testCase2)
    
for testCase := range dataset.TestCases() {
    // Process each test case
}
```

## Next Steps

- Modify test cases to match your use case
- Try different evaluator combinations
- Explore custom evaluator creation in `../custom_evaluators/`
- Add LLM providers in `../openai_provider/` examples