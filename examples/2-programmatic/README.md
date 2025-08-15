# Programmatic API Usage

This example shows how to use GopherEvals as a Go library in your applications.

## Files

- `main.go` - Complete programmatic example
- `test-cases.jsonl` - Sample test data
- `go.mod` - Module dependencies

## Key Features Demonstrated

- Direct API usage without CLI
- Custom model configuration
- Multiple evaluator types
- Result analysis and export
- Error handling patterns
- Concurrent evaluation

## Running the Example

```bash
# Initialize module (if needed)
go mod init programmatic-example

# Install dependencies
go mod tidy

# Run the example
go run main.go
```

## Code Highlights

### Basic Setup
```go
// Load dataset
dataset, err := dataset.LoadFromJSONL("test-cases.jsonl")
if err != nil {
    log.Fatal(err)
}

// Create model client  
model := openai.NewClient("gpt-3.5-turbo", os.Getenv("OPENAI_API_KEY"))

// Setup evaluators
evaluators := []core.Evaluator{
    evaluators.NewJSONValidityEvaluator(),
    evaluators.NewLengthEvaluator(10, 500),
}
```

### Running Evaluation
```go
runner := evaluate.NewRunner()
results, err := runner.Run(context.Background(), dataset, model, evaluators)
if err != nil {
    log.Fatal(err)
}

// Access results
fmt.Printf("Pass rate: %.2f%%\n", float64(results.Summary.PassedTestCases)/float64(results.Summary.TotalTestCases)*100)
```

### Custom Analysis
```go
// Find failed test cases
for _, result := range results.Results {
    for evaluatorName, evalResult := range result.EvaluatorScores {
        if !evalResult.Passed {
            fmt.Printf("❌ Test %s failed %s: %s\n", 
                result.TestCaseID, evaluatorName, evalResult.Explanation)
        }
    }
}
```

## Advanced Patterns

The example demonstrates several advanced patterns:

1. **Custom Model Wrapper**
2. **Streaming Results Processing**  
3. **Concurrent Evaluation**
4. **Result Filtering and Analysis**
5. **Export to Multiple Formats**

## Integration Examples

### With HTTP Server
```go
func evaluateHandler(w http.ResponseWriter, r *http.Request) {
    // Parse request, run evaluation, return results
}
```

### With Background Jobs
```go
func scheduleEvaluation(dataset string, modelConfig ModelConfig) {
    // Queue evaluation job for async processing
}
```

### With Database Storage
```go
func saveResults(results *core.EvaluationRun) error {
    // Store results in your database
}
```

## Next Steps

- Explore custom evaluators in [`../5-custom-evaluators/`](../5-custom-evaluators/)
- See experiment tracking in [`../13-experiments/`](../13-experiments/)
- Learn about tracing in [`../16-tracing/`](../16-tracing/)