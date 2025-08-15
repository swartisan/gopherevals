# RAG Evaluation Example

This example demonstrates comprehensive evaluation of Retrieval-Augmented Generation (RAG) systems using specialized metrics designed for context-aware AI applications.

## Features Demonstrated

- **Context precision and recall** - Evaluating retrieval quality
- **Groundedness verification** - Ensuring responses are based on context
- **Answer relevancy** - Measuring response appropriateness  
- **RAGAS comprehensive evaluation** - Industry-standard RAG metrics
- **Semantic similarity** - Context-aware similarity measurement
- **Context utilization** - How well context is used in responses

## Files

- `main.go` - Complete RAG evaluation example
- `go.mod` - Go module configuration
- `rag_dataset.jsonl` - Sample RAG test cases with context
- `config.yaml` - RAG-specific configuration

## Usage

```bash
# Run programmatically
go mod tidy
go run main.go

# Or run via CLI  
../../gopherevals run -c config.yaml
```

## RAG Evaluation Metrics

### 1. Context Precision
Measures how well the retrieved context matches the query:
```go
precision := gophereval.NewContextualPrecision(0.7, judgeModel)
```

### 2. Context Recall  
Evaluates if all necessary context was retrieved:
```go
recall := gophereval.NewContextualRecall(0.8, judgeModel)
```

### 3. Groundedness
Verifies responses are based on provided context:
```go
groundedness := gophereval.NewGroundedness(judgeModel).
    ClaimLevel().
    StrictMode().
    Build()
```

### 4. RAGAS Comprehensive
Complete RAG evaluation pipeline:
```go
ragas := gophereval.NewRAGAS(judgeModel).
    Components(true, true, true, true). // precision, recall, faithfulness, relevancy
    Build()
```

## Test Case Structure

RAG test cases include specialized fields:
```go
testCase := gophereval.LLMTestCase{
    Input:            "What is machine learning?",
    ActualOutput:     "Machine learning is...",
    ExpectedOutput:   "ML is a subset of AI...",
    Context:          []string{"General AI context"},
    RetrievalContext: []string{"ML-specific retrieved docs"},
}
```

## Key Evaluation Patterns

### Context Quality Assessment
```go
// Evaluate retrieval quality
contextMetrics := []gophereval.Metric{
    gophereval.NewContextualPrecision(0.7, judgeModel),
    gophereval.NewContextualRecall(0.8, judgeModel), 
    gophereval.NewContextualRelevancy(0.7, judgeModel),
}
```

### Response Quality Assessment  
```go
// Evaluate generation quality
responseMetrics := []gophereval.Metric{
    gophereval.NewGroundedness(judgeModel).Build(),
    gophereval.AnswerRelevancy(0.8, judgeModel),
    gophereval.Faithfulness(0.9, judgeModel),
}
```

### Comprehensive RAG Pipeline
```go
// All-in-one RAG evaluation
ragsPipeline := gophereval.NewRAGAS(judgeModel).Build()
result, err := ragsPipeline.Evaluate(ctx, testCase)
```

## Best Practices

1. **Use appropriate thresholds** - RAG systems typically need higher thresholds (0.8+)
2. **Test context variations** - Evaluate with different context lengths and quality
3. **Monitor retrieval drift** - Track context precision over time
4. **Validate groundedness** - Ensure responses stay factual to sources
5. **Measure end-to-end** - Test the complete RAG pipeline

## Next Steps

- Adapt test cases to your document corpus
- Tune threshold values for your domain
- Explore context chunking strategies
- Check out `../agent_evaluation/` for multi-step AI evaluation