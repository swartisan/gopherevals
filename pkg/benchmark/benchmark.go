package benchmark

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
)

// Runner runs performance benchmarks on evaluation components.
type Runner struct {
	logger      logging.Logger
	results     []Result
	config      *Config
	mu          sync.RWMutex
	profileMode bool
}

// Config configures benchmark execution.
type Config struct {
	Iterations        int           `json:"iterations"`
	ConcurrencyLevels []int         `json:"concurrency_levels"`
	DatasetSizes      []int         `json:"dataset_sizes"`
	WarmupIterations  int           `json:"warmup_iterations"`
	ProfileCPU        bool          `json:"profile_cpu"`
	ProfileMemory     bool          `json:"profile_memory"`
	ProfileMutex      bool          `json:"profile_mutex"`
	ProfileBlock      bool          `json:"profile_block"`
	OutputDir         string        `json:"output_dir"`
	EnableGCStats     bool          `json:"enable_gc_stats"`
	EnableAllocStats  bool          `json:"enable_alloc_stats"`
	Timeout           time.Duration `json:"timeout"`
}

// DefaultConfig returns default benchmark configuration.
func DefaultConfig() *Config {
	return &Config{
		Iterations:        1000,
		ConcurrencyLevels: []int{1, 2, 4, 8, 16},
		DatasetSizes:      []int{10, 100, 1000, 5000},
		WarmupIterations:  100,
		ProfileCPU:        true,
		ProfileMemory:     true,
		ProfileMutex:      false,
		ProfileBlock:      false,
		OutputDir:         "./benchmark_results",
		EnableGCStats:     true,
		EnableAllocStats:  true,
		Timeout:           30 * time.Minute,
	}
}

// Result contains the results of a benchmark run.
type Result struct {
	TestName         string         `json:"test_name"`
	Timestamp        time.Time      `json:"timestamp"`
	Duration         time.Duration  `json:"duration"`
	TotalOperations  int64          `json:"total_operations"`
	OperationsPerSec float64        `json:"operations_per_sec"`
	MemoryStats      MemoryStats    `json:"memory_stats"`
	GCStats          GCStats        `json:"gc_stats"`
	ConcurrencyLevel int            `json:"concurrency_level"`
	DatasetSize      int            `json:"dataset_size"`
	SuccessRate      float64        `json:"success_rate"`
	ErrorCount       int64          `json:"error_count"`
	P50Latency       time.Duration  `json:"p50_latency"`
	P95Latency       time.Duration  `json:"p95_latency"`
	P99Latency       time.Duration  `json:"p99_latency"`
	CPUUsage         float64        `json:"cpu_usage"`
	Metadata         map[string]any `json:"metadata"`
}

// MemoryStats contains memory usage statistics.
type MemoryStats struct {
	AllocBytes      uint64 `json:"alloc_bytes"`
	TotalAllocBytes uint64 `json:"total_alloc_bytes"`
	SysBytes        uint64 `json:"sys_bytes"`
	NumGC           uint32 `json:"num_gc"`
	HeapAlloc       uint64 `json:"heap_alloc"`
	HeapSys         uint64 `json:"heap_sys"`
	HeapIdle        uint64 `json:"heap_idle"`
	HeapInuse       uint64 `json:"heap_inuse"`
	StackInuse      uint64 `json:"stack_inuse"`
	StackSys        uint64 `json:"stack_sys"`
}

// GCStats contains garbage collection statistics.
type GCStats struct {
	NumGC         uint32    `json:"num_gc"`
	PauseTotalNs  uint64    `json:"pause_total_ns"`
	PauseNs       []uint64  `json:"pause_ns"`
	PauseEnd      []uint64  `json:"pause_end"`
	LastGC        time.Time `json:"last_gc"`
	GCCPUFraction float64   `json:"gc_cpu_fraction"`
}

// NewRunner creates a new benchmark runner.
func NewRunner(config *Config) *Runner {
	if config == nil {
		config = DefaultConfig()
	}

	// Ensure output directory exists.
	if err := os.MkdirAll(config.OutputDir, 0o750); err != nil {
		config.OutputDir = "./benchmark_results"
		if err := os.MkdirAll(config.OutputDir, 0o750); err != nil {
			panic(err)
		}
	}

	return &Runner{
		logger:  logging.GetGlobalLogger(),
		results: make([]Result, 0),
		config:  config,
	}
}

// BenchmarkEvaluator benchmarks a single evaluator.
func (br *Runner) BenchmarkEvaluator(evaluator evaluation.Evaluator, testCases []TestCase) (*Result, error) {
	br.logger.WithField("evaluator", evaluator.Name()).Info("Starting evaluator benchmark")

	if br.config.ProfileCPU {
		if err := br.startCPUProfile(evaluator.Name()); err != nil {
			br.logger.WithError(err).Warn("Failed to start CPU profiling")
		} else {
			defer br.stopCPUProfile()
		}
	}

	startTime := time.Now()
	var memBefore, memAfter runtime.MemStats

	// Collect initial stats.
	runtime.ReadMemStats(&memBefore)

	// Warmup.
	br.warmupEvaluator(evaluator, testCases)

	// Main benchmark.
	results := br.runEvaluatorBenchmark(evaluator, testCases)

	// Collect final stats.
	runtime.ReadMemStats(&memAfter)

	duration := time.Since(startTime)

	result := &Result{
		TestName:         fmt.Sprintf("evaluator_%s", evaluator.Name()),
		Timestamp:        startTime,
		Duration:         duration,
		TotalOperations:  int64(len(results)),
		OperationsPerSec: float64(len(results)) / duration.Seconds(),
		MemoryStats:      br.calculateMemoryDiff(memBefore, memAfter),
		ConcurrencyLevel: 1,
		DatasetSize:      len(testCases),
		SuccessRate:      br.calculateSuccessRate(results),
		ErrorCount:       br.countErrors(results),
		Metadata: map[string]any{
			"evaluator_type": evaluator.Name(),
			"test_cases":     len(testCases),
		},
	}

	// GC stats removed due to API changes in newer Go versions.

	result.P50Latency, result.P95Latency, result.P99Latency = br.calculateLatencyPercentiles(results)

	br.mu.Lock()
	br.results = append(br.results, *result)
	br.mu.Unlock()

	br.logger.WithFields(logging.Fields{
		"evaluator":          evaluator.Name(),
		"operations_per_sec": result.OperationsPerSec,
		"success_rate":       result.SuccessRate,
		"memory_used_mb":     float64(result.MemoryStats.AllocBytes) / 1024 / 1024,
	}).Info("Evaluator benchmark completed")

	return result, nil
}

// BenchmarkConcurrentEvaluations benchmarks concurrent evaluation performance.
func (br *Runner) BenchmarkConcurrentEvaluations(evaluators []evaluation.Evaluator, testCases []TestCase) ([]*Result, error) {
	results := make([]*Result, 0)

	for _, concurrency := range br.config.ConcurrencyLevels {
		br.logger.WithField("concurrency", concurrency).Info("Starting concurrent evaluation benchmark")

		result, err := br.runConcurrentBenchmark(evaluators, testCases, concurrency)
		if err != nil {
			br.logger.WithError(err).WithField("concurrency", concurrency).Error("Concurrent benchmark failed")
			continue
		}

		results = append(results, result)
	}

	return results, nil
}

// BenchmarkDatasetScaling benchmarks performance with different dataset sizes.
func (br *Runner) BenchmarkDatasetScaling(evaluator evaluation.Evaluator, baseTestCases []TestCase) ([]*Result, error) {
	results := make([]*Result, 0)

	for _, size := range br.config.DatasetSizes {
		if size > len(baseTestCases) {
			// Generate synthetic test cases if needed.
			testCases := br.generateTestCases(baseTestCases, size)
			result, err := br.BenchmarkEvaluator(evaluator, testCases)
			if err != nil {
				br.logger.WithError(err).WithField("dataset_size", size).Error("Dataset scaling benchmark failed")
				continue
			}
			results = append(results, result)
		} else {
			// Use subset of existing test cases.
			testCases := baseTestCases[:size]
			result, err := br.BenchmarkEvaluator(evaluator, testCases)
			if err != nil {
				br.logger.WithError(err).WithField("dataset_size", size).Error("Dataset scaling benchmark failed")
				continue
			}
			results = append(results, result)
		}
	}

	return results, nil
}

// TestCase represents a test case for benchmarking.
type TestCase struct {
	Input    string `json:"input"`
	Output   string `json:"output"`
	Context  string `json:"context"`
	Expected string `json:"expected"`
}

// EvaluationResult represents the result of a single evaluation.
type EvaluationResult struct {
	Success  bool           `json:"success"`
	Duration time.Duration  `json:"duration"`
	Error    error          `json:"error,omitempty"`
	Score    float64        `json:"score"`
	Metadata map[string]any `json:"metadata"`
}

func (br *Runner) warmupEvaluator(evaluator evaluation.Evaluator, testCases []TestCase) {
	if br.config.WarmupIterations == 0 {
		return
	}

	br.logger.WithField("warmup_iterations", br.config.WarmupIterations).Debug("Running warmup")

	warmupCases := testCases
	if len(testCases) > br.config.WarmupIterations {
		warmupCases = testCases[:br.config.WarmupIterations]
	}

	for i := 0; i < br.config.WarmupIterations && i < len(warmupCases); i++ {
		tc := warmupCases[i%len(testCases)]
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if _, err := evaluator.Evaluate(ctx, tc.Input, tc.Output, tc.Expected, map[string]any{"context": tc.Context}); err != nil {
			// Ignore warmup errors.
			return
		}
		cancel()
	}
}

func (br *Runner) runEvaluatorBenchmark(evaluator evaluation.Evaluator, testCases []TestCase) []EvaluationResult {
	results := make([]EvaluationResult, 0, br.config.Iterations)

	for i := 0; i < br.config.Iterations; i++ {
		tc := testCases[i%len(testCases)]

		startTime := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), br.config.Timeout)

		result, err := evaluator.Evaluate(ctx, tc.Input, tc.Output, tc.Expected, map[string]any{"context": tc.Context})
		duration := time.Since(startTime)
		cancel()

		evalResult := EvaluationResult{
			Success:  err == nil,
			Duration: duration,
			Error:    err,
		}

		if err == nil {
			evalResult.Score = result.Score
			evalResult.Metadata = result.Metadata
		}

		results = append(results, evalResult)
	}

	return results
}

func (br *Runner) runConcurrentBenchmark(evaluators []evaluation.Evaluator, testCases []TestCase, concurrency int) (*Result, error) {
	if br.config.ProfileCPU {
		if err := br.startCPUProfile(fmt.Sprintf("concurrent_%d", concurrency)); err != nil {
			br.logger.WithError(err).Warn("Failed to start CPU profiling")
		} else {
			defer br.stopCPUProfile()
		}
	}

	startTime := time.Now()
	var memBefore, memAfter runtime.MemStats

	runtime.ReadMemStats(&memBefore)

	var wg sync.WaitGroup
	results := make([]EvaluationResult, br.config.Iterations*len(evaluators))
	resultsChan := make(chan EvaluationResult, concurrency*2)
	var resultsMu sync.Mutex
	var collectorWg sync.WaitGroup

	// Start result collector.
	collectorWg.Add(1)
	go func() {
		defer collectorWg.Done()
		index := 0
		for result := range resultsChan {
			resultsMu.Lock()
			if index < len(results) {
				results[index] = result
				index++
			}
			resultsMu.Unlock()
		}
	}()

	// Rate limiter for concurrency.
	semaphore := make(chan struct{}, concurrency)

	// Run concurrent evaluations.
	for i := 0; i < br.config.Iterations; i++ {
		for _, evaluator := range evaluators {
			wg.Add(1)
			go func(eval evaluation.Evaluator, iteration int) {
				defer wg.Done()
				semaphore <- struct{}{}        // Acquire.
				defer func() { <-semaphore }() // Release.

				tc := testCases[iteration%len(testCases)]

				start := time.Now()
				ctx, cancel := context.WithTimeout(context.Background(), br.config.Timeout)

				result, err := eval.Evaluate(ctx, tc.Input, tc.Output, tc.Expected, map[string]any{"context": tc.Context})
				duration := time.Since(start)
				cancel()

				evalResult := EvaluationResult{
					Success:  err == nil,
					Duration: duration,
					Error:    err,
				}

				if err == nil {
					evalResult.Score = result.Score
					evalResult.Metadata = result.Metadata
				}

				select {
				case resultsChan <- evalResult:
				default:
					// Channel full, skip result.
				}
			}(evaluator, i)
		}
	}

	wg.Wait()
	close(resultsChan)
	collectorWg.Wait()

	runtime.ReadMemStats(&memAfter)

	duration := time.Since(startTime)
	totalOps := int64(br.config.Iterations * len(evaluators))

	// Calculate metrics with proper synchronization.
	resultsMu.Lock()
	successRate := br.calculateSuccessRate(results)
	errorCount := br.countErrors(results)
	resultsMu.Unlock()

	result := &Result{
		TestName:         fmt.Sprintf("concurrent_evaluation_c%d", concurrency),
		Timestamp:        startTime,
		Duration:         duration,
		TotalOperations:  totalOps,
		OperationsPerSec: float64(totalOps) / duration.Seconds(),
		MemoryStats:      br.calculateMemoryDiff(memBefore, memAfter),
		ConcurrencyLevel: concurrency,
		DatasetSize:      len(testCases),
		SuccessRate:      successRate,
		ErrorCount:       errorCount,
		Metadata: map[string]any{
			"evaluator_count": len(evaluators),
			"concurrency":     concurrency,
		},
	}

	// GC stats removed due to API changes in newer Go versions.

	// Calculate latency percentiles with proper synchronization.
	resultsMu.Lock()
	result.P50Latency, result.P95Latency, result.P99Latency = br.calculateLatencyPercentiles(results)
	resultsMu.Unlock()

	br.mu.Lock()
	br.results = append(br.results, *result)
	br.mu.Unlock()

	return result, nil
}

func (br *Runner) startCPUProfile(name string) error {
	filename := fmt.Sprintf("%s/cpu_profile_%s_%d.pprof", br.config.OutputDir, name, time.Now().Unix())
	f, err := os.Create(filename)
	if err != nil {
		return err
	}

	if err := pprof.StartCPUProfile(f); err != nil {
		_ = f.Close()
		return err
	}

	br.profileMode = true
	br.logger.WithField("profile_file", filename).Info("CPU profiling started")
	return nil
}

func (br *Runner) stopCPUProfile() {
	if br.profileMode {
		pprof.StopCPUProfile()
		br.profileMode = false
		br.logger.Info("CPU profiling stopped")
	}
}

func (*Runner) generateTestCases(baseTestCases []TestCase, targetSize int) []TestCase {
	if len(baseTestCases) >= targetSize {
		return baseTestCases[:targetSize]
	}

	testCases := make([]TestCase, targetSize)
	copy(testCases, baseTestCases)

	// Duplicate and vary existing test cases.
	for i := len(baseTestCases); i < targetSize; i++ {
		base := baseTestCases[i%len(baseTestCases)]
		testCases[i] = TestCase{
			Input:    fmt.Sprintf("%s (variant %d)", base.Input, i),
			Output:   fmt.Sprintf("%s (variant %d)", base.Output, i),
			Context:  base.Context,
			Expected: base.Expected,
		}
	}

	return testCases
}

func (*Runner) calculateMemoryDiff(_, after runtime.MemStats) MemoryStats {
	return MemoryStats{
		AllocBytes:      after.Alloc,
		TotalAllocBytes: after.TotalAlloc,
		SysBytes:        after.Sys,
		NumGC:           after.NumGC,
		HeapAlloc:       after.HeapAlloc,
		HeapSys:         after.HeapSys,
		HeapIdle:        after.HeapIdle,
		HeapInuse:       after.HeapInuse,
		StackInuse:      after.StackInuse,
		StackSys:        after.StackSys,
	}
}

// CalculateGCDiff function removed due to runtime.GCStats API changes in newer Go versions.

func (*Runner) calculateSuccessRate(results []EvaluationResult) float64 {
	if len(results) == 0 {
		return 0
	}

	successful := 0
	for i := range results {
		if results[i].Success {
			successful++
		}
	}

	return float64(successful) / float64(len(results))
}

func (*Runner) countErrors(results []EvaluationResult) int64 {
	errors := int64(0)
	for i := range results {
		if !results[i].Success {
			errors++
		}
	}
	return errors
}

func (*Runner) calculateLatencyPercentiles(results []EvaluationResult) (p50, p95, p99 time.Duration) {
	if len(results) == 0 {
		return 0, 0, 0
	}

	// Sort by duration.
	durations := make([]time.Duration, len(results))
	for i := range results {
		durations[i] = results[i].Duration
	}

	// Simple sorting (for production, use a more efficient sorting algorithm).
	for i := 0; i < len(durations); i++ {
		for j := i + 1; j < len(durations); j++ {
			if durations[i] > durations[j] {
				durations[i], durations[j] = durations[j], durations[i]
			}
		}
	}

	p50Index := len(durations) * 50 / 100
	p95Index := len(durations) * 95 / 100
	p99Index := len(durations) * 99 / 100

	if p50Index < len(durations) {
		p50 = durations[p50Index]
	}
	if p95Index < len(durations) {
		p95 = durations[p95Index]
	}
	if p99Index < len(durations) {
		p99 = durations[p99Index]
	}

	return p50, p95, p99
}

// SaveResults saves benchmark results to files.
func (br *Runner) SaveResults() error {
	br.mu.RLock()
	defer br.mu.RUnlock()

	timestamp := time.Now().Format("20060102_150405")

	// Save JSON results.
	jsonFile := fmt.Sprintf("%s/benchmark_results_%s.json", br.config.OutputDir, timestamp)
	jsonData, err := json.MarshalIndent(br.results, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	if err := os.WriteFile(jsonFile, jsonData, 0o600); err != nil {
		return fmt.Errorf("failed to write JSON results: %w", err)
	}

	br.logger.WithField("file", jsonFile).Info("Benchmark results saved")
	return nil
}

// GenerateReport generates a human-readable benchmark report.
func (br *Runner) GenerateReport() string {
	br.mu.RLock()
	defer br.mu.RUnlock()

	if len(br.results) == 0 {
		return "No benchmark results available"
	}

	report := "# GopherEvals Performance Benchmark Report\n\n"
	report += fmt.Sprintf("Generated: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	report += fmt.Sprintf("Total Tests: %d\n\n", len(br.results))

	// Summary statistics.
	totalOps := int64(0)
	totalDuration := time.Duration(0)
	avgSuccessRate := 0.0

	for i := range br.results {
		totalOps += br.results[i].TotalOperations
		totalDuration += br.results[i].Duration
		avgSuccessRate += br.results[i].SuccessRate
	}

	avgSuccessRate /= float64(len(br.results))
	avgOpsPerSec := float64(totalOps) / totalDuration.Seconds()

	report += "## Summary\n\n"
	report += fmt.Sprintf("- Total Operations: %d\n", totalOps)
	report += fmt.Sprintf("- Average Operations/sec: %.2f\n", avgOpsPerSec)
	report += fmt.Sprintf("- Average Success Rate: %.2f%%\n", avgSuccessRate*100)
	report += fmt.Sprintf("- Total Duration: %s\n\n", totalDuration)

	// Individual test results.
	report += "## Individual Test Results\n\n"
	for i := range br.results {
		result := &br.results[i]
		report += fmt.Sprintf("### %s\n", result.TestName)
		report += fmt.Sprintf("- Operations/sec: %.2f\n", result.OperationsPerSec)
		report += fmt.Sprintf("- Success Rate: %.2f%%\n", result.SuccessRate*100)
		report += fmt.Sprintf("- Memory Used: %.2f MB\n", float64(result.MemoryStats.AllocBytes)/1024/1024)
		report += fmt.Sprintf("- P50 Latency: %s\n", result.P50Latency)
		report += fmt.Sprintf("- P95 Latency: %s\n", result.P95Latency)
		report += fmt.Sprintf("- P99 Latency: %s\n", result.P99Latency)

		if result.ConcurrencyLevel > 1 {
			report += fmt.Sprintf("- Concurrency: %d\n", result.ConcurrencyLevel)
		}
		if result.DatasetSize > 0 {
			report += fmt.Sprintf("- Dataset Size: %d\n", result.DatasetSize)
		}
		report += "\n"
	}

	return report
}

// GetResults returns all benchmark results.
func (br *Runner) GetResults() []Result {
	br.mu.RLock()
	defer br.mu.RUnlock()

	results := make([]Result, len(br.results))
	copy(results, br.results)
	return results
}

// ClearResults clears all benchmark results.
func (br *Runner) ClearResults() {
	br.mu.Lock()
	defer br.mu.Unlock()

	br.results = make([]Result, 0)
}
