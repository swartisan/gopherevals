package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/swartisan/gopherevals/pkg/datasets"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/observability"
)

// MockModel for integration testing
type MockModel struct {
	name    string
	latency time.Duration
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	if m.latency > 0 {
		time.Sleep(m.latency)
	}
	return fmt.Sprintf("Mock response for: %s", prompt), nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	return fmt.Sprintf("Mock chat response with %d messages", len(messages)), nil
}

func (m *MockModel) GetModelName() string {
	return m.name
}

func (m *MockModel) Name() string {
	return m.name
}

func TestMain(m *testing.M) {
	// Setup logging for integration tests
	logger, err := logging.NewLogger(&logging.Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	})
	if err != nil {
		fmt.Printf("Failed to initialize logging: %v\n", err)
		os.Exit(1)
	}
	logging.SetGlobalLogger(logger)

	// Setup tracing for integration tests
	if err := observability.InitTracer("gopherevals-integration-test", ""); err != nil {
		fmt.Printf("Failed to initialize tracing: %v\n", err)
	}

	// Run tests
	code := m.Run()
	os.Exit(code)
}

// TestEndToEndEvaluation tests the complete evaluation pipeline
func TestEndToEndEvaluation(t *testing.T) {
	ctx := context.Background()

	// Create temporary test directory
	tempDir, err := os.MkdirTemp("", "gopherevals_integration_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test dataset
	testDataset := createTestDataset(t, tempDir)

	// Create mock model
	mockModel := &MockModel{name: "integration-test-model"}

	// Create evaluators
	regexEval, err := metrics.NewRegexMatchEvaluator(".*success.*")
	if err != nil {
		t.Fatalf("Failed to create regex evaluator: %v", err)
	}
	evaluatorsList := []evaluation.Evaluator{
		metrics.NewJSONValidityEvaluator(),
		metrics.NewExecutionTimeEvaluator(5 * time.Second),
		metrics.NewExactMatchEvaluator(false, true),
		regexEval,
	}

	// Note: config object removed since we're using the new Runner API directly

	// Run evaluation
	runner := evaluation.NewRunner()

	runConfig := &evaluation.RunConfig{
		Verbose:    true,
		OutputFile: filepath.Join(tempDir, "integration-results.json"),
		Parallel:   true,
		MaxWorkers: 2,
	}

	results, err := runner.Run(ctx, mockModel, testDataset, evaluatorsList, runConfig)
	if err != nil {
		t.Fatalf("Evaluation failed: %v", err)
	}

	// Validate results
	validateEvaluationResults(t, results, len(testDataset.TestCases), len(evaluatorsList))

	// Check output file was created
	if _, err := os.Stat(runConfig.OutputFile); os.IsNotExist(err) {
		t.Error("Output file was not created")
	}

	// Load and validate output file
	validateOutputFile(t, runConfig.OutputFile, results)

	t.Logf("End-to-end evaluation completed successfully")
	t.Logf("Processed %d test cases with %d evaluators", len(testDataset.TestCases), len(evaluatorsList))
	t.Logf("Total execution time: %s", results.Summary.TotalExecutionTime)
	t.Logf("Pass rate: %.3f", results.Summary.PassRate)
}

// TestConcurrentEvaluation tests concurrent evaluation capabilities
func TestConcurrentEvaluation(t *testing.T) {
	ctx := context.Background()

	tempDir, err := os.MkdirTemp("", "gopherevals_concurrent_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create larger dataset for concurrency testing
	testDataset := createLargeTestDataset(t, tempDir, 100)

	// Create model with artificial latency
	mockModel := &MockModel{
		name:    "concurrent-test-model",
		latency: 10 * time.Millisecond,
	}

	evaluatorsList := []evaluation.Evaluator{
		metrics.NewJSONValidityEvaluator(),
		metrics.NewExecutionTimeEvaluator(5 * time.Second),
	}

	// Test different concurrency levels
	concurrencyLevels := []int{1, 4, 8}

	for _, concurrency := range concurrencyLevels {
		t.Run(fmt.Sprintf("Concurrency_%d", concurrency), func(t *testing.T) {
			runConfig := &evaluation.RunConfig{
				Verbose:    true,
				OutputFile: filepath.Join(tempDir, fmt.Sprintf("concurrent_results_%d.json", concurrency)),
				Parallel:   true,
				MaxWorkers: concurrency,
				Timeout:    60 * time.Second,
			}

			startTime := time.Now()
			runner := evaluation.NewRunner()
			results, err := runner.Run(ctx, mockModel, testDataset, evaluatorsList, runConfig)
			if err != nil {
				t.Fatalf("Concurrent evaluation failed: %v", err)
			}
			duration := time.Since(startTime)

			validateEvaluationResults(t, results, len(testDataset.TestCases), len(evaluatorsList))

			t.Logf("Concurrency %d: Duration %s, Throughput %.2f evals/sec",
				concurrency, duration, float64(len(testDataset.TestCases))/duration.Seconds())
		})
	}
}

// TestEvaluatorIntegration tests individual evaluator integrations
func TestEvaluatorIntegration(t *testing.T) {
	ctx := context.Background()

	testCases := []struct {
		name      string
		evaluator evaluation.Evaluator
		input     string
		output    string
		expected  string
		expectErr bool
		minScore  float64
		maxScore  float64
	}{
		{
			name:      "JSONValidity_Valid",
			evaluator: metrics.NewJSONValidityEvaluator(),
			input:     "Return JSON",
			output:    `{"status": "success", "value": 42}`,
			expected:  "",
			expectErr: false,
			minScore:  1.0,
			maxScore:  1.0,
		},
		{
			name:      "JSONValidity_Invalid",
			evaluator: metrics.NewJSONValidityEvaluator(),
			input:     "Return JSON",
			output:    `{"status": "success", "value": 42`,
			expected:  "",
			expectErr: false,
			minScore:  0.0,
			maxScore:  0.0,
		},
		{
			name:      "ExactMatch_Match",
			evaluator: metrics.NewExactMatchEvaluator(false, false),
			input:     "What is 2+2?",
			output:    "4",
			expected:  "4",
			expectErr: false,
			minScore:  1.0,
			maxScore:  1.0,
		},
		{
			name:      "ExactMatch_NoMatch",
			evaluator: metrics.NewExactMatchEvaluator(false, false),
			input:     "What is 2+2?",
			output:    "5",
			expected:  "4",
			expectErr: false,
			minScore:  0.0,
			maxScore:  0.0,
		},
		{
			name:      "ExecutionTime_Fast",
			evaluator: metrics.NewExecutionTimeEvaluator(1 * time.Second),
			input:     "Fast task",
			output:    "Done quickly",
			expected:  "",
			expectErr: false,
			minScore:  0.0,
			maxScore:  1.0,
		},
		{
			name: "RegexMatch_Match",
			evaluator: func() evaluation.Evaluator {
				eval, _ := metrics.NewRegexMatchEvaluator("success|completed|done")
				return eval
			}(),
			input:     "Check status",
			output:    "Task completed successfully",
			expected:  "",
			expectErr: false,
			minScore:  1.0,
			maxScore:  1.0,
		},
		{
			name:      "Contains_Found",
			evaluator: metrics.NewContainsEvaluator([]string{"important"}, []string{}),
			input:     "Find important info",
			output:    "This is important information",
			expected:  "",
			expectErr: false,
			minScore:  1.0,
			maxScore:  1.0,
		},
		{
			name:      "Length_Valid",
			evaluator: metrics.NewLengthEvaluator(10, 100),
			input:     "Generate text",
			output:    "This is a reasonable length response",
			expected:  "",
			expectErr: false,
			minScore:  0.0,
			maxScore:  1.0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.evaluator.Evaluate(ctx, tc.input, tc.output, tc.expected, nil)

			if tc.expectErr && err == nil {
				t.Error("Expected error but got none")
				return
			}

			if !tc.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if err != nil {
				t.Error("Evaluation returned error when it shouldn't")
				return
			}

			if result.Score < tc.minScore || result.Score > tc.maxScore {
				t.Errorf("Score %.3f not in expected range [%.3f, %.3f]",
					result.Score, tc.minScore, tc.maxScore)
			}

			if result.Metadata == nil {
				t.Error("Metadata is nil")
			}

			t.Logf("Evaluator %s: Score %.3f, Metadata %v",
				tc.evaluator.Name(), result.Score, result.Metadata)
		})
	}
}

// TestDatasetIntegration tests dataset loading and processing
func TestDatasetIntegration(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "gopherevals_dataset_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Test JSONL dataset
	jsonlPath := filepath.Join(tempDir, "test.jsonl")
	createJSONLDataset(t, jsonlPath)

	loader := datasets.NewDatasetLoader("", false, false)

	enhanced, err := loader.LoadEnhancedDataset(jsonlPath)
	if err != nil {
		t.Fatalf("Failed to load JSONL dataset: %v", err)
	}
	ds := enhanced.Dataset
	if err != nil {
		t.Fatalf("Failed to load JSONL dataset: %v", err)
	}

	if len(ds.TestCases) != 3 {
		t.Errorf("Expected 3 test cases, got %d", len(ds.TestCases))
	}

	// Validate dataset metadata
	if enhanced.Format == "" {
		t.Error("Dataset format not detected")
	}

	// Test CSV dataset
	csvPath := filepath.Join(tempDir, "test.csv")
	createCSVDataset(t, csvPath)

	csvEnhanced, err := loader.LoadEnhancedDataset(csvPath)
	if err != nil {
		t.Fatalf("Failed to load CSV dataset: %v", err)
	}
	csvDS := csvEnhanced.Dataset
	if err != nil {
		t.Fatalf("Failed to load CSV dataset: %v", err)
	}

	if len(csvDS.TestCases) != 2 {
		t.Errorf("Expected 2 CSV test cases, got %d", len(csvDS.TestCases))
	}

	t.Logf("Successfully loaded JSONL dataset with %d test cases", len(ds.TestCases))
	t.Logf("Successfully loaded CSV dataset with %d test cases", len(csvDS.TestCases))
}

// TestAnalyticsIntegration tests analytics and experiment tracking
func TestAnalyticsIntegration(t *testing.T) {
	t.Skip("Analytics integration needs refactoring - API has changed")
	/*
		ctx := context.Background()

		// Create analytics manager
		analyticsConfig := &observability.ManagerConfig{
			StorageBackend:    "memory",
			EnableComparison:  true,
			EnableRegression:  true,
			MetricsBufferSize: 1000,
		}

		manager := observability.NewManager(analyticsConfig)

		// Create test experiment
		experiment := &observability.Experiment{
			ID:          "integration-test-experiment",
			Name:        "Integration Test Experiment",
			Description: "Testing analytics integration",
			Tags:        []string{"integration", "test"},
			CreatedAt:   time.Now(),
			Status:      "running",
			Config: map[string]interface{}{
				"model":      "test-model",
				"evaluators": []string{"json_validity", "exact_match"},
			},
		}

		if err := manager.CreateExperiment(ctx, experiment); err != nil {
			t.Fatalf("Failed to create experiment: %v", err)
		}

		// Create and run evaluation for experiment
		tempDir, err := os.MkdirTemp("", "gopherevals_analytics_test_*")
		if err != nil {
			t.Fatalf("Failed to create temp directory: %v", err)
		}
		defer os.RemoveAll(tempDir)

		testDataset := createTestDataset(t, tempDir)
		mockModel := &MockModel{name: "analytics-test-model"}

		evaluatorsList := []evaluation.Evaluator{
			metrics.NewJSONValidityEvaluator(),
			metrics.NewExactMatchEvaluator(false, false),
		}

		runConfig := &evaluation.RunConfig{
			Verbose:    true,
			OutputFile: filepath.Join(tempDir, "analytics_results.json"),
			Parallel:   false,
			MaxWorkers: 1,
			Timeout:    30 * time.Second,
		}

		runner := evaluation.NewRunner()
		results, err := runner.Run(ctx, mockModel, testDataset, evaluatorsList, runConfig)
		if err != nil {
			t.Fatalf("Analytics evaluation failed: %v", err)
		}

		// Create evaluation run for analytics
		run := &observability.EvaluationRun{
			ID:           fmt.Sprintf("run-%d", time.Now().Unix()),
			ExperimentID: experiment.ID,
			StartTime:    results.StartTime,
			EndTime:      time.Now(),
			Status:       "completed",
			Results:      results,
			Config:       runConfig,
			Metadata: map[string]interface{}{
				"test_case_count":  len(testDataset.TestCases),
				"evaluator_count":  len(evaluatorsList),
				"integration_test": true,
			},
		}

		if err := manager.RecordRun(ctx, run); err != nil {
			t.Fatalf("Failed to record evaluation run: %v", err)
		}

		// Test analytics queries
		experiments, err := manager.ListExperiments(ctx, 10, 0)
		if err != nil {
			t.Fatalf("Failed to list experiments: %v", err)
		}

		if len(experiments) == 0 {
			t.Error("No experiments found")
		}

		runs, err := manager.GetExperimentRuns(ctx, experiment.ID, 10, 0)
		if err != nil {
			t.Fatalf("Failed to get experiment runs: %v", err)
		}

		if len(runs) == 0 {
			t.Error("No runs found for experiment")
		}

		// Test performance analytics
		perfAnalysis, err := manager.AnalyzePerformance(ctx, experiment.ID)
		if err != nil {
			t.Fatalf("Failed to analyze performance: %v", err)
		}

		if perfAnalysis == nil {
			t.Error("Performance analysis is nil")
		}

		t.Logf("Analytics integration test completed successfully")
		t.Logf("Created experiment: %s", experiment.ID)
		t.Logf("Recorded run: %s", run.ID)
		t.Logf("Performance analysis: %+v", perfAnalysis)
	*/
}

// TestTracingIntegration tests OpenTelemetry tracing integration
func TestTracingIntegration(t *testing.T) {
	t.Skip("Tracing integration test disabled - needs API update")
	/*
		ctx := context.Background()

		// This test verifies that tracing works without errors
		// In a real environment, traces would be exported to a backend

		tempDir, err := os.MkdirTemp("", "gopherevals_tracing_test_*")
		if err != nil {
			t.Fatalf("Failed to create temp directory: %v", err)
		}
		defer os.RemoveAll(tempDir)

		testDataset := createTestDataset(t, tempDir)
		mockModel := &MockModel{name: "tracing-test-model"}

		evaluatorsList := []evaluation.Evaluator{
			metrics.NewJSONValidityEvaluator(),
		}

		runConfig := &evaluation.RunConfig{
			Verbose:    true,
			OutputFile: filepath.Join(tempDir, "tracing_results.json"),
			Parallel:   false,
			MaxWorkers: 1,
			Timeout:    30 * time.Second,
		}

		runner := evaluation.NewRunner()
		results, err := runner.Run(ctx, mockModel, testDataset, evaluatorsList, runConfig)
		if err != nil {
			t.Fatalf("Tracing evaluation failed: %v", err)
		}

		validateEvaluationResults(t, results, len(testDataset.TestCases), len(evaluatorsList))

		t.Log("Tracing integration test completed successfully")
	*/
}

// Helper functions

func createTestDataset(t *testing.T, tempDir string) *evaluation.Dataset {
	return &evaluation.Dataset{
		Name: "integration-test-dataset",
		TestCases: []evaluation.TestCase{
			{
				ID:             "test-1",
				Input:          "What is JSON?",
				ExpectedOutput: `{"definition": "JavaScript Object Notation"}`,
				Context:        map[string]interface{}{"domain": "technical"},
				Metadata:       map[string]interface{}{"category": "tech"},
			},
			{
				ID:             "test-2",
				Input:          "Calculate 2+2",
				ExpectedOutput: "4",
				Context:        map[string]interface{}{"domain": "math"},
				Metadata:       map[string]interface{}{"category": "math"},
			},
			{
				ID:             "test-3",
				Input:          "Status check",
				ExpectedOutput: "System is running successfully",
				Context:        map[string]interface{}{"domain": "monitoring"},
				Metadata:       map[string]interface{}{"category": "status"},
			},
		},
		Metadata: map[string]interface{}{
			"description": "Test dataset for integration testing",
			"version":     "1.0.0",
			"format":      "manual",
			"created_at":  time.Now().Format(time.RFC3339),
			"test_count":  3,
		},
	}
}

func createLargeTestDataset(t *testing.T, tempDir string, count int) *evaluation.Dataset {
	testCases := make([]evaluation.TestCase, count)

	for i := 0; i < count; i++ {
		testCases[i] = evaluation.TestCase{
			ID:             fmt.Sprintf("test-%d", i),
			Input:          fmt.Sprintf("Test input %d", i),
			ExpectedOutput: fmt.Sprintf(`{"result": %d, "status": "success"}`, i),
			Context:        map[string]interface{}{"index": i % 10},
			Metadata:       map[string]interface{}{"index": i},
		}
	}

	return &evaluation.Dataset{
		Name:      "large-test-dataset",
		TestCases: testCases,
		Metadata: map[string]interface{}{
			"description": "Large dataset for concurrency testing",
			"version":     "1.0.0",
			"format":      "generated",
			"created_at":  time.Now().Format(time.RFC3339),
			"test_count":  count,
		},
	}
}

func createJSONLDataset(t *testing.T, path string) {
	testCases := []map[string]interface{}{
		{
			"input":           "What is AI?",
			"expected_output": "Artificial Intelligence",
			"context":         map[string]interface{}{"domain": "technology"},
		},
		{
			"input":           "Calculate square root of 16",
			"expected_output": "4",
			"context":         map[string]interface{}{"domain": "mathematics"},
		},
		{
			"input":           "Status report",
			"expected_output": "All systems operational",
			"context":         map[string]interface{}{"domain": "monitoring"},
		},
	}

	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("Failed to create JSONL file: %v", err)
	}
	defer file.Close()

	for _, tc := range testCases {
		data, err := json.Marshal(tc)
		if err != nil {
			t.Fatalf("Failed to marshal test case: %v", err)
		}
		fmt.Fprintln(file, string(data))
	}
}

func createCSVDataset(t *testing.T, path string) {
	csvContent := `input,expected_output,context
"What is ML?","Machine Learning","technology"
"What is 5*5?","25","mathematics"`

	if err := os.WriteFile(path, []byte(csvContent), 0o644); err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}
}

func validateEvaluationResults(t *testing.T, results *evaluation.Run, expectedTestCases, expectedEvaluators int) {
	if results == nil {
		t.Fatal("Results are nil")
	}

	if len(results.Results) != expectedTestCases {
		t.Errorf("Expected %d test case results, got %d", expectedTestCases, len(results.Results))
	}

	totalEvaluations := 0
	for _, tcResult := range results.Results {
		totalEvaluations += len(tcResult.EvaluatorScores)

		if len(tcResult.EvaluatorScores) != expectedEvaluators {
			t.Errorf("Expected %d evaluation results per test case, got %d",
				expectedEvaluators, len(tcResult.EvaluatorScores))
		}
	}

	expectedTotal := expectedTestCases * expectedEvaluators
	if totalEvaluations != expectedTotal {
		t.Errorf("Expected %d total evaluations, got %d", expectedTotal, totalEvaluations)
	}

	duration := results.EndTime.Sub(results.StartTime)
	if duration <= 0 {
		t.Error("Expected positive duration")
	}

	// Calculate average score across all evaluators
	var totalScore float64
	var scoreCount int
	for _, scores := range results.Summary.AverageScores {
		totalScore += scores
		scoreCount++
	}
	if scoreCount > 0 {
		avgScore := totalScore / float64(scoreCount)
		if avgScore < 0 || avgScore > 1 {
			t.Errorf("Average score %f is out of range [0,1]", avgScore)
		}
	}
}

func validateOutputFile(t *testing.T, path string, expectedResults *evaluation.Run) {
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	var fileResults evaluation.Run
	if err := json.Unmarshal(data, &fileResults); err != nil {
		t.Fatalf("Failed to unmarshal output file: %v", err)
	}

	if len(fileResults.Results) != len(expectedResults.Results) {
		t.Errorf("Output file has %d test case results, expected %d",
			len(fileResults.Results), len(expectedResults.Results))
	}
}

// Helper function for MockModel

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			len(s) > len(substr)*2 && s[len(s)/2-len(substr)/2:len(s)/2+len(substr)/2+len(substr)%2] == substr))
}
