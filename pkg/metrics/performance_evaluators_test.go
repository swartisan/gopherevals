package metrics

import (
	"context"
	"strings"
	"testing"
)

func TestNewPerformanceBenchmarkEvaluator(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(LatencyBenchmark, 500.0, 10.0)

	if evaluator.benchmarkType != LatencyBenchmark {
		t.Errorf("Expected LatencyBenchmark, got %v", evaluator.benchmarkType)
	}

	if evaluator.targetMetric != 500.0 {
		t.Errorf("Expected target metric 500.0, got %f", evaluator.targetMetric)
	}

	if evaluator.tolerancePercent != 10.0 {
		t.Errorf("Expected tolerance percent 10.0, got %f", evaluator.tolerancePercent)
	}

	if !evaluator.trackHistory {
		t.Error("Expected history tracking to be enabled by default")
	}
}

func TestPerformanceBenchmarkEvaluator_LatencyMeasurement(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(LatencyBenchmark, 500.0, 20.0)
	ctx := context.Background()

	// Test with actual latency in context data
	contextData := map[string]interface{}{
		"response_time_ms": 450.0,
	}

	result, err := evaluator.Evaluate(ctx, "test input", "test output", "", contextData)
	if err != nil {
		t.Fatalf("Latency evaluation failed: %v", err)
	}

	// 450ms is within tolerance of 500ms target (±20%), so should get good score
	if result.Score < 0.5 {
		t.Errorf("Expected good score for latency within tolerance, got %f", result.Score)
	}

	// Check metadata
	if latency, ok := result.Metadata["actual_metric"]; !ok {
		t.Error("Expected actual_metric in metadata")
	} else {
		if latencyFloat, ok := latency.(float64); !ok || latencyFloat != 450.0 {
			t.Errorf("Expected actual_metric to be 450.0, got %v", latency)
		}
	}
}

func TestPerformanceBenchmarkEvaluator_ThroughputMeasurement(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(ThroughputBenchmark, 50.0, 15.0) // 50 tokens/sec target
	ctx := context.Background()

	output := "This is a test output with approximately twenty tokens in total for throughput testing"
	contextData := map[string]interface{}{
		"response_time_ms": 1000.0, // 1 second
	}

	result, err := evaluator.Evaluate(ctx, "test", output, "", contextData)
	if err != nil {
		t.Fatalf("Throughput evaluation failed: %v", err)
	}

	// Should calculate tokens per second
	if metadata, ok := result.Metadata["tokens_per_second"]; !ok {
		t.Error("Expected tokens_per_second in metadata")
	} else {
		if throughput, ok := metadata.(float64); !ok || throughput <= 0 {
			t.Errorf("Expected positive throughput value, got %v", throughput)
		}
	}
}

func TestPerformanceBenchmarkEvaluator_CostMeasurement(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(CostBenchmark, 0.01, 25.0) // $0.01 target
	ctx := context.Background()

	// Test with actual cost in context data
	contextData := map[string]interface{}{
		"cost_usd": 0.008,
	}

	result, err := evaluator.Evaluate(ctx, "test", "response", "", contextData)
	if err != nil {
		t.Fatalf("Cost evaluation failed: %v", err)
	}

	// Cost of $0.008 is lower than target $0.01, should get excellent score
	if result.Score < 0.8 {
		t.Errorf("Expected high score for low cost, got %f", result.Score)
	}

	// Check metadata
	if cost, ok := result.Metadata["actual_cost_usd"]; !ok {
		t.Error("Expected actual_cost_usd in metadata")
	} else {
		if costFloat, ok := cost.(float64); !ok || costFloat != 0.008 {
			t.Errorf("Expected cost to be 0.008, got %v", cost)
		}
	}
}

func TestPerformanceBenchmarkEvaluator_TokenCostEstimation(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(CostBenchmark, 0.01, 20.0)
	ctx := context.Background()

	// Test cost estimation from token counts
	contextData := map[string]interface{}{
		"input_tokens":  100,
		"output_tokens": 150,
	}

	result, err := evaluator.Evaluate(ctx, "test input", "test output", "", contextData)
	if err != nil {
		t.Fatalf("Token cost evaluation failed: %v", err)
	}

	// Should estimate cost from tokens
	if metadata, ok := result.Metadata["estimated_cost_usd"]; !ok {
		t.Error("Expected estimated_cost_usd in metadata")
	} else {
		if cost, ok := metadata.(float64); !ok || cost <= 0 {
			t.Errorf("Expected positive estimated cost, got %v", cost)
		}
	}
}

func TestPerformanceBenchmarkEvaluator_QualitySpeedTradeoff(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(QualitySpeedTrade, 0.8, 10.0)
	ctx := context.Background()

	// Good quality output with reasonable speed
	output := "This is a well-structured response that provides comprehensive information about the topic. It demonstrates good language use and covers multiple aspects of the question with appropriate detail and clarity."
	contextData := map[string]interface{}{
		"response_time_ms": 800.0, // Reasonable speed
	}

	result, err := evaluator.Evaluate(ctx, "test", output, "", contextData)
	if err != nil {
		t.Fatalf("Quality-speed tradeoff evaluation failed: %v", err)
	}

	// Should get reasonable tradeoff score
	if result.Score < 0.3 {
		t.Errorf("Expected reasonable tradeoff score, got %f", result.Score)
	}

	// Check metadata components
	requiredMetadata := []string{"quality_score", "speed_score", "tradeoff_score"}
	for _, key := range requiredMetadata {
		if _, ok := result.Metadata[key]; !ok {
			t.Errorf("Expected %s in metadata", key)
		}
	}
}

func TestPerformanceBenchmarkEvaluator_TokenEfficiency(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(TokenEfficiency, 4.0, 15.0) // 4 chars/token target
	ctx := context.Background()

	// Efficient output (good chars per token ratio)
	output := "This is an efficient response with good information density"

	result, err := evaluator.Evaluate(ctx, "test", output, "", nil)
	if err != nil {
		t.Fatalf("Token efficiency evaluation failed: %v", err)
	}

	// Check efficiency calculation
	if metadata, ok := result.Metadata["chars_per_token"]; !ok {
		t.Error("Expected chars_per_token in metadata")
	} else {
		if efficiency, ok := metadata.(float64); !ok || efficiency <= 0 {
			t.Errorf("Expected positive efficiency value, got %v", efficiency)
		}
	}
}

func TestPerformanceBenchmarkEvaluator_MemoryUsage(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(MemoryUsage, 50.0, 30.0) // 50MB target
	ctx := context.Background()

	// Test with actual memory usage
	contextData := map[string]interface{}{
		"memory_usage_mb": 35.0,
	}

	result, err := evaluator.Evaluate(ctx, "test", "response", "", contextData)
	if err != nil {
		t.Fatalf("Memory usage evaluation failed: %v", err)
	}

	// Lower memory usage should get good score
	if result.Score < 0.5 {
		t.Errorf("Expected good score for low memory usage, got %f", result.Score)
	}
}

func TestPerformanceBenchmarkEvaluator_HistoryTracking(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(LatencyBenchmark, 500.0, 10.0)
	ctx := context.Background()

	// Initially should have empty history
	if len(evaluator.GetHistory()) != 0 {
		t.Error("Expected empty history initially")
	}

	// Run several evaluations
	for i := 0; i < 3; i++ {
		contextData := map[string]interface{}{
			"response_time_ms": float64(400 + i*50), // 400, 450, 500
		}

		_, err := evaluator.Evaluate(ctx, "test", "response", "", contextData)
		if err != nil {
			t.Fatalf("Evaluation %d failed: %v", i, err)
		}
	}

	// Should have 3 history records
	history := evaluator.GetHistory()
	if len(history) != 3 {
		t.Errorf("Expected 3 history records, got %d", len(history))
	}

	// Test disabling history tracking
	evaluator.SetTrackHistory(false)
	_, err := evaluator.Evaluate(ctx, "test", "response", "", map[string]interface{}{"response_time_ms": 600.0})
	if err != nil {
		t.Fatalf("Evaluation after disabling history failed: %v", err)
	}

	// History should still be 3 (no new record added)
	if len(evaluator.GetHistory()) != 3 {
		t.Errorf("Expected history to remain at 3 records, got %d", len(evaluator.GetHistory()))
	}

	// Test clearing history
	evaluator.ClearHistory()
	if len(evaluator.GetHistory()) != 0 {
		t.Error("Expected empty history after clearing")
	}
}

func TestPerformanceBenchmarkEvaluator_ScoreCalculation(t *testing.T) {
	testCases := []struct {
		name        string
		benchType   BenchmarkType
		target      float64
		tolerance   float64
		actual      float64
		expectedMin float64 // minimum expected score
		expectedMax float64 // maximum expected score
	}{
		// Latency tests (lower is better)
		{"latency_excellent", LatencyBenchmark, 500.0, 10.0, 400.0, 0.9, 1.0},
		{"latency_good", LatencyBenchmark, 500.0, 10.0, 500.0, 0.5, 1.0},
		{"latency_poor", LatencyBenchmark, 500.0, 10.0, 700.0, 0.0, 0.5},

		// Throughput tests (higher is better)
		{"throughput_excellent", ThroughputBenchmark, 50.0, 20.0, 70.0, 0.9, 1.0},
		{"throughput_good", ThroughputBenchmark, 50.0, 20.0, 50.0, 0.5, 1.0},
		{"throughput_poor", ThroughputBenchmark, 50.0, 20.0, 30.0, 0.0, 0.5},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			evaluator := NewPerformanceBenchmarkEvaluator(tc.benchType, tc.target, tc.tolerance)
			score := evaluator.calculatePerformanceScore(tc.actual)

			if score < tc.expectedMin || score > tc.expectedMax {
				t.Errorf("Score %f not in expected range [%f, %f] for %s",
					score, tc.expectedMin, tc.expectedMax, tc.name)
			}
		})
	}
}

func TestPerformanceBenchmarkEvaluator_Statistics(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(LatencyBenchmark, 500.0, 10.0)
	ctx := context.Background()

	// Add some test data
	testMetrics := []float64{400.0, 450.0, 500.0, 550.0, 600.0}

	for _, metric := range testMetrics {
		contextData := map[string]interface{}{
			"response_time_ms": metric,
		}

		_, err := evaluator.Evaluate(ctx, "test", "response", "", contextData)
		if err != nil {
			t.Fatalf("Evaluation failed: %v", err)
		}
	}

	// Get statistics
	stats := evaluator.GetPerformanceStatistics()

	if stats.Count != 5 {
		t.Errorf("Expected 5 samples, got %d", stats.Count)
	}

	if stats.Minimum != 400.0 {
		t.Errorf("Expected minimum 400.0, got %f", stats.Minimum)
	}

	if stats.Maximum != 600.0 {
		t.Errorf("Expected maximum 600.0, got %f", stats.Maximum)
	}

	expectedAverage := 500.0
	if stats.Average != expectedAverage {
		t.Errorf("Expected average %f, got %f", expectedAverage, stats.Average)
	}

	if stats.Target != 500.0 {
		t.Errorf("Expected target 500.0, got %f", stats.Target)
	}

	if stats.BenchType != LatencyBenchmark {
		t.Errorf("Expected LatencyBenchmark, got %v", stats.BenchType)
	}
}

func TestPerformanceBenchmarkEvaluator_EstimationMethods(t *testing.T) {
	evaluator := NewPerformanceBenchmarkEvaluator(LatencyBenchmark, 500.0, 10.0)

	// Test latency estimation
	latency := evaluator.estimateLatency("short input", "This is a medium length output that should take some time to generate")
	if latency <= 0 {
		t.Error("Expected positive latency estimation")
	}

	// Test token estimation
	tokens := evaluator.estimateTokens("This is a test string with multiple words")
	if tokens <= 0 {
		t.Error("Expected positive token count")
	}

	// Test cost estimation
	cost := evaluator.estimateCost("input", "output")
	if cost <= 0 {
		t.Error("Expected positive cost estimation")
	}

	// Test quality estimation
	quality := evaluator.estimateQuality("This is a well-written response with good structure. It provides clear information and maintains professional tone throughout the explanation.")
	if quality <= 0 || quality > 1 {
		t.Errorf("Expected quality score between 0 and 1, got %f", quality)
	}

	// Test memory estimation
	memory := evaluator.estimateMemoryUsage("input", "output")
	if memory <= 0 {
		t.Error("Expected positive memory estimation")
	}
}

func TestPerformanceStats_String(t *testing.T) {
	stats := PerformanceStats{
		Count:     10,
		Average:   450.5,
		Minimum:   300.0,
		Maximum:   600.0,
		StdDev:    75.5,
		Target:    500.0,
		BenchType: LatencyBenchmark,
	}

	str := stats.String()

	// Should contain key information
	requiredSubstrings := []string{
		"latency", // String representation uses lowercase
		"Avg=450.50",
		"Min=300.00",
		"Max=600.00",
		"Target=500.00",
		"Samples=10",
	}

	for _, substr := range requiredSubstrings {
		if !strings.Contains(str, substr) {
			t.Errorf("Expected stats string to contain '%s', got: %s", substr, str)
		}
	}
}

func BenchmarkPerformanceEvaluators(b *testing.B) {
	evaluators := map[string]*PerformanceBenchmarkEvaluator{
		"Latency":         NewPerformanceBenchmarkEvaluator(LatencyBenchmark, 500.0, 10.0),
		"Throughput":      NewPerformanceBenchmarkEvaluator(ThroughputBenchmark, 50.0, 15.0),
		"Cost":            NewPerformanceBenchmarkEvaluator(CostBenchmark, 0.01, 20.0),
		"QualitySpeed":    NewPerformanceBenchmarkEvaluator(QualitySpeedTrade, 0.8, 10.0),
		"TokenEfficiency": NewPerformanceBenchmarkEvaluator(TokenEfficiency, 4.0, 15.0),
		"MemoryUsage":     NewPerformanceBenchmarkEvaluator(MemoryUsage, 50.0, 25.0),
	}

	ctx := context.Background()
	input := "Test input for benchmarking"
	output := "This is a test output for performance benchmarking with reasonable length and complexity"

	contextData := map[string]interface{}{
		"response_time_ms": 450.0,
		"cost_usd":         0.008,
		"memory_usage_mb":  40.0,
		"input_tokens":     20,
		"output_tokens":    30,
	}

	for name, evaluator := range evaluators {
		b.Run(name, func(b *testing.B) {
			// Disable history tracking for benchmarking
			evaluator.SetTrackHistory(false)

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, err := evaluator.Evaluate(ctx, input, output, "", contextData)
				if err != nil {
					b.Errorf("Benchmark evaluation failed: %v", err)
				}
			}
		})
	}
}
