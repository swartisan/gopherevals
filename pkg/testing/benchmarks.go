// Package testing provides benchmarking capabilities for LLM evaluations
// integrated with Go's native testing.B benchmark framework.
package testing

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// BenchmarkConfig configures benchmark execution parameters.
type BenchmarkConfig struct {
	WarmupIterations int           `json:"warmup_iterations"` // Number of warmup runs
	MinDuration      time.Duration `json:"min_duration"`      // Minimum benchmark duration
	MaxDuration      time.Duration `json:"max_duration"`      // Maximum benchmark duration
	ReportLatency    bool          `json:"report_latency"`    // Report latency percentiles
	ReportThroughput bool          `json:"report_throughput"` // Report throughput metrics
	ReportCosts      bool          `json:"report_costs"`      // Report token usage costs
}

// DefaultBenchmarkConfig returns sensible defaults for LLM benchmarking.
func DefaultBenchmarkConfig() BenchmarkConfig {
	return BenchmarkConfig{
		WarmupIterations: 3,
		MinDuration:      10 * time.Second,
		MaxDuration:      5 * time.Minute,
		ReportLatency:    true,
		ReportThroughput: true,
		ReportCosts:      true,
	}
}

// BenchmarkMetric runs a single metric against a test case repeatedly for performance measurement.
func BenchmarkMetric(b *testing.B, testCase TestCase, metric Metric, config ...BenchmarkConfig) {
	b.Helper()

	cfg := DefaultBenchmarkConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	// Warmup runs
	ctx := context.Background()
	for i := 0; i < cfg.WarmupIterations; i++ {
		_, _ = metric.Evaluate(ctx, testCase)
	}

	// Reset timer after warmup
	b.ResetTimer()

	// Track metrics (unused but kept for future enhancements)
	_ = time.Duration(0) // totalLatency placeholder
	_ = 0                // evaluationCount placeholder

	b.RunParallel(func(pb *testing.PB) {
		localCount := 0
		localLatency := time.Duration(0)

		for pb.Next() {
			start := time.Now()
			result, err := metric.Evaluate(ctx, testCase)
			duration := time.Since(start)

			if err != nil {
				b.Errorf("Evaluation failed: %v", err)
				continue
			}

			localLatency += duration
			localCount++

			// Store result for final reporting (no concurrent access to result.Score)
			_ = result.Score // Use the score (avoids unused variable warnings)
		}

		// Thread-safe accumulation would require mutex, but for benchmarks
		// we'll just report individual thread metrics
		if cfg.ReportLatency && localCount > 0 {
			avgLatency := float64(localLatency.Nanoseconds()) / float64(localCount)
			b.ReportMetric(avgLatency/1e6, "avg_latency_ms")
		}
	})

	// Calculate and report aggregate metrics
	if cfg.ReportThroughput {
		elapsed := b.Elapsed()
		if elapsed > 0 {
			throughput := float64(b.N) / elapsed.Seconds()
			b.ReportMetric(throughput, "evaluations_per_sec")
		}
	}
}

// BenchmarkDataset runs all test cases in a dataset through a metric for performance measurement.
func BenchmarkDataset(b *testing.B, dataset *Dataset, metric Metric, config ...BenchmarkConfig) {
	b.Helper()

	cfg := DefaultBenchmarkConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	testCases := make([]TestCase, 0, dataset.Len())
	for testCase := range dataset.TestCases() {
		testCases = append(testCases, testCase)
	}

	if len(testCases) == 0 {
		b.Skip("No test cases in dataset")
		return
	}

	// Warmup
	ctx := context.Background()
	for i := 0; i < cfg.WarmupIterations && i < len(testCases); i++ {
		_, _ = metric.Evaluate(ctx, testCases[i])
	}

	b.ResetTimer()

	// Run parallel benchmark
	b.RunParallel(func(pb *testing.PB) {
		localIndex := 0
		for pb.Next() {
			testCase := testCases[localIndex%len(testCases)]
			_, err := metric.Evaluate(ctx, testCase)
			if err != nil {
				b.Errorf("Evaluation failed for test case %d: %v", localIndex, err)
			}
			localIndex++
		}
	})

	// Report dataset-specific metrics
	b.ReportMetric(float64(len(testCases)), "dataset_size")
	if cfg.ReportThroughput {
		elapsed := b.Elapsed()
		if elapsed > 0 {
			throughput := float64(b.N) / elapsed.Seconds()
			b.ReportMetric(throughput, "evaluations_per_sec")
		}
	}
}

// BenchmarkModel measures model performance characteristics.
func BenchmarkModel(b *testing.B, model evaluation.Model, prompts []string, config ...BenchmarkConfig) {
	b.Helper()

	cfg := DefaultBenchmarkConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	if len(prompts) == 0 {
		b.Skip("No prompts provided")
		return
	}

	// Warmup
	ctx := context.Background()
	for i := 0; i < cfg.WarmupIterations && i < len(prompts); i++ {
		_, _ = model.Generate(ctx, prompts[i])
	}

	b.ResetTimer()

	// Track aggregate metrics (unused but kept for future enhancements)
	_ = int64(0)         // totalTokens placeholder
	_ = time.Duration(0) // totalLatency placeholder

	b.RunParallel(func(pb *testing.PB) {
		promptIndex := 0
		localTokens := int64(0)
		localLatency := time.Duration(0)

		for pb.Next() {
			prompt := prompts[promptIndex%len(prompts)]

			start := time.Now()
			response, err := model.Generate(ctx, prompt)
			duration := time.Since(start)

			if err != nil {
				b.Errorf("Model generation failed: %v", err)
				continue
			}

			// Rough token estimation (actual implementation would use tokenizer)
			tokens := int64(len(response) / 4) // Rough estimate: 4 chars per token
			localTokens += tokens
			localLatency += duration
			promptIndex++
		}

		// Report per-thread metrics (approximate)
		if cfg.ReportLatency {
			avgLatency := float64(localLatency.Nanoseconds()) / float64(b.N)
			b.ReportMetric(avgLatency/1e6, "avg_latency_ms")
		}
	})

	// Report model-specific metrics
	b.ReportMetric(float64(len(prompts)), "prompt_variety")
	if cfg.ReportThroughput {
		elapsed := b.Elapsed()
		if elapsed > 0 {
			throughput := float64(b.N) / elapsed.Seconds()
			b.ReportMetric(throughput, "requests_per_sec")
		}
	}
}

// BenchmarkSuite provides a structured way to run multiple related benchmarks.
type BenchmarkSuite struct {
	Name      string
	TestCases []TestCase
	Metrics   []Metric
	Config    BenchmarkConfig
}

// NewBenchmarkSuite creates a new benchmark suite.
func NewBenchmarkSuite(name string) *BenchmarkSuite {
	return &BenchmarkSuite{
		Name:      name,
		TestCases: make([]TestCase, 0),
		Metrics:   make([]Metric, 0),
		Config:    DefaultBenchmarkConfig(),
	}
}

// AddTestCase adds a test case to the benchmark suite.
func (bs *BenchmarkSuite) AddTestCase(testCase TestCase) *BenchmarkSuite {
	bs.TestCases = append(bs.TestCases, testCase)
	return bs
}

// AddMetric adds a metric to be benchmarked.
func (bs *BenchmarkSuite) AddMetric(metric Metric) *BenchmarkSuite {
	bs.Metrics = append(bs.Metrics, metric)
	return bs
}

// SetConfig configures the benchmark parameters.
func (bs *BenchmarkSuite) SetConfig(config BenchmarkConfig) *BenchmarkSuite {
	bs.Config = config
	return bs
}

// RunBenchmarks executes all benchmark combinations in the suite.
func (bs *BenchmarkSuite) RunBenchmarks(b *testing.B) {
	b.Helper()

	if len(bs.TestCases) == 0 {
		b.Skip("No test cases in benchmark suite")
		return
	}

	if len(bs.Metrics) == 0 {
		b.Skip("No metrics in benchmark suite")
		return
	}

	for _, metric := range bs.Metrics {
		metricName := fmt.Sprintf("%s/%s", bs.Name, metric.Name())

		b.Run(metricName, func(b *testing.B) {
			// Benchmark each test case with this metric
			for i, testCase := range bs.TestCases {
				caseName := fmt.Sprintf("case_%d", i)
				if len(testCase.Input) > 20 {
					caseName = fmt.Sprintf("case_%d_%s", i, testCase.Input[:20])
				}

				b.Run(caseName, func(b *testing.B) {
					BenchmarkMetric(b, testCase, metric, bs.Config)
				})
			}

			// Also run aggregate benchmark across all test cases
			b.Run("aggregate", func(b *testing.B) {
				ctx := context.Background()

				// Warmup
				for i := 0; i < bs.Config.WarmupIterations && i < len(bs.TestCases); i++ {
					_, _ = metric.Evaluate(ctx, bs.TestCases[i])
				}

				b.ResetTimer()

				b.RunParallel(func(pb *testing.PB) {
					caseIndex := 0
					for pb.Next() {
						testCase := bs.TestCases[caseIndex%len(bs.TestCases)]
						_, err := metric.Evaluate(ctx, testCase)
						if err != nil {
							b.Errorf("Evaluation failed: %v", err)
						}
						caseIndex++
					}
				})

				b.ReportMetric(float64(len(bs.TestCases)), "test_cases")
			})
		})
	}
}

// ComparativeResult holds results for comparative benchmarking.
type ComparativeResult struct {
	MetricName string        `json:"metric_name"`
	Score      float64       `json:"score"`
	Latency    time.Duration `json:"latency"`
	Throughput float64       `json:"throughput"`
	ErrorRate  float64       `json:"error_rate"`
	Passed     bool          `json:"passed"`
}

// ComparativeBenchmark runs multiple metrics against the same test cases for comparison.
func ComparativeBenchmark(b *testing.B, testCases []TestCase, metrics []Metric) map[string]ComparativeResult {
	b.Helper()

	results := make(map[string]ComparativeResult)

	for _, metric := range metrics {
		b.Run(metric.Name(), func(b *testing.B) {
			var totalScore float64
			var totalLatency time.Duration
			var errorCount int64
			var passCount int64

			ctx := context.Background()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				testCase := testCases[i%len(testCases)]

				start := time.Now()
				result, err := metric.Evaluate(ctx, testCase)
				latency := time.Since(start)

				totalLatency += latency

				if err != nil {
					errorCount++
					continue
				}

				totalScore += result.Score
				if result.Passed {
					passCount++
				}
			}

			// Calculate averages
			avgScore := totalScore / float64(b.N-int(errorCount))
			avgLatency := totalLatency / time.Duration(b.N)
			errorRate := float64(errorCount) / float64(b.N)
			throughput := float64(b.N) / b.Elapsed().Seconds()

			results[metric.Name()] = ComparativeResult{
				MetricName: metric.Name(),
				Score:      avgScore,
				Latency:    avgLatency,
				Throughput: throughput,
				ErrorRate:  errorRate,
				Passed:     passCount > int64(b.N)/2, // Majority passed
			}

			// Report metrics to Go benchmark
			b.ReportMetric(avgScore, "avg_score")
			b.ReportMetric(float64(avgLatency.Nanoseconds())/1e6, "avg_latency_ms")
			b.ReportMetric(throughput, "throughput")
			b.ReportMetric(errorRate*100, "error_rate_pct")
		})
	}

	return results
}
