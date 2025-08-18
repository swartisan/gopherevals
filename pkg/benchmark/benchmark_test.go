package benchmark

import (
	"context"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// MockEvaluator for testing
type MockEvaluator struct {
	name      string
	latency   time.Duration
	errorRate float64
	callCount int64
}

func NewMockEvaluator(name string, latency time.Duration, errorRate float64) *MockEvaluator {
	return &MockEvaluator{
		name:      name,
		latency:   latency,
		errorRate: errorRate,
	}
}

func (m *MockEvaluator) Name() string {
	return m.name
}

func (m *MockEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	callCount := atomic.AddInt64(&m.callCount, 1)

	// Simulate processing time
	if m.latency > 0 {
		time.Sleep(m.latency)
	}

	// Simulate errors based on error rate
	if float64(callCount)*m.errorRate >= 1.0 && callCount%int64(1.0/m.errorRate) == 0 {
		return evaluation.EvaluationResult{}, fmt.Errorf("simulated error")
	}

	// Return a basic result
	return evaluation.EvaluationResult{
		Score:       0.8,
		Passed:      true,
		Explanation: "Mock evaluation result",
		Metadata: map[string]interface{}{
			"test":       true,
			"call_count": callCount,
		},
	}, nil
}

func TestBenchmarkRunner_BenchmarkEvaluator(t *testing.T) {
	config := &Config{
		Iterations:       100,
		WarmupIterations: 10,
		OutputDir:        "./test_benchmark_output",
		ProfileCPU:       false,
		ProfileMemory:    true,
		EnableGCStats:    true,
		EnableAllocStats: true,
		Timeout:          5 * time.Second,
	}

	runner := NewRunner(config)

	// Create test evaluator
	evaluator := NewMockEvaluator("test_evaluator", 1*time.Millisecond, 0.01)

	// Create test cases
	testCases := []TestCase{
		{
			Input:    "What is the capital of France?",
			Output:   "The capital of France is Paris.",
			Context:  "geography",
			Expected: "Paris",
		},
		{
			Input:    "Explain photosynthesis",
			Output:   "Photosynthesis is the process by which plants convert light energy into chemical energy.",
			Context:  "biology",
			Expected: "process converting light to chemical energy",
		},
	}

	// Run benchmark
	result, err := runner.BenchmarkEvaluator(evaluator, testCases)
	if err != nil {
		t.Fatalf("Benchmark failed: %v", err)
	}

	// Validate results
	if result.TotalOperations != 100 {
		t.Errorf("Expected 100 operations, got %d", result.TotalOperations)
	}

	if result.OperationsPerSec <= 0 {
		t.Errorf("Expected positive operations per second, got %f", result.OperationsPerSec)
	}

	if result.SuccessRate < 0.9 {
		t.Errorf("Expected success rate >= 0.9, got %f", result.SuccessRate)
	}

	if result.TestName != "evaluator_test_evaluator" {
		t.Errorf("Expected test name 'evaluator_test_evaluator', got '%s'", result.TestName)
	}

	// Validate memory stats
	if result.MemoryStats.AllocBytes == 0 && result.MemoryStats.TotalAllocBytes == 0 {
		t.Error("Expected non-zero memory statistics")
	}

	t.Logf("Benchmark Results:")
	t.Logf("  Operations/sec: %.2f", result.OperationsPerSec)
	t.Logf("  Success Rate: %.2f%%", result.SuccessRate*100)
	t.Logf("  Memory Allocated: %d bytes", result.MemoryStats.AllocBytes)
	t.Logf("  P50 Latency: %s", result.P50Latency)
	t.Logf("  P95 Latency: %s", result.P95Latency)
	t.Logf("  P99 Latency: %s", result.P99Latency)
}

func TestBenchmarkRunner_ConcurrentEvaluations(t *testing.T) {
	config := &Config{
		Iterations:        50,
		ConcurrencyLevels: []int{1, 2, 4},
		WarmupIterations:  5,
		OutputDir:         "./test_concurrent_output",
		ProfileCPU:        false,
		ProfileMemory:     true,
		Timeout:           10 * time.Second,
	}

	runner := NewRunner(config)

	// Create multiple test evaluators
	evaluators := []evaluation.Evaluator{
		NewMockEvaluator("fast_evaluator", 500*time.Microsecond, 0.005),
		NewMockEvaluator("medium_evaluator", 2*time.Millisecond, 0.01),
		NewMockEvaluator("slow_evaluator", 5*time.Millisecond, 0.02),
	}

	testCases := []TestCase{
		{Input: "Test 1", Output: "Result 1", Context: "ctx1"},
		{Input: "Test 2", Output: "Result 2", Context: "ctx2"},
		{Input: "Test 3", Output: "Result 3", Context: "ctx3"},
	}

	results, err := runner.BenchmarkConcurrentEvaluations(evaluators, testCases)
	if err != nil {
		t.Fatalf("Concurrent benchmark failed: %v", err)
	}

	if len(results) != len(config.ConcurrencyLevels) {
		t.Errorf("Expected %d results, got %d", len(config.ConcurrencyLevels), len(results))
	}

	// Validate that higher concurrency levels show improved throughput
	var lastOpsPerSec float64
	for i, result := range results {
		t.Logf("Concurrency %d: %.2f ops/sec, %.2f%% success rate",
			result.ConcurrencyLevel, result.OperationsPerSec, result.SuccessRate*100)

		if result.ConcurrencyLevel != config.ConcurrencyLevels[i] {
			t.Errorf("Expected concurrency level %d, got %d", config.ConcurrencyLevels[i], result.ConcurrencyLevel)
		}

		if i > 0 && result.OperationsPerSec < lastOpsPerSec*0.8 {
			t.Logf("Warning: Concurrency level %d showed reduced throughput", result.ConcurrencyLevel)
		}

		lastOpsPerSec = result.OperationsPerSec
	}
}

func TestBenchmarkRunner_DatasetScaling(t *testing.T) {
	config := &Config{
		DatasetSizes:     []int{5, 10, 20},
		Iterations:       20,
		WarmupIterations: 2,
		OutputDir:        "./test_scaling_output",
		ProfileCPU:       false,
		ProfileMemory:    true,
		Timeout:          15 * time.Second,
	}

	runner := NewRunner(config)
	evaluator := NewMockEvaluator("scaling_evaluator", 1*time.Millisecond, 0.005)

	baseTestCases := []TestCase{
		{Input: "Base test 1", Output: "Result 1", Context: "ctx1"},
		{Input: "Base test 2", Output: "Result 2", Context: "ctx2"},
		{Input: "Base test 3", Output: "Result 3", Context: "ctx3"},
	}

	results, err := runner.BenchmarkDatasetScaling(evaluator, baseTestCases)
	if err != nil {
		t.Fatalf("Dataset scaling benchmark failed: %v", err)
	}

	if len(results) != len(config.DatasetSizes) {
		t.Errorf("Expected %d results, got %d", len(config.DatasetSizes), len(results))
	}

	// Validate scaling behavior
	for i, result := range results {
		expectedSize := config.DatasetSizes[i]
		if result.DatasetSize != expectedSize {
			t.Errorf("Expected dataset size %d, got %d", expectedSize, result.DatasetSize)
		}

		t.Logf("Dataset size %d: %.2f ops/sec, %d total ops",
			result.DatasetSize, result.OperationsPerSec, result.TotalOperations)
	}
}

func TestBenchmarkRunner_SaveAndLoadResults(t *testing.T) {
	config := &Config{
		Iterations:       10,
		WarmupIterations: 2,
		OutputDir:        "./test_save_output",
		ProfileCPU:       false,
		ProfileMemory:    false,
		Timeout:          5 * time.Second,
	}

	runner := NewRunner(config)
	evaluator := NewMockEvaluator("save_test_evaluator", 500*time.Microsecond, 0.0)

	testCases := []TestCase{
		{Input: "Save test", Output: "Save result", Context: "save_ctx"},
	}

	// Run benchmark
	_, err := runner.BenchmarkEvaluator(evaluator, testCases)
	if err != nil {
		t.Fatalf("Benchmark failed: %v", err)
	}

	// Save results
	if err := runner.SaveResults(); err != nil {
		t.Fatalf("Failed to save results: %v", err)
	}

	// Verify results were saved
	results := runner.GetResults()
	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}

	// Generate report
	report := runner.GenerateReport()
	if len(report) == 0 {
		t.Error("Expected non-empty report")
	}

	t.Logf("Generated report length: %d characters", len(report))

	// Clear results
	runner.ClearResults()
	clearedResults := runner.GetResults()
	if len(clearedResults) != 0 {
		t.Errorf("Expected 0 results after clear, got %d", len(clearedResults))
	}
}

func TestBenchmarkRunner_MemoryUsage(t *testing.T) {
	config := &Config{
		Iterations:       100,
		WarmupIterations: 10,
		OutputDir:        "./test_memory_output",
		ProfileCPU:       false,
		ProfileMemory:    true,
		EnableGCStats:    true,
		EnableAllocStats: true,
		Timeout:          10 * time.Second,
	}

	runner := NewRunner(config)

	// Create evaluator that allocates memory
	evaluator := &MemoryIntensiveEvaluator{
		name:      "memory_test",
		allocSize: 1024, // 1KB per evaluation
	}

	testCases := []TestCase{
		{Input: "Memory test", Output: "Memory result", Context: "memory_ctx"},
	}

	result, err := runner.BenchmarkEvaluator(evaluator, testCases)
	if err != nil {
		t.Fatalf("Memory benchmark failed: %v", err)
	}

	// Validate memory tracking
	if result.MemoryStats.TotalAllocBytes == 0 {
		t.Error("Expected non-zero total allocated bytes")
	}

	if result.MemoryStats.NumGC == 0 {
		t.Log("No GC cycles detected during benchmark")
	}

	memUsedMB := float64(result.MemoryStats.AllocBytes) / 1024 / 1024
	t.Logf("Memory used: %.2f MB", memUsedMB)
	t.Logf("Total allocated: %d bytes", result.MemoryStats.TotalAllocBytes)
	t.Logf("GC cycles: %d", result.MemoryStats.NumGC)
}

// MemoryIntensiveEvaluator for testing memory allocation patterns
type MemoryIntensiveEvaluator struct {
	name      string
	allocSize int
}

func (m *MemoryIntensiveEvaluator) Name() string {
	return m.name
}

func (m *MemoryIntensiveEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Allocate memory to test memory tracking
	data := make([]byte, m.allocSize)
	for i := range data {
		data[i] = byte(i % 256)
	}

	// Create some temporary strings to trigger allocations
	temp := fmt.Sprintf("Processing: %s -> %s (expected: %s, data: %d bytes)",
		input, output, expected, len(data))

	return evaluation.EvaluationResult{
		Score:       0.85,
		Passed:      true,
		Explanation: "Memory intensive evaluation",
		Metadata: map[string]interface{}{
			"allocated_bytes": len(data),
			"temp_string_len": len(temp),
		},
	}, nil
}

// Benchmark functions for go test -bench

func BenchmarkEvaluatorPerformance(b *testing.B) {
	evaluator := NewMockEvaluator("bench_evaluator", 100*time.Microsecond, 0.0)
	testCase := TestCase{
		Input:   "Benchmark input",
		Output:  "Benchmark output",
		Context: "benchmark_context",
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		ctx := context.Background()
		_, err := evaluator.Evaluate(ctx, testCase.Input, testCase.Output, testCase.Expected, map[string]interface{}{"context": testCase.Context})
		if err != nil {
			b.Fatalf("Evaluation failed: %v", err)
		}
	}
}

func BenchmarkConcurrentEvaluations(b *testing.B) {
	evaluators := []evaluation.Evaluator{
		NewMockEvaluator("bench1", 50*time.Microsecond, 0.0),
		NewMockEvaluator("bench2", 75*time.Microsecond, 0.0),
		NewMockEvaluator("bench3", 100*time.Microsecond, 0.0),
	}

	testCase := TestCase{
		Input:   "Concurrent benchmark input",
		Output:  "Concurrent benchmark output",
		Context: "concurrent_context",
	}

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			for _, evaluator := range evaluators {
				ctx := context.Background()
				_, err := evaluator.Evaluate(ctx, testCase.Input, testCase.Output, testCase.Expected, map[string]interface{}{"context": testCase.Context})
				if err != nil {
					b.Fatalf("Concurrent evaluation failed: %v", err)
				}
			}
		}
	})
}

func BenchmarkMemoryAllocation(b *testing.B) {
	evaluator := &MemoryIntensiveEvaluator{
		name:      "memory_bench",
		allocSize: 512,
	}

	testCase := TestCase{
		Input:   "Memory benchmark input",
		Output:  "Memory benchmark output",
		Context: "memory_context",
	}

	b.ResetTimer()

	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	for i := 0; i < b.N; i++ {
		ctx := context.Background()
		_, err := evaluator.Evaluate(ctx, testCase.Input, testCase.Output, testCase.Expected, map[string]interface{}{"context": testCase.Context})
		if err != nil {
			b.Fatalf("Memory benchmark failed: %v", err)
		}
	}

	runtime.ReadMemStats(&memAfter)

	allocPerOp := float64(memAfter.TotalAlloc-memBefore.TotalAlloc) / float64(b.N)
	b.ReportMetric(allocPerOp, "bytes/op")
}

func BenchmarkRealEvaluators(b *testing.B) {
	// Test with real evaluators if available
	jsonEvaluator := NewMockEvaluator("json_validity", 10*time.Millisecond, 0.05)
	execTimeEvaluator := NewMockEvaluator("execution_time", 50*time.Millisecond, 0.02)

	testCases := []struct {
		name      string
		evaluator evaluation.Evaluator
		input     string
		output    string
		context   string
	}{
		{
			name:      "JSONValidity",
			evaluator: jsonEvaluator,
			input:     "Return JSON",
			output:    `{"valid": true, "message": "success"}`,
			context:   "",
		},
		{
			name:      "ExecutionTime",
			evaluator: execTimeEvaluator,
			input:     "Measure time",
			output:    "Task completed",
			context:   "",
		},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				ctx := context.Background()
				_, err := tc.evaluator.Evaluate(ctx, tc.input, tc.output, "", map[string]interface{}{"context": tc.context})
				if err != nil {
					b.Fatalf("Real evaluator %s failed: %v", tc.name, err)
				}
			}
		})
	}
}
