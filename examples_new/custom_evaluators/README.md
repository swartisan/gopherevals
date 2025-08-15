# Custom Evaluators Example

This example demonstrates how to create custom evaluation metrics that extend the GopherEvals framework with domain-specific logic.

## Features Demonstrated

- **Custom metric implementation** - Creating your own evaluators
- **Business logic evaluation** - Domain-specific validation rules
- **Integration with framework** - Using custom metrics with built-ins
- **Error handling** - Proper error propagation and validation
- **Metadata tracking** - Rich evaluation context and debugging info

## Files

- `main.go` - Complete custom evaluator example
- `business_logic_evaluator.go` - Custom business rule evaluator
- `go.mod` - Go module configuration
- `config.yaml` - Configuration for CLI usage
- `test_data.jsonl` - Sample test cases

## Usage

```bash
# Run programmatically
go mod tidy
go run .

# Or run via CLI
../../gopherevals run -c config.yaml
```

## Custom Evaluator Types

### 1. Business Logic Evaluator
Validates responses against business rules:
- Email format validation
- Phone number format checking
- Business hours validation
- Policy compliance checking

### 2. Domain-Specific Metrics
Examples of specialized evaluators for different domains:
- E-commerce order validation
- Customer service response quality
- Technical documentation accuracy
- API response format validation

## Key Implementation Patterns

### Basic Custom Evaluator
```go
type CustomEvaluator struct {
    gophereval.BaseMetric
    rules []ValidationRule
}

func (e *CustomEvaluator) Evaluate(ctx context.Context, testCase gophereval.LLMTestCase) (gophereval.EvaluationResult, error) {
    // Your custom logic here
    return gophereval.EvaluationResult{
        Score: calculatedScore,
        Passed: score >= e.Threshold(),
        Explanation: "Custom evaluation result",
        Metadata: metadata,
    }, nil
}
```

### Integration with Framework
```go
// Use with other metrics
gophereval.AssertTest(t, testCase,
    gophereval.JSONValidity(),
    NewBusinessLogicEvaluator(rules),
    gophereval.LengthConstraint(10, 500),
)
```

## Next Steps

- Modify the business rules to match your domain
- Create additional custom evaluators for your use case
- Explore composition patterns for complex validation
- Check out `../rag_evaluation/` for specialized RAG metrics