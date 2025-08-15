package evaluation

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// RunConfig contains configuration options for customizing evaluation run
// behavior. It controls execution parameters, output formatting, and
// performance characteristics.
type RunConfig struct {
	// Verbose enables detailed logging and progress reporting
	Verbose bool `json:"verbose"`

	// OutputFile specifies the path for saving evaluation results.
	// If empty, results are only returned in memory.
	OutputFile string `json:"output_file,omitempty"`

	// OutputFormat determines the serialization format for results.
	// Supported values: "json", "yaml", "table"
	OutputFormat string `json:"output_format"`

	// Parallel enables concurrent execution of test cases to improve performance.
	// When true, test cases are processed using a worker pool.
	Parallel bool `json:"parallel"`

	// MaxWorkers sets the maximum number of concurrent goroutines for parallel execution.
	// Only used when Parallel is true. Defaults to runtime.NumCPU() if not specified.
	MaxWorkers int `json:"max_workers"`

	// Timeout sets the maximum duration for the entire evaluation run.
	// Individual test case timeouts should be configured per evaluator.
	Timeout time.Duration `json:"timeout"`

	// FailFast stops execution immediately upon the first test case failure.
	// When false, all test cases are executed even if some fail.
	FailFast bool `json:"fail_fast"`
}

// Runner orchestrates the execution of evaluation runs with comprehensive
// observability and error handling. It manages test case execution, result
// aggregation, and OpenTelemetry tracing integration.
//
// Runner instances are thread-safe and can be reused for multiple evaluation runs.
type Runner struct {
	tracer trace.Tracer
}

// NewRunner creates a new evaluation Runner instance with OpenTelemetry
// tracing configured. The runner is ready to execute evaluation runs
// immediately upon creation.
//
// The returned runner uses the "gopherevals/evaluation" tracer name for
// all OpenTelemetry spans, enabling detailed observability of evaluation
// performance and behavior.
func NewRunner() *Runner {
	return &Runner{
		tracer: otel.Tracer("gopherevals/evaluation"),
	}
}

// Run executes a comprehensive evaluation of the specified model against
// the provided dataset using the configured evaluators. The method orchestrates
// test case execution, result aggregation, and performance metrics collection.
//
// Parameters:
//   - ctx: Context for cancellation and timeout handling
//   - model: The LLM client to evaluate (must implement Model interface)
//   - dataset: Collection of test cases to execute
//   - evaluators: List of evaluation metrics to apply to each test case
//   - config: Execution configuration (parallel processing, output format, etc.)
//
// Returns:
//   - *Run: Complete evaluation results including individual test outcomes and aggregate statistics
//   - error: Execution failure or configuration issues
//
// The method supports both sequential and parallel execution modes. Parallel
// execution uses a worker pool to process multiple test cases concurrently,
// significantly improving performance for large datasets.
//
// OpenTelemetry tracing is automatically enabled with detailed span attributes
// for observability and performance monitoring.
func (r *Runner) Run(ctx context.Context, model Model, dataset *Dataset, evaluators []Evaluator, config *RunConfig) (*Run, error) {
	ctx, span := r.tracer.Start(ctx, "evaluation.run",
		trace.WithAttributes(
			attribute.String("dataset.name", dataset.Name),
			attribute.String("model.name", model.GetModelName()),
			attribute.Int("dataset.size", len(dataset.TestCases)),
			attribute.Int("evaluators.count", len(evaluators)),
		))
	defer span.End()

	runID := uuid.New().String()
	startTime := time.Now()

	run := &Run{
		ID:          runID,
		DatasetName: dataset.Name,
		ModelName:   model.GetModelName(),
		StartTime:   startTime,
		Results:     make([]TestResult, 0, len(dataset.TestCases)),
		Config:      map[string]any{"run_config": config},
	}

	if config.Parallel && len(dataset.TestCases) > 1 {
		err := r.runParallel(ctx, model, dataset, evaluators, config, run)
		if err != nil {
			span.RecordError(err)
			return nil, fmt.Errorf("parallel execution failed: %w", err)
		}
	} else {
		err := r.runSequential(ctx, model, dataset, evaluators, config, run)
		if err != nil {
			span.RecordError(err)
			return nil, fmt.Errorf("sequential execution failed: %w", err)
		}
	}

	// Finalize run
	run.EndTime = time.Now()
	run.Summary = r.calculateSummary(run.Results, run.EndTime.Sub(run.StartTime))

	span.SetAttributes(
		attribute.Int("results.total", run.Summary.TotalTestCases),
		attribute.Int("results.passed", run.Summary.PassedTestCases),
		attribute.Int("results.failed", run.Summary.FailedTestCases),
		attribute.Float64("results.pass_rate", run.Summary.PassRate),
	)

	// Write output file if specified
	if config.OutputFile != "" {
		if err := r.writeOutputFile(run, config.OutputFile); err != nil {
			span.RecordError(err)
			return nil, fmt.Errorf("failed to write output file: %w", err)
		}
	}

	return run, nil
}

// runSequential executes test cases one by one.
func (r *Runner) runSequential(ctx context.Context, model Model, dataset *Dataset, evaluators []Evaluator, config *RunConfig, run *Run) error {
	for i, testCase := range dataset.TestCases {
		if config.FailFast && run.Summary.ErrorCount > 0 {
			break
		}

		result := r.executeTestCase(ctx, model, testCase, evaluators, config, i+1, len(dataset.TestCases))
		run.Results = append(run.Results, result)
	}
	return nil
}

// runParallel executes test cases concurrently with worker pool.
func (r *Runner) runParallel(ctx context.Context, model Model, dataset *Dataset, evaluators []Evaluator, config *RunConfig, run *Run) error {
	maxWorkers := config.MaxWorkers
	if maxWorkers <= 0 {
		maxWorkers = 4 // Default worker count
	}

	jobs := make(chan int, len(dataset.TestCases))
	results := make(chan TestResult, len(dataset.TestCases))

	// Start workers
	var wg sync.WaitGroup
	for w := 0; w < maxWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				testCase := dataset.TestCases[i]
				result := r.executeTestCase(ctx, model, testCase, evaluators, config, i+1, len(dataset.TestCases))
				results <- result
			}
		}()
	}

	// Send jobs
	go func() {
		defer close(jobs)
		for i := range dataset.TestCases {
			jobs <- i
		}
	}()

	// Wait for workers to finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	for result := range results {
		run.Results = append(run.Results, result)
		if config.FailFast && result.Error != "" {
			break
		}
	}

	return nil
}

// executeTestCase runs a single test case through all evaluators.
func (r *Runner) executeTestCase(ctx context.Context, model Model, testCase TestCase, evaluators []Evaluator, config *RunConfig, current, total int) TestResult {
	ctx, span := r.tracer.Start(ctx, "evaluation.test_case",
		trace.WithAttributes(
			attribute.String("test_case.id", testCase.ID),
			attribute.Int("test_case.current", current),
			attribute.Int("test_case.total", total),
		))
	defer span.End()

	start := time.Now()

	result := TestResult{
		TestCaseID:      testCase.ID,
		Input:           testCase.Input,
		ExpectedOutput:  testCase.ExpectedOutput,
		EvaluatorScores: make(map[string]EvaluationResult),
		Metadata:        testCase.Metadata,
	}

	// Generate model response
	var timeoutCtx context.Context
	var cancel context.CancelFunc
	if config.Timeout > 0 {
		timeoutCtx, cancel = context.WithTimeout(ctx, config.Timeout)
		defer cancel()
	} else {
		timeoutCtx = ctx
	}

	output, err := model.Generate(timeoutCtx, testCase.Input)
	if err != nil {
		result.Error = fmt.Sprintf("model generation failed: %v", err)
		result.ExecutionTime = time.Since(start)
		span.RecordError(err)
		return result
	}

	result.Output = output
	span.SetAttributes(
		attribute.String("model.output", output),
		attribute.Int("model.output_length", len(output)),
	)

	// Run evaluators
	for _, evaluator := range evaluators {
		evalResult, evalErr := evaluator.Evaluate(ctx, testCase.Input, output, testCase.ExpectedOutput, testCase.Context)
		if evalErr != nil {
			evalResult = EvaluationResult{
				Score:       0.0,
				Passed:      false,
				Explanation: fmt.Sprintf("evaluator error: %v", evalErr),
				Metadata:    map[string]any{"error": evalErr.Error()},
			}
		}

		result.EvaluatorScores[evaluator.Name()] = evalResult

		span.SetAttributes(
			attribute.String(fmt.Sprintf("evaluator.%s.score", evaluator.Name()), fmt.Sprintf("%.3f", evalResult.Score)),
			attribute.Bool(fmt.Sprintf("evaluator.%s.passed", evaluator.Name()), evalResult.Passed),
		)
	}

	result.ExecutionTime = time.Since(start)
	return result
}

// calculateSummary computes aggregate statistics for the evaluation run.
func (r *Runner) calculateSummary(results []TestResult, totalTime time.Duration) Summary {
	summary := Summary{
		TotalTestCases:     len(results),
		AverageScores:      make(map[string]float64),
		TotalExecutionTime: totalTime,
	}

	if len(results) == 0 {
		return summary
	}

	evaluatorTotals := make(map[string]float64)
	evaluatorCounts := make(map[string]int)

	for _, result := range results {
		if result.Error != "" {
			summary.ErrorCount++
			continue
		}

		passed := true
		for evaluatorName, evalResult := range result.EvaluatorScores {
			evaluatorTotals[evaluatorName] += evalResult.Score
			evaluatorCounts[evaluatorName]++

			if !evalResult.Passed {
				passed = false
			}
		}

		if passed {
			summary.PassedTestCases++
		} else {
			summary.FailedTestCases++
		}
	}

	// Calculate averages
	for evaluatorName, total := range evaluatorTotals {
		if count := evaluatorCounts[evaluatorName]; count > 0 {
			summary.AverageScores[evaluatorName] = total / float64(count)
		}
	}

	// Calculate pass rate
	if summary.TotalTestCases > 0 {
		summary.PassRate = float64(summary.PassedTestCases) / float64(summary.TotalTestCases)
	}

	return summary
}

// writeOutputFile writes the evaluation results to a file
func (r *Runner) writeOutputFile(run *Run, filePath string) error {
	data, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0o644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// Execute is a convenience function that creates a runner and executes an evaluation.
func Execute(ctx context.Context, model Model, dataset *Dataset, evaluators []Evaluator, config *RunConfig) (*Run, error) {
	runner := NewRunner()
	return runner.Run(ctx, model, dataset, evaluators, config)
}
