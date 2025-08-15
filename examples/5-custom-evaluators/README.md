# Custom Evaluators

This example demonstrates how to create custom evaluation metrics tailored to your specific use cases.

## Files

- `main.go` - Custom evaluator implementations
- `business_logic_evaluator.go` - Domain-specific evaluator
- `config.yaml` - Configuration using custom evaluators
- `test-data.jsonl` - Sample data for testing

## Custom Evaluator Types

### 1. Simple Rule-Based Evaluator
```go
type WordCountEvaluator struct {
    evaluators.BaseEvaluator
    minWords int
    maxWords int
}
```

### 2. Business Logic Evaluator
```go
type EmailValidationEvaluator struct {
    evaluators.BaseEvaluator
}
```

### 3. Statistical Evaluator
```go
type SentimentScoreEvaluator struct {
    evaluators.BaseEvaluator
    targetSentiment string
}
```

### 4. Multi-Criteria Evaluator
```go
type ComprehensiveQualityEvaluator struct {
    evaluators.BaseEvaluator
    criteria []QualityCriterion
}
```

## Key Concepts

### Evaluator Interface
All custom evaluators must implement:
```go
type Evaluator interface {
    Name() string
    Evaluate(ctx context.Context, input, output, expected string, context map[string]interface{}) (EvaluationResult, error)
}
```

### Evaluation Result
Return structured results:
```go
type EvaluationResult struct {
    Score       float64                // 0.0 to 1.0
    Passed      bool                   // Pass/fail determination
    Explanation string                 // Human-readable explanation
    Metadata    map[string]interface{} // Additional data
}
```

## Running the Examples

```bash
# Run custom evaluator example
go run main.go business_logic_evaluator.go

# Use with CLI
../../gopherevals run -c config.yaml
```

## Advanced Patterns

### 1. Stateful Evaluators
Evaluators that maintain state across test cases:
```go
type StatefulEvaluator struct {
    evaluators.BaseEvaluator
    previousResults []float64
    threshold       float64
}
```

### 2. Composite Evaluators  
Combine multiple evaluators:
```go
type CompositeEvaluator struct {
    evaluators.BaseEvaluator
    subEvaluators []core.Evaluator
    weights       []float64
}
```

### 3. Async Evaluators
Evaluators that make external API calls:
```go
type APIValidationEvaluator struct {
    evaluators.BaseEvaluator
    client *http.Client
    endpoint string
}
```

## Best Practices

1. **Error Handling**: Always handle errors gracefully
2. **Performance**: Cache expensive computations
3. **Configurability**: Accept configuration parameters
4. **Documentation**: Document scoring criteria clearly
5. **Testing**: Include unit tests for custom evaluators

## Integration Examples

### With CLI Configuration
```yaml
evaluators:
  - name: "WordCount"
    config:
      min_words: 10
      max_words: 100
  - name: "EmailValidation"
  - name: "BusinessLogic"
    config:
      strict_mode: true
```

### With Programmatic API
```go
evaluators := []core.Evaluator{
    NewWordCountEvaluator(10, 100),
    NewEmailValidationEvaluator(),
    NewBusinessLogicEvaluator(true),
}
```

## Testing Custom Evaluators

```go
func TestWordCountEvaluator(t *testing.T) {
    evaluator := NewWordCountEvaluator(5, 10)
    result, err := evaluator.Evaluate(ctx, input, output, expected, context)
    
    assert.NoError(t, err)
    assert.True(t, result.Passed)
    assert.Equal(t, 1.0, result.Score)
}
```

## Next Steps

- See LLM-as-judge evaluators in [`../6-llm-as-judge/`](../6-llm-as-judge/)
- Learn about RAG evaluation in [`../18-rag-evaluation/`](../18-rag-evaluation/)
- Explore domain evaluators in [`../20-code-evaluation/`](../20-code-evaluation/)