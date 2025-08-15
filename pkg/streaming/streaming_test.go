package streaming

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/swartisan/gopherevals/pkg/core"
	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// MockEvaluator for testing
type MockEvaluator struct {
	name    string
	score   float64
	latency time.Duration
	failure bool
}

func (m *MockEvaluator) Name() string {
	return m.name
}

func (m *MockEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	if m.latency > 0 {
		time.Sleep(m.latency)
	}

	if m.failure {
		return evaluation.EvaluationResult{}, fmt.Errorf("mock evaluator failure")
	}

	return evaluation.EvaluationResult{
		Score:       m.score,
		Passed:      m.score >= 0.7,
		Explanation: fmt.Sprintf("Mock streaming evaluation from %s", m.name),
		Metadata: map[string]interface{}{
			"evaluator":     m.name,
			"mock":          true,
			"output_length": len(output),
			"streaming":     true,
		},
	}, nil
}

func TestNewStreamingEvaluator(t *testing.T) {
	evaluators := []core.Evaluator{
		&MockEvaluator{name: "test_evaluator_1", score: 0.8},
		&MockEvaluator{name: "test_evaluator_2", score: 0.9},
	}

	config := &StreamingEvaluatorConfig{
		ChunkSize:       100,
		EvaluationDelay: 50 * time.Millisecond,
		BufferSize:      500,
	}

	evaluator := NewStreamingEvaluator(evaluators, config)

	assert.NotNil(t, evaluator)
	assert.Len(t, evaluator.evaluators, 2)
	assert.Equal(t, 100, evaluator.chunkSize)
	assert.Equal(t, 50*time.Millisecond, evaluator.evaluationDelay)
	assert.NotNil(t, evaluator.logger)
}

func TestNewStreamingEvaluator_DefaultConfig(t *testing.T) {
	evaluators := []core.Evaluator{
		&MockEvaluator{name: "default_test", score: 0.85},
	}

	evaluator := NewStreamingEvaluator(evaluators, nil)

	assert.NotNil(t, evaluator)
	assert.Equal(t, 500, evaluator.chunkSize)
	assert.Equal(t, 100*time.Millisecond, evaluator.evaluationDelay)
}

func TestStreamingEvaluator_EvaluateStream(t *testing.T) {
	evaluators := []core.Evaluator{
		&MockEvaluator{name: "stream_evaluator", score: 0.85, latency: 10 * time.Millisecond},
	}

	config := &StreamingEvaluatorConfig{
		ChunkSize:       50,
		EvaluationDelay: 20 * time.Millisecond,
		BufferSize:      200,
	}

	evaluator := NewStreamingEvaluator(evaluators, config)
	ctx := context.Background()

	// Create mock token stream
	tokenStream := make(chan StreamToken, 10)
	go func() {
		defer close(tokenStream)

		tokens := []string{"This", " is", " a", " test", " streaming", " response", " that", " will", " be", " evaluated"}
		for i, token := range tokens {
			tokenStream <- StreamToken{
				Text:      token,
				Timestamp: time.Now(),
				TokenID:   int64(i),
				IsLast:    i == len(tokens)-1,
			}
			time.Sleep(10 * time.Millisecond) // Simulate streaming delay
		}
	}()

	// Run streaming evaluation
	result, err := evaluator.EvaluateStream(ctx, "Test streaming input", "Test context", tokenStream)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.FinalContent)
	assert.Greater(t, len(result.Evaluations), 0)
	assert.Greater(t, result.Duration, time.Duration(0))
	assert.Equal(t, "Test streaming input", result.Input)
	assert.Equal(t, "Test context", result.Context)

	// Check evaluations were performed
	for _, evaluation := range result.Evaluations {
		assert.NotEmpty(t, evaluation.Scores)
		assert.Greater(t, evaluation.CharCount, 0)
	}

	t.Logf("Streaming evaluation completed: %d evaluations, final content length: %d",
		len(result.Evaluations), len(result.FinalContent))
}

func TestStreamingEvaluator_EvaluateStream_WithTimeout(t *testing.T) {
	evaluators := []core.Evaluator{
		&MockEvaluator{name: "timeout_evaluator", score: 0.8, latency: 100 * time.Millisecond},
	}

	evaluator := NewStreamingEvaluator(evaluators, &StreamingEvaluatorConfig{
		ChunkSize:       30,
		EvaluationDelay: 50 * time.Millisecond,
	})

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	// Create slow token stream
	tokenStream := make(chan StreamToken, 5)
	go func() {
		defer close(tokenStream)

		tokens := []string{"Slow", " streaming", " content", " for", " timeout", " test"}
		for i, token := range tokens {
			tokenStream <- StreamToken{
				Text:      token,
				Timestamp: time.Now(),
				TokenID:   int64(i),
				IsLast:    i == len(tokens)-1,
			}
			time.Sleep(100 * time.Millisecond) // Slow streaming
		}
	}()

	result, err := evaluator.EvaluateStream(ctx, "Timeout test", "Test context", tokenStream)

	// Should complete or handle timeout gracefully
	if err == context.DeadlineExceeded {
		t.Log("Test correctly handled timeout")
	} else {
		assert.NoError(t, err)
		assert.NotNil(t, result)
		t.Logf("Timeout test completed with partial results: %d evaluations", len(result.Evaluations))
	}
}

func TestStreamingEvaluator_EvaluateStream_ErrorHandling(t *testing.T) {
	evaluators := []core.Evaluator{
		&MockEvaluator{name: "failing_evaluator", score: 0.8, failure: true},
		&MockEvaluator{name: "working_evaluator", score: 0.9, failure: false},
	}

	evaluator := NewStreamingEvaluator(evaluators, &StreamingEvaluatorConfig{
		ChunkSize:       20,
		EvaluationDelay: 10 * time.Millisecond,
	})

	ctx := context.Background()

	// Create token stream
	tokenStream := make(chan StreamToken, 5)
	go func() {
		defer close(tokenStream)

		tokens := []string{"Error", " handling", " test", " content"}
		for i, token := range tokens {
			tokenStream <- StreamToken{
				Text:      token,
				Timestamp: time.Now(),
				TokenID:   int64(i),
				IsLast:    i == len(tokens)-1,
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()

	result, err := evaluator.EvaluateStream(ctx, "Error test", "Test context", tokenStream)

	// Should handle errors gracefully and still return partial results
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.FinalContent)

	// Should have some evaluations from the working evaluator
	assert.Greater(t, len(result.Evaluations), 0)

	t.Logf("Error handling test completed with %d evaluations", len(result.Evaluations))
}

func TestStreamingEvaluator_Performance(t *testing.T) {
	// Performance test with larger content and multiple evaluators
	evaluators := []core.Evaluator{
		&MockEvaluator{name: "perf_eval_1", score: 0.8},
		&MockEvaluator{name: "perf_eval_2", score: 0.85},
		&MockEvaluator{name: "perf_eval_3", score: 0.9},
	}

	evaluator := NewStreamingEvaluator(evaluators, &StreamingEvaluatorConfig{
		ChunkSize:       100,
		EvaluationDelay: 5 * time.Millisecond,
	})

	ctx := context.Background()

	// Generate large token stream
	tokenStream := make(chan StreamToken, 100)
	go func() {
		defer close(tokenStream)

		baseTokens := []string{"This", " is", " a", " performance", " test", " for", " streaming", " evaluation", "."}

		tokenID := int64(0)
		for round := 0; round < 10; round++ { // Repeat for larger content
			for i, token := range baseTokens {
				tokenStream <- StreamToken{
					Text:      token,
					Timestamp: time.Now(),
					TokenID:   tokenID,
					IsLast:    round == 9 && i == len(baseTokens)-1,
				}
				tokenID++
				time.Sleep(2 * time.Millisecond) // Fast streaming
			}
		}
	}()

	startTime := time.Now()
	result, err := evaluator.EvaluateStream(ctx, "Performance test", "Test context", tokenStream)
	elapsed := time.Since(startTime)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.FinalContent)
	assert.Greater(t, len(result.Evaluations), 0)

	// Performance metrics
	totalChars := len(result.FinalContent)
	totalEvaluations := len(result.Evaluations)

	charsPerSecond := float64(totalChars) / elapsed.Seconds()
	evaluationsPerSecond := float64(totalEvaluations) / elapsed.Seconds()

	t.Logf("Performance test results:")
	t.Logf("  Content: %d characters", totalChars)
	t.Logf("  Evaluations: %d", totalEvaluations)
	t.Logf("  Duration: %s", elapsed)
	t.Logf("  Throughput: %.2f chars/sec, %.2f evals/sec", charsPerSecond, evaluationsPerSecond)

	// Verify reasonable performance
	assert.Greater(t, charsPerSecond, 100.0, "Should process at least 100 chars/sec")
	assert.Greater(t, evaluationsPerSecond, 1.0, "Should perform at least 1 evaluation/sec")
}

func TestStreamingEvaluator_Integration(t *testing.T) {
	// Integration test simulating real-world usage
	evaluators := []core.Evaluator{
		&MockEvaluator{name: "quality_evaluator", score: 0.88},
		&MockEvaluator{name: "relevance_evaluator", score: 0.92},
		&MockEvaluator{name: "completeness_evaluator", score: 0.85},
	}

	evaluator := NewStreamingEvaluator(evaluators, &StreamingEvaluatorConfig{
		ChunkSize:       80,
		EvaluationDelay: 30 * time.Millisecond,
		BufferSize:      1000,
	})

	ctx := context.Background()

	// Simulate realistic conversational content streaming
	content := []string{
		"AI", " and", " machine", " learning", " are", " transformative", " technologies",
		" that", " are", " reshaping", " how", " we", " interact", " with", " information",
		" and", " automate", " processes", ".", " Machine", " learning", ",", " a", " subset",
		" of", " artificial", " intelligence", ",", " enables", " systems", " to", " automatically",
		" learn", " and", " improve", " from", " experience", " without", " being", " explicitly",
		" programmed", ".", " This", " capability", " has", " applications", " across", " numerous",
		" domains", " including", " natural", " language", " processing", ",", " computer", " vision",
		",", " and", " predictive", " analytics", ".",
	}

	tokenStream := make(chan StreamToken, len(content))
	go func() {
		defer close(tokenStream)

		for i, token := range content {
			tokenStream <- StreamToken{
				Text:      token,
				Timestamp: time.Now(),
				TokenID:   int64(i),
				IsLast:    i == len(content)-1,
			}
			time.Sleep(25 * time.Millisecond) // Realistic streaming speed
		}
	}()

	result, err := evaluator.EvaluateStream(ctx, "Explain AI and machine learning", "Test context", tokenStream)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.FinalContent)
	assert.Greater(t, len(result.Evaluations), 0)

	// Verify comprehensive evaluation results
	assert.NotEmpty(t, result.FinalScores)
	assert.Greater(t, result.Summary.EvaluationCount, 0)

	// Check that evaluations occurred throughout the stream
	evaluationCount := len(result.Evaluations)
	assert.Greater(t, evaluationCount, 1, "Should have multiple evaluations during streaming")

	t.Logf("Integration test completed successfully:")
	t.Logf("  Streaming evaluations: %d", evaluationCount)
	t.Logf("  Final content length: %d characters", len(result.FinalContent))
	t.Logf("  Evaluators used: %d", len(evaluators))
	t.Logf("  Evaluation count: %d", result.Summary.EvaluationCount)
	t.Logf("  Duration: %s", result.Duration)

	// Verify evaluation metadata
	if len(result.Evaluations) > 0 {
		firstEval := result.Evaluations[0]
		assert.NotEmpty(t, firstEval.Scores)
		assert.Greater(t, firstEval.CharCount, 0)
		assert.NotNil(t, firstEval.Timestamp)
	}
}

// Benchmark tests
func BenchmarkStreamingEvaluator_EvaluateStream(b *testing.B) {
	evaluators := []core.Evaluator{
		&MockEvaluator{name: "bench_evaluator", score: 0.85},
	}

	evaluator := NewStreamingEvaluator(evaluators, &StreamingEvaluatorConfig{
		ChunkSize:       50,
		EvaluationDelay: 1 * time.Millisecond,
	})

	content := []string{"Benchmark", " test", " content", " for", " streaming", " evaluation", "."}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		ctx := context.Background()

		tokenStream := make(chan StreamToken, len(content))
		go func() {
			defer close(tokenStream)

			for j, token := range content {
				tokenStream <- StreamToken{
					Text:      token,
					Timestamp: time.Now(),
					TokenID:   int64(j),
					IsLast:    j == len(content)-1,
				}
			}
		}()

		_, err := evaluator.EvaluateStream(ctx, "Benchmark test", "Test context", tokenStream)
		if err != nil {
			b.Fatalf("Benchmark failed: %v", err)
		}
	}
}

func BenchmarkStreamingEvaluator_ConcurrentEvaluation(b *testing.B) {
	evaluators := []core.Evaluator{
		&MockEvaluator{name: "concurrent_bench_1", score: 0.8},
		&MockEvaluator{name: "concurrent_bench_2", score: 0.85},
		&MockEvaluator{name: "concurrent_bench_3", score: 0.9},
	}

	evaluator := NewStreamingEvaluator(evaluators, &StreamingEvaluatorConfig{
		ChunkSize:       40,
		EvaluationDelay: 1 * time.Millisecond,
	})

	content := []string{"Concurrent", " benchmark", " test", " content", " for", " performance", " testing", "."}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		ctx := context.Background()

		tokenStream := make(chan StreamToken, len(content))
		go func() {
			defer close(tokenStream)

			for j, token := range content {
				tokenStream <- StreamToken{
					Text:      token,
					Timestamp: time.Now(),
					TokenID:   int64(j),
					IsLast:    j == len(content)-1,
				}
			}
		}()

		_, err := evaluator.EvaluateStream(ctx, "Concurrent benchmark", "Test context", tokenStream)
		if err != nil {
			b.Fatalf("Concurrent benchmark failed: %v", err)
		}
	}
}
