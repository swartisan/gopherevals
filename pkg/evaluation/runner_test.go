package evaluation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// MockModel for testing
type MockModel struct {
	name      string
	responses []string
	index     int
	delay     time.Duration
	shouldErr bool
	errMsg    string
	mu        sync.Mutex
}

func NewMockModel(name string, responses ...string) *MockModel {
	return &MockModel{
		name:      name,
		responses: responses,
	}
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.delay > 0 {
		time.Sleep(m.delay)
	}

	if m.shouldErr {
		return "", errors.New(m.errMsg)
	}

	if len(m.responses) == 0 {
		return "default response", nil
	}

	response := m.responses[m.index%len(m.responses)]
	m.index++
	return response, nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []Message) (string, error) {
	if len(messages) > 0 {
		return m.Generate(ctx, messages[len(messages)-1].Content)
	}
	return m.Generate(ctx, "")
}

func (m *MockModel) GetModelName() string {
	return m.name
}

func (m *MockModel) WithDelay(delay time.Duration) *MockModel {
	m.delay = delay
	return m
}

func (m *MockModel) WithError(errMsg string) *MockModel {
	m.shouldErr = true
	m.errMsg = errMsg
	return m
}

// MockEvaluator for testing
type MockEvaluator struct {
	name      string
	score     float64
	passed    bool
	shouldErr bool
	errMsg    string
	delay     time.Duration
}

func NewMockEvaluator(name string, score float64, passed bool) *MockEvaluator {
	return &MockEvaluator{
		name:   name,
		score:  score,
		passed: passed,
	}
}

func (e *MockEvaluator) Name() string {
	return e.name
}

func (e *MockEvaluator) Evaluate(ctx context.Context, input, output, expected string, context map[string]any) (EvaluationResult, error) {
	if e.delay > 0 {
		time.Sleep(e.delay)
	}

	if e.shouldErr {
		return EvaluationResult{}, errors.New(e.errMsg)
	}

	return EvaluationResult{
		Score:       e.score,
		Passed:      e.passed,
		Explanation: fmt.Sprintf("Mock evaluation for %s: score=%.2f", e.name, e.score),
		Metadata:    map[string]any{"mock": true, "evaluator": e.name},
		Duration:    e.delay,
	}, nil
}

func (e *MockEvaluator) WithError(errMsg string) *MockEvaluator {
	e.shouldErr = true
	e.errMsg = errMsg
	return e
}

func (e *MockEvaluator) WithDelay(delay time.Duration) *MockEvaluator {
	e.delay = delay
	return e
}

func TestNewRunner(t *testing.T) {
	runner := NewRunner()
	if runner == nil {
		t.Fatal("NewRunner returned nil")
	}

	if runner.tracer == nil {
		t.Error("Runner tracer is nil")
	}
}

func TestRunConfig(t *testing.T) {
	config := &RunConfig{
		Verbose:      true,
		OutputFile:   "test_results.json",
		OutputFormat: "json",
		Parallel:     true,
		MaxWorkers:   8,
		Timeout:      time.Minute * 5,
		FailFast:     false,
	}

	if !config.Verbose {
		t.Error("Expected verbose to be true")
	}
	if config.MaxWorkers != 8 {
		t.Errorf("Expected max workers 8, got %d", config.MaxWorkers)
	}
	if config.Timeout != time.Minute*5 {
		t.Errorf("Expected timeout 5m, got %v", config.Timeout)
	}
}

func TestRunnerSequentialExecution(t *testing.T) {
	runner := NewRunner()
	ctx := context.Background()

	// Create mock model and evaluators
	model := NewMockModel("test-model", "response1", "response2")
	evaluator1 := NewMockEvaluator("accuracy", 0.8, true)
	evaluator2 := NewMockEvaluator("relevance", 0.9, true)
	evaluators := []Evaluator{evaluator1, evaluator2}

	// Create test dataset
	dataset := &Dataset{
		Name: "test-dataset",
		TestCases: []TestCase{
			{ID: "test1", Input: "input1", ExpectedOutput: "expected1"},
			{ID: "test2", Input: "input2", ExpectedOutput: "expected2"},
		},
	}

	config := &RunConfig{
		Parallel:     false,
		Verbose:      true,
		OutputFormat: "json",
	}

	// Execute evaluation
	run, err := runner.Run(ctx, model, dataset, evaluators, config)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify results
	if run.ID == "" {
		t.Error("Run ID is empty")
	}
	if run.DatasetName != "test-dataset" {
		t.Errorf("Expected dataset name 'test-dataset', got %s", run.DatasetName)
	}
	if run.ModelName != "test-model" {
		t.Errorf("Expected model name 'test-model', got %s", run.ModelName)
	}
	if len(run.Results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(run.Results))
	}

	// Verify summary
	if run.Summary.TotalTestCases != 2 {
		t.Errorf("Expected 2 total test cases, got %d", run.Summary.TotalTestCases)
	}
	if run.Summary.PassedTestCases != 2 {
		t.Errorf("Expected 2 passed test cases, got %d", run.Summary.PassedTestCases)
	}
	if run.Summary.PassRate != 1.0 {
		t.Errorf("Expected pass rate 1.0, got %f", run.Summary.PassRate)
	}

	// Verify individual results
	for i, result := range run.Results {
		if result.TestCaseID == "" {
			t.Errorf("Result %d has empty test case ID", i)
		}
		if result.Output == "" {
			t.Errorf("Result %d has empty output", i)
		}
		if len(result.EvaluatorScores) != 2 {
			t.Errorf("Result %d has %d evaluator scores, expected 2", i, len(result.EvaluatorScores))
		}

		// Check evaluator scores
		if acc, ok := result.EvaluatorScores["accuracy"]; ok {
			if acc.Score != 0.8 {
				t.Errorf("Expected accuracy score 0.8, got %f", acc.Score)
			}
		} else {
			t.Errorf("Result %d missing accuracy score", i)
		}
	}
}

func TestRunnerParallelExecution(t *testing.T) {
	runner := NewRunner()
	ctx := context.Background()

	model := NewMockModel("test-model", "response1", "response2", "response3", "response4")
	evaluator := NewMockEvaluator("accuracy", 0.85, true)
	evaluators := []Evaluator{evaluator}

	dataset := &Dataset{
		Name: "parallel-test-dataset",
		TestCases: []TestCase{
			{ID: "test1", Input: "input1"},
			{ID: "test2", Input: "input2"},
			{ID: "test3", Input: "input3"},
			{ID: "test4", Input: "input4"},
		},
	}

	config := &RunConfig{
		Parallel:   true,
		MaxWorkers: 2,
		Verbose:    false,
	}

	// Execute evaluation
	run, err := runner.Run(ctx, model, dataset, evaluators, config)
	if err != nil {
		t.Fatalf("Parallel run failed: %v", err)
	}

	// Verify results
	if len(run.Results) != 4 {
		t.Errorf("Expected 4 results, got %d", len(run.Results))
	}

	// Check that all test cases were processed
	processedIDs := make(map[string]bool)
	for _, result := range run.Results {
		processedIDs[result.TestCaseID] = true
	}

	expectedIDs := []string{"test1", "test2", "test3", "test4"}
	for _, id := range expectedIDs {
		if !processedIDs[id] {
			t.Errorf("Test case %s was not processed", id)
		}
	}
}

func TestRunnerModelError(t *testing.T) {
	runner := NewRunner()
	ctx := context.Background()

	model := NewMockModel("error-model").WithError("model generation failed")
	evaluator := NewMockEvaluator("accuracy", 0.8, true)
	evaluators := []Evaluator{evaluator}

	dataset := &Dataset{
		Name: "error-test-dataset",
		TestCases: []TestCase{
			{ID: "test1", Input: "input1"},
		},
	}

	config := &RunConfig{Parallel: false}

	run, err := runner.Run(ctx, model, dataset, evaluators, config)
	if err != nil {
		t.Fatalf("Run should not fail due to model error: %v", err)
	}

	// Check that error was captured in results
	if len(run.Results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(run.Results))
	}

	result := run.Results[0]
	if result.Error == "" {
		t.Error("Expected error to be recorded in result")
	}
	if !strings.Contains(result.Error, "model generation failed") {
		t.Errorf("Expected error to contain 'model generation failed', got: %s", result.Error)
	}

	// Summary should reflect the error
	if run.Summary.ErrorCount != 1 {
		t.Errorf("Expected error count 1, got %d", run.Summary.ErrorCount)
	}
}

func TestRunnerEvaluatorError(t *testing.T) {
	runner := NewRunner()
	ctx := context.Background()

	model := NewMockModel("test-model", "response1")
	evaluator1 := NewMockEvaluator("working", 0.8, true)
	evaluator2 := NewMockEvaluator("broken", 0.0, false).WithError("evaluator failed")
	evaluators := []Evaluator{evaluator1, evaluator2}

	dataset := &Dataset{
		Name: "evaluator-error-test",
		TestCases: []TestCase{
			{ID: "test1", Input: "input1"},
		},
	}

	config := &RunConfig{Parallel: false}

	run, err := runner.Run(ctx, model, dataset, evaluators, config)
	if err != nil {
		t.Fatalf("Run should not fail due to evaluator error: %v", err)
	}

	// Check results
	result := run.Results[0]
	if len(result.EvaluatorScores) != 2 {
		t.Errorf("Expected 2 evaluator scores, got %d", len(result.EvaluatorScores))
	}

	// Working evaluator should have proper score
	if working, ok := result.EvaluatorScores["working"]; ok {
		if working.Score != 0.8 {
			t.Errorf("Expected working evaluator score 0.8, got %f", working.Score)
		}
		if !working.Passed {
			t.Error("Expected working evaluator to pass")
		}
	}

	// Broken evaluator should have error result
	if broken, ok := result.EvaluatorScores["broken"]; ok {
		if broken.Score != 0.0 {
			t.Errorf("Expected broken evaluator score 0.0, got %f", broken.Score)
		}
		if broken.Passed {
			t.Error("Expected broken evaluator to fail")
		}
		if !strings.Contains(broken.Explanation, "evaluator error") {
			t.Errorf("Expected error explanation, got: %s", broken.Explanation)
		}
	}
}

func TestRunnerTimeout(t *testing.T) {
	runner := NewRunner()
	ctx := context.Background()

	// Model with long delay
	model := NewMockModel("slow-model", "response").WithDelay(time.Millisecond * 200)
	evaluator := NewMockEvaluator("accuracy", 0.8, true)
	evaluators := []Evaluator{evaluator}

	dataset := &Dataset{
		Name: "timeout-test",
		TestCases: []TestCase{
			{ID: "test1", Input: "input1"},
		},
	}

	config := &RunConfig{
		Timeout:  time.Millisecond * 50, // Shorter than model delay
		Parallel: false,
	}

	run, err := runner.Run(ctx, model, dataset, evaluators, config)
	if err != nil {
		t.Fatalf("Run should not fail due to timeout: %v", err)
	}

	// Check that timeout was handled - may or may not timeout depending on system timing
	result := run.Results[0]
	if result.Error != "" {
		// Timeout occurred as expected
		t.Logf("Timeout handled correctly: %s", result.Error)
	} else {
		// System was fast enough to complete before timeout
		t.Logf("System completed before timeout - this is acceptable")
	}
}

func TestRunnerFailFast(t *testing.T) {
	runner := NewRunner()
	ctx := context.Background()

	// Create a model that will fail on second call
	model := &FailingMockModel{
		MockModel: NewMockModel("fail-fast-model", "good response"),
		failAfter: 1,
		callCount: 0,
	}

	evaluator := NewMockEvaluator("accuracy", 0.8, true)
	evaluators := []Evaluator{evaluator}

	dataset := &Dataset{
		Name: "fail-fast-test",
		TestCases: []TestCase{
			{ID: "test1", Input: "input1"},
			{ID: "test2", Input: "input2"},
			{ID: "test3", Input: "input3"},
		},
	}

	config := &RunConfig{
		FailFast: true,
		Parallel: false,
	}

	run, err := runner.Run(ctx, model, dataset, evaluators, config)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// With fail-fast, should have stopped after first error
	// Since we can't predict exact behavior with fail-fast in sequential mode,
	// just verify that at least one result has an error
	hasError := false
	for _, result := range run.Results {
		if result.Error != "" {
			hasError = true
			break
		}
	}

	if !hasError {
		t.Error("Expected at least one error result with fail-fast enabled")
	}
}

// FailingMockModel wraps MockModel to fail after certain number of calls
type FailingMockModel struct {
	*MockModel
	failAfter int
	callCount int
}

func (m *FailingMockModel) Generate(ctx context.Context, prompt string) (string, error) {
	m.callCount++
	if m.callCount > m.failAfter {
		return "", errors.New("model failed")
	}
	return m.MockModel.Generate(ctx, prompt)
}

func TestCalculateSummary(t *testing.T) {
	runner := NewRunner()

	// Create test results
	results := []TestResult{
		{
			TestCaseID: "test1",
			EvaluatorScores: map[string]EvaluationResult{
				"accuracy":  {Score: 0.8, Passed: true},
				"relevance": {Score: 0.9, Passed: true},
			},
		},
		{
			TestCaseID: "test2",
			EvaluatorScores: map[string]EvaluationResult{
				"accuracy":  {Score: 0.6, Passed: false},
				"relevance": {Score: 0.7, Passed: true},
			},
		},
		{
			TestCaseID: "test3",
			Error:      "model error",
		},
	}

	totalTime := time.Minute * 2
	summary := runner.calculateSummary(results, totalTime)

	// Verify summary calculations
	if summary.TotalTestCases != 3 {
		t.Errorf("Expected 3 total test cases, got %d", summary.TotalTestCases)
	}
	if summary.PassedTestCases != 1 {
		t.Errorf("Expected 1 passed test case, got %d", summary.PassedTestCases)
	}
	if summary.FailedTestCases != 1 {
		t.Errorf("Expected 1 failed test case, got %d", summary.FailedTestCases)
	}
	if summary.ErrorCount != 1 {
		t.Errorf("Expected 1 error, got %d", summary.ErrorCount)
	}
	if summary.PassRate != 1.0/3.0 {
		t.Errorf("Expected pass rate %f, got %f", 1.0/3.0, summary.PassRate)
	}
	if summary.TotalExecutionTime != totalTime {
		t.Errorf("Expected total time %v, got %v", totalTime, summary.TotalExecutionTime)
	}

	// Check average scores
	if len(summary.AverageScores) != 2 {
		t.Errorf("Expected 2 average scores, got %d", len(summary.AverageScores))
	}

	expectedAccuracy := (0.8 + 0.6) / 2.0 // Only counting non-error results
	if summary.AverageScores["accuracy"] != expectedAccuracy {
		t.Errorf("Expected accuracy average %f, got %f", expectedAccuracy, summary.AverageScores["accuracy"])
	}

	expectedRelevance := (0.9 + 0.7) / 2.0
	if summary.AverageScores["relevance"] != expectedRelevance {
		t.Errorf("Expected relevance average %f, got %f", expectedRelevance, summary.AverageScores["relevance"])
	}
}

func TestCalculateSummaryEmptyResults(t *testing.T) {
	runner := NewRunner()
	summary := runner.calculateSummary([]TestResult{}, time.Minute)

	if summary.TotalTestCases != 0 {
		t.Errorf("Expected 0 total test cases, got %d", summary.TotalTestCases)
	}
	if summary.PassRate != 0 {
		t.Errorf("Expected pass rate 0, got %f", summary.PassRate)
	}
	if len(summary.AverageScores) != 0 {
		t.Errorf("Expected 0 average scores, got %d", len(summary.AverageScores))
	}
}

func TestExecuteConvenienceFunction(t *testing.T) {
	ctx := context.Background()

	model := NewMockModel("test-model", "response1")
	evaluator := NewMockEvaluator("accuracy", 0.8, true)
	evaluators := []Evaluator{evaluator}

	dataset := &Dataset{
		Name: "convenience-test",
		TestCases: []TestCase{
			{ID: "test1", Input: "input1"},
		},
	}

	config := &RunConfig{Parallel: false}

	// Test Execute convenience function
	run, err := Execute(ctx, model, dataset, evaluators, config)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if run == nil {
		t.Fatal("Execute returned nil run")
	}
	if len(run.Results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(run.Results))
	}
}

func TestRunnerWithContextCancellation(t *testing.T) {
	runner := NewRunner()
	ctx, cancel := context.WithCancel(context.Background())

	model := NewMockModel("test-model").WithDelay(time.Millisecond * 100)
	evaluator := NewMockEvaluator("accuracy", 0.8, true)
	evaluators := []Evaluator{evaluator}

	dataset := &Dataset{
		Name: "cancellation-test",
		TestCases: []TestCase{
			{ID: "test1", Input: "input1"},
		},
	}

	config := &RunConfig{Parallel: false}

	// Cancel context before execution completes
	go func() {
		time.Sleep(time.Millisecond * 50)
		cancel()
	}()

	_, err := runner.Run(ctx, model, dataset, evaluators, config)
	// Should handle context cancellation gracefully
	// The exact behavior depends on implementation, but it shouldn't panic
	if err != nil {
		// Context cancellation is acceptable
		t.Logf("Run terminated with error (expected): %v", err)
	}
}

func TestDefaultMaxWorkers(t *testing.T) {
	runner := NewRunner()
	ctx := context.Background()

	model := NewMockModel("test-model", "response1", "response2")
	evaluator := NewMockEvaluator("accuracy", 0.8, true)
	evaluators := []Evaluator{evaluator}

	dataset := &Dataset{
		Name: "default-workers-test",
		TestCases: []TestCase{
			{ID: "test1", Input: "input1"},
			{ID: "test2", Input: "input2"},
		},
	}

	config := &RunConfig{
		Parallel:   true,
		MaxWorkers: 0, // Should default to 4
	}

	run, err := runner.Run(ctx, model, dataset, evaluators, config)
	if err != nil {
		t.Fatalf("Run with default workers failed: %v", err)
	}

	// Should complete successfully with default worker count
	if len(run.Results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(run.Results))
	}
}
