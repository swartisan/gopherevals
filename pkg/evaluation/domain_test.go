package evaluation

import (
	"encoding/json"
	"testing"
	"time"
)

func TestMessage(t *testing.T) {
	msg := Message{
		Role:    "user",
		Content: "Hello, how can you help me today?",
	}

	// Test JSON marshaling
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Failed to marshal Message: %v", err)
	}

	// Test JSON unmarshaling
	var decoded Message
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal Message: %v", err)
	}

	if decoded.Role != msg.Role {
		t.Errorf("Expected role %s, got %s", msg.Role, decoded.Role)
	}

	if decoded.Content != msg.Content {
		t.Errorf("Expected content %s, got %s", msg.Content, decoded.Content)
	}
}

func TestModelInfo(t *testing.T) {
	info := ModelInfo{
		Provider:     "openai",
		Name:         "gpt-4",
		Type:         "chat",
		MaxTokens:    8192,
		Capabilities: []string{"chat", "completion", "function_calling"},
	}

	// Test JSON marshaling
	data, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("Failed to marshal ModelInfo: %v", err)
	}

	// Test JSON unmarshaling
	var decoded ModelInfo
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal ModelInfo: %v", err)
	}

	if decoded.Provider != info.Provider {
		t.Errorf("Expected provider %s, got %s", info.Provider, decoded.Provider)
	}

	if decoded.Name != info.Name {
		t.Errorf("Expected name %s, got %s", info.Name, decoded.Name)
	}

	if len(decoded.Capabilities) != len(info.Capabilities) {
		t.Errorf("Expected %d capabilities, got %d", len(info.Capabilities), len(decoded.Capabilities))
	}
}

func TestEvaluationResult(t *testing.T) {
	result := EvaluationResult{
		Score:       0.85,
		Passed:      true,
		Explanation: "Test passed with high score",
		Metadata:    map[string]any{"confidence": 0.9, "category": "accuracy"},
		Duration:    time.Millisecond * 250,
	}

	// Test JSON marshaling
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal EvaluationResult: %v", err)
	}

	// Test JSON unmarshaling
	var decoded EvaluationResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal EvaluationResult: %v", err)
	}

	if decoded.Score != result.Score {
		t.Errorf("Expected score %f, got %f", result.Score, decoded.Score)
	}

	if decoded.Passed != result.Passed {
		t.Errorf("Expected passed %t, got %t", result.Passed, decoded.Passed)
	}

	if decoded.Explanation != result.Explanation {
		t.Errorf("Expected explanation %s, got %s", result.Explanation, decoded.Explanation)
	}
}

func TestTestCase(t *testing.T) {
	testCase := TestCase{
		ID:             "test_001",
		Input:          "What is the capital of France?",
		ExpectedOutput: "Paris",
		Context:        map[string]any{"domain": "geography", "difficulty": "easy"},
		Metadata:       map[string]any{"source": "wikipedia", "verified": true},
	}

	// Test JSON marshaling
	data, err := json.Marshal(testCase)
	if err != nil {
		t.Fatalf("Failed to marshal TestCase: %v", err)
	}

	// Test JSON unmarshaling
	var decoded TestCase
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal TestCase: %v", err)
	}

	if decoded.ID != testCase.ID {
		t.Errorf("Expected ID %s, got %s", testCase.ID, decoded.ID)
	}

	if decoded.Input != testCase.Input {
		t.Errorf("Expected input %s, got %s", testCase.Input, decoded.Input)
	}

	if decoded.ExpectedOutput != testCase.ExpectedOutput {
		t.Errorf("Expected output %s, got %s", testCase.ExpectedOutput, decoded.ExpectedOutput)
	}
}

func TestTestResult(t *testing.T) {
	evaluatorScores := map[string]EvaluationResult{
		"accuracy": {
			Score:       0.9,
			Passed:      true,
			Explanation: "High accuracy",
			Duration:    time.Millisecond * 100,
		},
		"relevance": {
			Score:       0.8,
			Passed:      true,
			Explanation: "Good relevance",
			Duration:    time.Millisecond * 150,
		},
	}

	result := TestResult{
		TestCaseID:      "test_001",
		Input:           "What is the capital of France?",
		Output:          "The capital of France is Paris.",
		ExpectedOutput:  "Paris",
		EvaluatorScores: evaluatorScores,
		Metadata:        map[string]any{"model": "gpt-4"},
		ExecutionTime:   time.Second * 2,
	}

	// Test JSON marshaling
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal TestResult: %v", err)
	}

	// Test JSON unmarshaling
	var decoded TestResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal TestResult: %v", err)
	}

	if decoded.TestCaseID != result.TestCaseID {
		t.Errorf("Expected test case ID %s, got %s", result.TestCaseID, decoded.TestCaseID)
	}

	if len(decoded.EvaluatorScores) != len(result.EvaluatorScores) {
		t.Errorf("Expected %d evaluator scores, got %d", len(result.EvaluatorScores), len(decoded.EvaluatorScores))
	}

	// Check specific evaluator score
	if accuracy, ok := decoded.EvaluatorScores["accuracy"]; ok {
		if accuracy.Score != 0.9 {
			t.Errorf("Expected accuracy score 0.9, got %f", accuracy.Score)
		}
	} else {
		t.Error("Expected accuracy evaluator score to exist")
	}
}

func TestSummary(t *testing.T) {
	summary := Summary{
		TotalTestCases:     100,
		PassedTestCases:    85,
		FailedTestCases:    15,
		ErrorCount:         3,
		AverageScores:      map[string]float64{"accuracy": 0.82, "relevance": 0.78},
		TotalExecutionTime: time.Minute * 5,
		PassRate:           0.85,
	}

	// Test JSON marshaling
	data, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("Failed to marshal Summary: %v", err)
	}

	// Test JSON unmarshaling
	var decoded Summary
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal Summary: %v", err)
	}

	if decoded.TotalTestCases != summary.TotalTestCases {
		t.Errorf("Expected total test cases %d, got %d", summary.TotalTestCases, decoded.TotalTestCases)
	}

	if decoded.PassRate != summary.PassRate {
		t.Errorf("Expected pass rate %f, got %f", summary.PassRate, decoded.PassRate)
	}

	if decoded.AverageScores["accuracy"] != summary.AverageScores["accuracy"] {
		t.Errorf("Expected accuracy score %f, got %f",
			summary.AverageScores["accuracy"], decoded.AverageScores["accuracy"])
	}
}

func TestRun(t *testing.T) {
	now := time.Now()
	testResults := []TestResult{
		{
			TestCaseID:    "test_001",
			Input:         "Test input 1",
			Output:        "Test output 1",
			ExecutionTime: time.Millisecond * 100,
		},
		{
			TestCaseID:    "test_002",
			Input:         "Test input 2",
			Output:        "Test output 2",
			ExecutionTime: time.Millisecond * 150,
		},
	}

	summary := Summary{
		TotalTestCases:  2,
		PassedTestCases: 2,
		FailedTestCases: 0,
		PassRate:        1.0,
	}

	run := Run{
		ID:          "run_123",
		DatasetName: "test_dataset",
		ModelName:   "gpt-4",
		StartTime:   now,
		EndTime:     now.Add(time.Minute),
		Results:     testResults,
		Summary:     summary,
		Config:      map[string]any{"temperature": 0.7, "max_tokens": 1000},
	}

	// Test JSON marshaling
	data, err := json.Marshal(run)
	if err != nil {
		t.Fatalf("Failed to marshal Run: %v", err)
	}

	// Test JSON unmarshaling
	var decoded Run
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal Run: %v", err)
	}

	if decoded.ID != run.ID {
		t.Errorf("Expected ID %s, got %s", run.ID, decoded.ID)
	}

	if decoded.DatasetName != run.DatasetName {
		t.Errorf("Expected dataset name %s, got %s", run.DatasetName, decoded.DatasetName)
	}

	if len(decoded.Results) != len(run.Results) {
		t.Errorf("Expected %d results, got %d", len(run.Results), len(decoded.Results))
	}
}

func TestDataset(t *testing.T) {
	testCases := []TestCase{
		{ID: "test_001", Input: "Input 1", ExpectedOutput: "Output 1"},
		{ID: "test_002", Input: "Input 2", ExpectedOutput: "Output 2"},
	}

	dataset := Dataset{
		Name:      "sample_dataset",
		TestCases: testCases,
		Metadata:  map[string]any{"version": "1.0", "created_by": "test"},
	}

	// Test JSON marshaling
	data, err := json.Marshal(dataset)
	if err != nil {
		t.Fatalf("Failed to marshal Dataset: %v", err)
	}

	// Test JSON unmarshaling
	var decoded Dataset
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal Dataset: %v", err)
	}

	if decoded.Name != dataset.Name {
		t.Errorf("Expected name %s, got %s", dataset.Name, decoded.Name)
	}

	if len(decoded.TestCases) != len(dataset.TestCases) {
		t.Errorf("Expected %d test cases, got %d", len(dataset.TestCases), len(decoded.TestCases))
	}
}

func TestConfig(t *testing.T) {
	config := Config{
		Model: ModelConfig{
			Provider: "openai",
			Name:     "gpt-4",
			Config:   map[string]any{"temperature": 0.7},
		},
		Dataset: DatasetConfig{
			Path:   "test_data.jsonl",
			Format: "jsonl",
		},
		Evaluators: []EvaluatorConfig{
			{Name: "accuracy", Config: map[string]any{"threshold": 0.8}},
			{Name: "relevance", Config: map[string]any{"threshold": 0.7}},
		},
		Output: OutputConfig{
			Console: true,
			File:    "results.json",
			Format:  "json",
		},
		Tracing: TracingConfig{
			Enabled:      true,
			ServiceName:  "gopherevals",
			Endpoint:     "http://localhost:4317",
			ExporterType: "otlp",
		},
		Execution: ExecutionConfig{
			Parallel:   true,
			MaxWorkers: 4,
			Timeout:    time.Minute * 10,
			FailFast:   false,
		},
	}

	// Test JSON marshaling
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("Failed to marshal Config: %v", err)
	}

	// Test JSON unmarshaling
	var decoded Config
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal Config: %v", err)
	}

	if decoded.Model.Provider != config.Model.Provider {
		t.Errorf("Expected model provider %s, got %s", config.Model.Provider, decoded.Model.Provider)
	}

	if decoded.Dataset.Format != config.Dataset.Format {
		t.Errorf("Expected dataset format %s, got %s", config.Dataset.Format, decoded.Dataset.Format)
	}

	if len(decoded.Evaluators) != len(config.Evaluators) {
		t.Errorf("Expected %d evaluators, got %d", len(config.Evaluators), len(decoded.Evaluators))
	}

	if decoded.Tracing.Enabled != config.Tracing.Enabled {
		t.Errorf("Expected tracing enabled %t, got %t", config.Tracing.Enabled, decoded.Tracing.Enabled)
	}

	if decoded.Execution.MaxWorkers != config.Execution.MaxWorkers {
		t.Errorf("Expected max workers %d, got %d", config.Execution.MaxWorkers, decoded.Execution.MaxWorkers)
	}
}

// Test edge cases
func TestEvaluationResultEdgeCases(t *testing.T) {
	// Test zero values
	result := EvaluationResult{}
	if result.Score != 0.0 {
		t.Errorf("Expected zero score, got %f", result.Score)
	}
	if result.Passed {
		t.Errorf("Expected false passed, got %t", result.Passed)
	}

	// Test nil metadata
	result.Metadata = nil
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal EvaluationResult with nil metadata: %v", err)
	}

	var decoded EvaluationResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal EvaluationResult with nil metadata: %v", err)
	}
}

func TestSummaryCalculations(t *testing.T) {
	summary := Summary{
		TotalTestCases:  100,
		PassedTestCases: 80,
		FailedTestCases: 20,
	}

	// Test that passed + failed = total
	if summary.PassedTestCases+summary.FailedTestCases != summary.TotalTestCases {
		t.Errorf("Inconsistent test case counts: passed(%d) + failed(%d) != total(%d)",
			summary.PassedTestCases, summary.FailedTestCases, summary.TotalTestCases)
	}

	// Test pass rate calculation
	expectedPassRate := float64(summary.PassedTestCases) / float64(summary.TotalTestCases)
	if summary.PassRate != 0 && summary.PassRate != expectedPassRate {
		t.Errorf("Expected pass rate %f, got %f", expectedPassRate, summary.PassRate)
	}
}
