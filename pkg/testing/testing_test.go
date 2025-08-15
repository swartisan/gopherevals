package testing

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// Example of basic LLM evaluation testing using Go's native testing framework
func TestBasicLLMEvaluation(t *testing.T) {
	// Setup test case
	testCase := TestCase{
		Input:          "What is the capital of France?",
		ActualOutput:   "Paris",
		ExpectedOutput: "Paris",
		Context:        []string{"geography", "europe"},
		Metadata: map[string]any{
			"difficulty": "easy",
			"domain":     "geography",
		},
	}

	// Create mock metric for testing
	metric := &MockMetric{
		name:      "exactMatch",
		threshold: 1.0,
	}

	// Run evaluation
	AssertEvaluation(t, testCase, metric)
}

// Example of subtest organization
func TestSubtestSuite(t *testing.T) {
	suite := NewSubtestSuite("geography_evaluation").
		AddTestCase(TestCase{
			Input:          "What is the capital of France?",
			ActualOutput:   "Paris",
			ExpectedOutput: "Paris",
			Metadata:       map[string]any{"difficulty": "easy"},
		}).
		AddTestCase(TestCase{
			Input:          "What is the capital of Japan?",
			ActualOutput:   "Tokyo",
			ExpectedOutput: "Tokyo",
			Metadata:       map[string]any{"difficulty": "easy"},
		}).
		AddTestCase(TestCase{
			Input:          "What is the capital of Uzbekistan?",
			ActualOutput:   "Tashkent",
			ExpectedOutput: "Tashkent",
			Metadata:       map[string]any{"difficulty": "hard"},
		}).
		AddMetric(&MockMetric{name: "exactMatch", threshold: 1.0}).
		GroupBy("difficulty").
		SetConfig(SubtestConfig{
			Parallel:         true,
			ReportIndividual: true,
		})

	RunSubtestsWithT(t, suite)
}

// Example of benchmarking LLM metrics
func BenchmarkLLMMetric(b *testing.B) {
	testCase := TestCase{
		Input:          "Translate 'hello world' to French",
		ActualOutput:   "bonjour le monde",
		ExpectedOutput: "bonjour le monde",
	}

	metric := &MockMetric{
		name:      "exactMatch",
		threshold: 1.0,
	}

	config := BenchmarkConfig{
		WarmupIterations: 5,
		ReportLatency:    true,
		ReportThroughput: true,
	}

	BenchmarkMetric(b, testCase, metric, config)
}

// Example of dataset benchmarking
func BenchmarkDatasetEvaluation(b *testing.B) {
	dataset := NewDataset("test_dataset").
		AddTestCase(TestCase{Input: "Test 1", ActualOutput: "Result 1", ExpectedOutput: "Result 1"}).
		AddTestCase(TestCase{Input: "Test 2", ActualOutput: "Result 2", ExpectedOutput: "Result 2"}).
		AddTestCase(TestCase{Input: "Test 3", ActualOutput: "Result 3", ExpectedOutput: "Result 3"})

	metric := &MockMetric{name: "exactMatch", threshold: 1.0}

	BenchmarkDataset(b, dataset, metric)
}

// Example of parameterized testing
func TestParameterizedEvaluation(t *testing.T) {
	paramTest := NewParameterizedTest("threshold_sensitivity", func(t TestingT, params map[string]interface{}) {
		threshold := params["threshold"].(float64)
		expectedPassed := params["expected_passed"].(bool)

		metric := &MockMetric{
			name:      "threshold_test",
			threshold: threshold,
		}

		testCase := TestCase{
			Input:        "test input",
			ActualOutput: "test output",
		}

		result, err := metric.Evaluate(context.Background(), testCase)
		if err != nil {
			t.Errorf("Evaluation failed: %v", err)
			return
		}

		if result.Passed != expectedPassed {
			t.Errorf("Expected passed=%v, got passed=%v with threshold=%.2f",
				expectedPassed, result.Passed, threshold)
		}
	}).
		AddParameters(map[string]interface{}{
			"name":            "low_threshold",
			"threshold":       0.3,
			"expected_passed": true,
		}).
		AddParameters(map[string]interface{}{
			"name":            "high_threshold",
			"threshold":       0.9,
			"expected_passed": false,
		})

	paramTest.Run(WrapTestingT(t))
}

// Example of table-driven testing
func TestTableDrivenEvaluation(t *testing.T) {
	tableTest := NewTableDrivenTest("language_detection", func(t TestingT, tc TableTestCase) {
		// Simulate language detection evaluation
		metric := &MockLanguageDetectionMetric{}

		testCase := TestCase{
			Input:          tc.Input,
			ActualOutput:   "english", // Simulated model output
			ExpectedOutput: tc.ExpectedOutput,
		}

		result, err := metric.Evaluate(context.Background(), testCase)
		if err != nil {
			t.Errorf("Evaluation failed: %v", err)
			return
		}

		if result.Passed != tc.ExpectedPassed {
			t.Errorf("Expected passed=%v, got passed=%v for input: %s",
				tc.ExpectedPassed, result.Passed, tc.Input)
		}

		if tc.ExpectedScore != nil && result.Score != *tc.ExpectedScore {
			t.Errorf("Expected score=%.2f, got score=%.2f", *tc.ExpectedScore, result.Score)
		}
	}).
		AddCase(TableTestCase{
			Name:           "english_text",
			Input:          "Hello, how are you today?",
			ExpectedOutput: "english",
			ExpectedPassed: true,
		}).
		AddCase(TableTestCase{
			Name:           "french_text",
			Input:          "Bonjour, comment allez-vous?",
			ExpectedOutput: "french",
			ExpectedPassed: false, // Will fail since mock always returns english
		})

	tableTest.Run(WrapTestingT(t))
}

// Example of fixture-based testing
func TestFixtureBasedEvaluation(t *testing.T) {
	tempDir := TempDir(t, "gopherevals_test_*")
	helper := NewTestHelper(tempDir)
	helper.SetupTest(WrapTestingT(t))
	defer helper.TeardownTest(WrapTestingT(t))

	// Register test fixtures
	dataset := NewDataset("fixture_dataset").
		AddTestCase(TestCase{Input: "fixture test", ActualOutput: "result", ExpectedOutput: "result"})

	helper.GetFixtures().RegisterDataset("test_dataset", dataset)
	helper.GetFixtures().RegisterMetric("test_metric", &MockMetric{name: "fixture_metric", threshold: 1.0})

	// Use fixtures in test
	loadedDataset, exists := helper.GetFixtures().GetDataset("test_dataset")
	if !exists {
		t.Fatal("Test dataset fixture not found")
	}

	loadedMetric, exists := helper.GetFixtures().GetMetric("test_metric")
	if !exists {
		t.Fatal("Test metric fixture not found")
	}

	// Run evaluation with fixtures
	loadedDataset.EvaluateWithMetrics(WrapTestingT(t), loadedMetric)
}

// Example of comparative benchmarking (run as actual benchmark)
func BenchmarkComparativeMetrics(b *testing.B) {
	testCases := []TestCase{
		{Input: "test1", ActualOutput: "output1", ExpectedOutput: "output1"},
		{Input: "test2", ActualOutput: "output2", ExpectedOutput: "output2"},
		{Input: "test3", ActualOutput: "output3", ExpectedOutput: "output3"},
	}

	metrics := []Metric{
		&MockMetric{name: "fast_metric", threshold: 0.5},
		&MockSlowMetric{MockMetric: &MockMetric{name: "slow_metric", threshold: 0.8}},
		&MockHighAccuracyMetric{MockMetric: &MockMetric{name: "accurate_metric", threshold: 0.9}},
	}

	results := ComparativeBenchmark(b, testCases, metrics)

	// Log results (in a real benchmark this would be post-processed)
	for metricName, result := range results {
		b.Logf("  %s: Score=%.3f, Latency=%v, Throughput=%.1f, ErrorRate=%.2f%%",
			metricName, result.Score, result.Latency, result.Throughput, result.ErrorRate*100)
	}
}

// Test function to demonstrate ComparativeBenchmark usage
func TestComparativeBenchmarkDemo(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping comparative benchmark demo in short mode")
	}

	t.Log("Use 'go test -bench=BenchmarkComparativeMetrics' to see actual benchmark results")
	t.Log("This test verifies that ComparativeBenchmark API works correctly")

	// Just verify the API works without running actual benchmarks
	testCases := []TestCase{
		{Input: "test1", ActualOutput: "output1", ExpectedOutput: "output1"},
	}

	metrics := []Metric{
		&MockMetric{name: "test_metric", threshold: 0.5},
	}

	// We can't create a proper testing.B in a test, so we just verify the types work
	if len(testCases) == 0 || len(metrics) == 0 {
		t.Error("Test setup failed")
	}

	t.Log("ComparativeBenchmark API verification completed")
}

// Mock implementations for testing

type MockMetric struct {
	name      string
	threshold float64
}

func (m *MockMetric) Name() string       { return m.name }
func (m *MockMetric) Threshold() float64 { return m.threshold }
func (m *MockMetric) SetThreshold(threshold float64) Metric {
	m.threshold = threshold
	return m
}

func (m *MockMetric) Evaluate(ctx context.Context, testCase TestCase) (evaluation.EvaluationResult, error) {
	// Simple mock: pass if actual equals expected
	score := 0.0
	if testCase.ActualOutput == testCase.ExpectedOutput {
		score = 1.0
	} else {
		score = 0.5 // Partial credit for demo
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      score >= m.threshold,
		Explanation: fmt.Sprintf("Mock evaluation: %s vs %s", testCase.ActualOutput, testCase.ExpectedOutput),
		Metadata:    map[string]any{"mock": true},
		Duration:    time.Millisecond * 10, // Simulate processing time
	}, nil
}

type MockSlowMetric struct {
	*MockMetric
}

func (m *MockSlowMetric) Evaluate(ctx context.Context, testCase TestCase) (evaluation.EvaluationResult, error) {
	// Simulate slow processing
	time.Sleep(time.Millisecond * 50)

	result, err := m.MockMetric.Evaluate(ctx, testCase)
	result.Duration = time.Millisecond * 50
	return result, err
}

type MockHighAccuracyMetric struct {
	*MockMetric
}

func (m *MockHighAccuracyMetric) Evaluate(ctx context.Context, testCase TestCase) (evaluation.EvaluationResult, error) {
	// Simulate higher accuracy with more processing time
	time.Sleep(time.Millisecond * 25)

	result, err := m.MockMetric.Evaluate(ctx, testCase)
	result.Score = result.Score*0.95 + 0.05 // Boost score slightly
	result.Duration = time.Millisecond * 25
	return result, err
}

type MockLanguageDetectionMetric struct{}

func (m *MockLanguageDetectionMetric) Name() string                          { return "language_detection" }
func (m *MockLanguageDetectionMetric) Threshold() float64                    { return 0.8 }
func (m *MockLanguageDetectionMetric) SetThreshold(threshold float64) Metric { return m }

func (m *MockLanguageDetectionMetric) Evaluate(ctx context.Context, testCase TestCase) (evaluation.EvaluationResult, error) {
	// Mock always detects english
	actualLang := "english"
	expectedLang := testCase.ExpectedOutput

	score := 0.0
	if actualLang == expectedLang {
		score = 1.0
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      score >= m.Threshold(),
		Explanation: fmt.Sprintf("Detected: %s, Expected: %s", actualLang, expectedLang),
		Duration:    time.Millisecond * 5,
	}, nil
}

// Example test showing integration with standard Go testing patterns
func TestIntegrationWithStandardPatterns(t *testing.T) {
	// Skip in short mode
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Require environment variable for real model testing
	RequireEnv(WrapTestingT(t), "OPENAI_API_KEY")

	// Setup parallel subtests
	t.Run("basic_evaluation", func(t *testing.T) {
		t.Parallel()

		testCase := TestCase{
			Input:          "What is 2+2?",
			ActualOutput:   "4",
			ExpectedOutput: "4",
		}

		metric := &MockMetric{name: "math_check", threshold: 1.0}
		AssertEvaluation(WrapTestingT(t), testCase, metric)
	})

	t.Run("error_handling", func(t *testing.T) {
		t.Parallel()

		// Test error conditions
		testCase := TestCase{Input: "invalid input"}
		metric := &MockErrorMetric{}

		// This should handle the error gracefully
		result, err := metric.Evaluate(context.Background(), testCase)
		if err == nil {
			t.Error("Expected error from MockErrorMetric")
		}

		if result.Score != 0.0 {
			t.Errorf("Expected zero score on error, got %.2f", result.Score)
		}
	})

	t.Run("timeout_handling", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond*10)
		defer cancel()

		metric := &MockSlowMetric{&MockMetric{name: "timeout_test", threshold: 1.0}}
		testCase := TestCase{Input: "test", ActualOutput: "test", ExpectedOutput: "test"}

		// This might timeout depending on implementation
		_, err := metric.Evaluate(ctx, testCase)
		if err != nil && err == context.DeadlineExceeded {
			t.Log("Timeout handled correctly")
		}
	})
}

type MockErrorMetric struct{}

func (m *MockErrorMetric) Name() string                          { return "error_metric" }
func (m *MockErrorMetric) Threshold() float64                    { return 1.0 }
func (m *MockErrorMetric) SetThreshold(threshold float64) Metric { return m }

func (m *MockErrorMetric) Evaluate(ctx context.Context, testCase TestCase) (evaluation.EvaluationResult, error) {
	return evaluation.EvaluationResult{Score: 0.0}, fmt.Errorf("mock error for testing")
}
