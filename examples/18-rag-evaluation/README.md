# RAG System Evaluation Examples

This example demonstrates comprehensive evaluation of Retrieval-Augmented Generation (RAG) systems using specialized metrics.

## Files

- `basic-rag.go` - Basic RAG evaluation pipeline
- `context-evaluation.go` - Context quality assessment
- `retrieval-metrics.go` - Retrieval effectiveness metrics
- `end-to-end-rag.go` - Complete RAG system evaluation

## RAG-Specific Evaluators

### Context Quality Metrics
- **Context Precision**: Relevance of retrieved chunks
- **Context Recall**: Coverage of relevant information
- **Context Utilization**: How well context is used in generation
- **Groundedness**: Factual consistency with retrieved context

### Retrieval Metrics  
- **Retrieval Relevancy**: Quality of document retrieval
- **Semantic Similarity**: Embedding-based relevance scoring
- **Coverage**: Completeness of information retrieval
- **Ranking Quality**: Order of retrieved documents

### Generation Quality
- **Faithfulness**: Consistency with source material
- **Answer Relevancy**: Relevance to original question
- **Completeness**: Coverage of question aspects
- **Hallucination Detection**: Identification of unfounded claims

## RAG Dataset Format

### Basic RAG Test Case
```jsonl
{
  "id": "rag_1",
  "input": "What is the capital of France?",
  "expected_output": "Paris is the capital of France.",
  "context": {
    "retrieved_documents": [
      "France is a country in Western Europe. Its capital and largest city is Paris.",
      "Paris, the City of Light, serves as France's political and cultural center."
    ],
    "ground_truth_context": ["France is a country in Western Europe. Its capital and largest city is Paris."],
    "question_type": "factual",
    "difficulty": "easy"
  }
}
```

### Advanced RAG Context
```jsonl
{
  "id": "rag_complex_1", 
  "input": "How does photosynthesis impact climate change?",
  "expected_output": "Photosynthesis helps mitigate climate change by absorbing CO2...",
  "context": {
    "retrieved_documents": [
      "Photosynthesis is the process by which plants convert CO2 and sunlight into energy.",
      "Climate change is driven by increased greenhouse gas concentrations.",
      "Trees and plants act as carbon sinks through photosynthetic processes."
    ],
    "ground_truth_context": [
      "Trees and plants act as carbon sinks through photosynthetic processes."
    ],
    "relevant_chunks": [0, 2],
    "irrelevant_chunks": [1],
    "question_type": "analytical",
    "domain": "environmental_science"
  }
}
```

## RAG Evaluation Pipeline

### 1. Context-Aware Evaluation
```go
func EvaluateRAGWithContext() {
    // Load RAG dataset with context
    dataset, _ := dataset.LoadFromJSONL("rag-dataset.jsonl")
    
    // RAG-specific evaluators
    evaluators := []core.Evaluator{
        evaluators.NewContextPrecisionEvaluator(judgeModel),
        evaluators.NewContextRecallEvaluator(judgeModel),
        evaluators.NewGroundednessEvaluator(judgeModel),
        evaluators.NewRetrievalRelevancyEvaluator(embedModel),
        evaluators.NewSemanticSimilarityEvaluator(embedModel),
    }
    
    // Enhanced runner with context support
    runner := evaluate.NewRAGRunner()
    results, _ := runner.Run(ctx, dataset, ragModel, evaluators)
    
    // RAG-specific analysis
    analyzeRAGResults(results)
}
```

### 2. Retrieval Quality Assessment
```go
func EvaluateRetrievalQuality() {
    evaluators := []core.Evaluator{
        evaluators.NewRetrievalRelevancyEvaluator(embedModel),
        evaluators.NewContextUtilizationEvaluator(judgeModel),
        NewRankingQualityEvaluator(), // Custom evaluator
    }
    
    for _, testCase := range dataset.TestCases {
        retrievedDocs := testCase.Context["retrieved_documents"].([]string)
        groundTruth := testCase.Context["ground_truth_context"].([]string)
        
        // Evaluate retrieval quality
        for _, evaluator := range evaluators {
            result, _ := evaluator.Evaluate(ctx, testCase.Input, 
                strings.Join(retrievedDocs, "\n"), 
                strings.Join(groundTruth, "\n"),
                testCase.Context)
            
            fmt.Printf("%s: %.3f - %s\n", 
                evaluator.Name(), result.Score, result.Explanation)
        }
    }
}
```

### 3. End-to-End RAG System
```go
type RAGSystem struct {
    retriever VectorRetriever
    generator core.Model
    reranker  Reranker
}

func (r *RAGSystem) GenerateWithRetrieval(ctx context.Context, query string) (RAGResponse, error) {
    // 1. Retrieve relevant documents
    docs, err := r.retriever.Retrieve(query, 10)
    if err != nil {
        return RAGResponse{}, err
    }
    
    // 2. Re-rank for relevance
    rankedDocs := r.reranker.Rerank(query, docs)
    
    // 3. Generate with context
    context := strings.Join(rankedDocs[:5], "\n")
    prompt := fmt.Sprintf("Context: %s\n\nQuestion: %s\n\nAnswer:", context, query)
    
    response, err := r.generator.Generate(ctx, prompt)
    if err != nil {
        return RAGResponse{}, err
    }
    
    return RAGResponse{
        Answer: response,
        Context: rankedDocs[:5],
        RetrievalScore: calculateRetrievalScore(docs),
    }, nil
}

func EvaluateEndToEndRAG() {
    ragSystem := &RAGSystem{
        retriever: NewChromaRetriever("collection"),
        generator: openai.NewClient("gpt-4", apiKey),
        reranker:  NewCohereReranker(),
    }
    
    // Evaluate complete pipeline
    evaluators := []core.Evaluator{
        evaluators.NewFaithfulnessEvaluator(judgeModel),
        evaluators.NewAnswerRelevancyEvaluator(judgeModel),
        evaluators.NewContextPrecisionEvaluator(judgeModel),
        evaluators.NewGroundednessEvaluator(judgeModel),
    }
    
    for _, testCase := range dataset.TestCases {
        ragResponse, _ := ragSystem.GenerateWithRetrieval(ctx, testCase.Input)
        
        // Evaluate with full context
        contextData := map[string]interface{}{
            "retrieved_documents": ragResponse.Context,
            "retrieval_score": ragResponse.RetrievalScore,
            "ground_truth": testCase.Context["ground_truth_context"],
        }
        
        for _, evaluator := range evaluators {
            result, _ := evaluator.Evaluate(ctx, testCase.Input, 
                ragResponse.Answer, testCase.ExpectedOutput, contextData)
            
            fmt.Printf("%s: %.3f\n", evaluator.Name(), result.Score)
        }
    }
}
```

## Custom RAG Evaluators

### Hallucination Detection
```go
type HallucinationDetector struct {
    evaluators.BaseEvaluator
    judgeModel core.Model
}

func (h *HallucinationDetector) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (core.EvaluationResult, error) {
    retrievedDocs := contextData["retrieved_documents"].([]string)
    context := strings.Join(retrievedDocs, "\n")
    
    prompt := fmt.Sprintf(`
    Context: %s
    
    Response: %s
    
    Does the response contain any information not supported by the context? 
    Rate from 0 (heavy hallucination) to 1 (fully grounded).
    Respond with just a score and brief explanation.
    `, context, output)
    
    judgeResponse, err := h.judgeModel.Generate(ctx, prompt)
    if err != nil {
        return core.EvaluationResult{}, err
    }
    
    score, explanation := parseJudgeResponse(judgeResponse)
    
    return core.EvaluationResult{
        Score: score,
        Passed: score >= 0.8,
        Explanation: explanation,
        Metadata: map[string]interface{}{
            "hallucination_risk": 1.0 - score,
        },
    }, nil
}
```

### Context Coverage Evaluator
```go
type ContextCoverageEvaluator struct {
    evaluators.BaseEvaluator
    embedModel EmbeddingModel
}

func (c *ContextCoverageEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (core.EvaluationResult, error) {
    retrievedDocs := contextData["retrieved_documents"].([]string)
    
    // Calculate semantic coverage of question by retrieved documents
    questionEmbedding := c.embedModel.Embed(input)
    
    var maxSimilarity float64
    for _, doc := range retrievedDocs {
        docEmbedding := c.embedModel.Embed(doc)
        similarity := cosineSimilarity(questionEmbedding, docEmbedding)
        if similarity > maxSimilarity {
            maxSimilarity = similarity
        }
    }
    
    passed := maxSimilarity >= 0.7
    explanation := fmt.Sprintf("Maximum semantic similarity: %.3f", maxSimilarity)
    
    return core.EvaluationResult{
        Score: maxSimilarity,
        Passed: passed,
        Explanation: explanation,
        Metadata: map[string]interface{}{
            "max_similarity": maxSimilarity,
            "coverage_threshold": 0.7,
        },
    }, nil
}
```

## RAG Benchmarking

### Performance Metrics
```go
type RAGBenchmark struct {
    latencyP95 time.Duration
    retrievalAccuracy float64
    generationQuality float64
    contextUtilization float64
    costPerQuery float64
}

func BenchmarkRAGSystem(ragSystem *RAGSystem, dataset *core.Dataset) RAGBenchmark {
    var latencies []time.Duration
    var retrievalScores []float64
    var generationScores []float64
    
    for _, testCase := range dataset.TestCases {
        start := time.Now()
        response, _ := ragSystem.GenerateWithRetrieval(ctx, testCase.Input)
        latency := time.Since(start)
        
        latencies = append(latencies, latency)
        retrievalScores = append(retrievalScores, response.RetrievalScore)
        
        // Evaluate generation quality
        genScore := evaluateGenerationQuality(testCase, response.Answer)
        generationScores = append(generationScores, genScore)
    }
    
    return RAGBenchmark{
        latencyP95: percentile(latencies, 95),
        retrievalAccuracy: average(retrievalScores),
        generationQuality: average(generationScores),
        contextUtilization: calculateContextUtilization(),
        costPerQuery: calculateAverageCost(),
    }
}
```

## Common RAG Challenges

### 1. Context Window Limitations
```go
// Handle large contexts with chunking
func ChunkContext(context string, maxTokens int) []string {
    // Split context into manageable chunks
    return splitIntoChunks(context, maxTokens)
}
```

### 2. Retrieval Quality Issues
```go
// Evaluate retrieval effectiveness
func EvaluateRetrievalEffectiveness(retrieved, groundTruth []string) float64 {
    // Calculate precision, recall, F1 for retrieved documents
    precision := calculatePrecision(retrieved, groundTruth)
    recall := calculateRecall(retrieved, groundTruth)
    return 2 * precision * recall / (precision + recall) // F1 score
}
```

### 3. Generation Hallucinations
```go
// Multi-step verification
func VerifyGeneratedResponse(response, context string) bool {
    // 1. Fact verification against context
    // 2. Citation tracking
    // 3. Confidence scoring
    return verifyFactsAgainstContext(response, context)
}
```

## Best Practices

1. **Comprehensive Context**: Include retrieved documents in test data
2. **Ground Truth**: Maintain high-quality reference contexts
3. **Multi-Modal Evaluation**: Assess retrieval AND generation quality
4. **Semantic Similarity**: Use embedding models for relevance scoring
5. **Hallucination Testing**: Actively test for unfounded claims
6. **Performance Monitoring**: Track latency and cost metrics

## Next Steps

- Agent evaluation in [`../19-agent-evaluation/`](../19-agent-evaluation/)
- Code evaluation in [`../20-code-evaluation/`](../20-code-evaluation/)
- Custom domain evaluation patterns