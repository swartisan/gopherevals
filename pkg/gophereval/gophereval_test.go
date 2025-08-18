package gophereval

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLLMTestCase(t *testing.T) {
	testCase := LLMTestCase{
		Input:          "What is the capital of France?",
		ActualOutput:   "The capital of France is Paris.",
		ExpectedOutput: "Paris",
		Context:        []string{"France is a country in Europe"},
		RetrievalScore: 0.85,
		Metadata:       map[string]interface{}{"category": "geography"},
	}

	assert.Equal(t, "What is the capital of France?", testCase.Input)
	assert.Equal(t, "The capital of France is Paris.", testCase.ActualOutput)
	assert.Equal(t, "Paris", testCase.ExpectedOutput)
	assert.Len(t, testCase.Context, 1)
	assert.Equal(t, "France is a country in Europe", testCase.Context[0])
	assert.Equal(t, 0.85, testCase.RetrievalScore)
	assert.Equal(t, "geography", testCase.Metadata["category"])
}

func TestEvaluationResult(t *testing.T) {
	result := EvaluationResult{
		Score:       0.85,
		Passed:      true,
		Explanation: "Test passed successfully",
		Duration:    100 * time.Millisecond,
		Metadata: map[string]interface{}{
			"precision": 0.9,
			"recall":    0.8,
		},
	}

	assert.Equal(t, 0.85, result.Score)
	assert.True(t, result.Passed)
	assert.Equal(t, "Test passed successfully", result.Explanation)
	assert.Equal(t, 100*time.Millisecond, result.Duration)
	assert.Equal(t, 0.9, result.Metadata["precision"])
	assert.Equal(t, 0.8, result.Metadata["recall"])
}

func TestDataset(t *testing.T) {
	testCases := []LLMTestCase{
		{
			Input:          "Question 1",
			ActualOutput:   "Answer 1",
			ExpectedOutput: "Expected 1",
		},
		{
			Input:          "Question 2",
			ActualOutput:   "Answer 2",
			ExpectedOutput: "Expected 2",
		},
	}

	dataset := Dataset{
		TestCases: testCases,
	}

	assert.Len(t, dataset.TestCases, 2)
	assert.Equal(t, "Question 1", dataset.TestCases[0].Input)
	assert.Equal(t, "Question 2", dataset.TestCases[1].Input)
}

func TestSummary(t *testing.T) {
	summary := Summary{
		TotalCases:   10,
		PassedCases:  8,
		FailedCases:  2,
		PassRate:     0.8,
		AverageScore: 0.85,
	}

	assert.Equal(t, 10, summary.TotalCases)
	assert.Equal(t, 8, summary.PassedCases)
	assert.Equal(t, 2, summary.FailedCases)
	assert.Equal(t, 0.8, summary.PassRate)
	assert.Equal(t, 0.85, summary.AverageScore)
}

func TestBaseMetric(t *testing.T) {
	metric := NewBaseMetric("test_metric", 0.7)

	assert.Equal(t, "test_metric", metric.Name())
	assert.Equal(t, 0.7, metric.Threshold())

	// Test setting threshold
	metric.SetThreshold(0.8)
	assert.Equal(t, 0.8, metric.Threshold())
}

func TestQuickMeasure(t *testing.T) {
	// Create a mock metric that always passes
	mockMetric := &MockMetric{
		name:        "mock_metric",
		score:       0.9,
		passed:      true,
		explanation: "Mock metric passed",
	}

	testCase := LLMTestCase{
		Input:          "Test input",
		ActualOutput:   "Test output",
		ExpectedOutput: "Expected output",
	}

	ctx := context.Background()
	result, err := QuickMeasure(ctx, testCase, mockMetric)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 0.9, result.Score)
	assert.True(t, result.Passed)
	assert.Equal(t, "Mock metric passed", result.Explanation)
}

func TestEvaluate(t *testing.T) {
	// Create mock metrics
	metric1 := &MockMetric{
		name:        "metric1",
		score:       0.8,
		passed:      true,
		explanation: "Metric 1 passed",
	}

	metric2 := &MockMetric{
		name:        "metric2",
		score:       0.6,
		passed:      false,
		explanation: "Metric 2 failed",
	}

	dataset := Dataset{
		TestCases: []LLMTestCase{
			{
				Input:          "Question 1",
				ActualOutput:   "Answer 1",
				ExpectedOutput: "Expected 1",
			},
			{
				Input:          "Question 2",
				ActualOutput:   "Answer 2",
				ExpectedOutput: "Expected 2",
			},
		},
	}

	ctx := context.Background()
	summary, err := Evaluate(ctx, dataset, metric1, metric2)
	require.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Equal(t, 2, summary.TotalCases)
	assert.InDelta(t, 0.7, summary.AverageScore, 0.01) // (0.8 + 0.6) / 2
}

func TestAssertTest_Success(t *testing.T) {
	mockMetric := &MockMetric{
		name:        "passing_metric",
		score:       0.9,
		passed:      true,
		explanation: "Test passed",
	}

	testCase := LLMTestCase{
		Input:          "Test input",
		ActualOutput:   "Test output",
		ExpectedOutput: "Expected output",
	}

	// This should not panic or fail
	AssertTest(t, testCase, mockMetric)
}

func TestAssertTest_Failure(t *testing.T) {
	// Create a mock testing.T to capture failures
	mockT := &MockTestingT{}

	failingMetric := &MockMetric{
		name:        "failing_metric",
		score:       0.3,
		passed:      false,
		explanation: "Test failed",
	}

	testCase := LLMTestCase{
		Input:          "Test input",
		ActualOutput:   "Test output",
		ExpectedOutput: "Expected output",
	}

	AssertTest(mockT, testCase, failingMetric)

	// Verify that the test was marked as failed
	assert.True(t, mockT.failed)
	assert.Contains(t, mockT.errorMessage, "failing_metric")
	assert.Contains(t, mockT.errorMessage, "Test failed")
}

// Mock implementations for testing

type MockMetric struct {
	name        string
	score       float64
	passed      bool
	explanation string
	shouldErr   bool
	err         error
	threshold   float64
}

func (m *MockMetric) Name() string {
	return m.name
}

func (m *MockMetric) SetThreshold(threshold float64) Metric {
	m.threshold = threshold
	return m
}

func (m *MockMetric) Threshold() float64 {
	return m.threshold
}

func (m *MockMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	if m.shouldErr {
		return EvaluationResult{}, m.err
	}

	return EvaluationResult{
		Score:       m.score,
		Passed:      m.passed,
		Explanation: m.explanation,
		Duration:    10 * time.Millisecond,
		Metadata: map[string]interface{}{
			"raw_score": m.score,
		},
	}, nil
}

type MockTestingT struct {
	failed       bool
	errorMessage string
}

func (m *MockTestingT) Helper() {}

func (m *MockTestingT) Errorf(format string, args ...interface{}) {
	m.failed = true
	m.errorMessage = fmt.Sprintf(format, args...)
}

func (m *MockTestingT) Logf(format string, args ...interface{}) {
	// Implement for TestingT interface
}

func (m *MockTestingT) FailNow() {
	m.failed = true
}

func (m *MockTestingT) Fatalf(format string, args ...interface{}) {
	m.failed = true
	m.errorMessage = fmt.Sprintf(format, args...)
	m.FailNow()
}

func TestLLMTestCase_Validation(t *testing.T) {
	// Test empty test case
	emptyCase := LLMTestCase{}
	assert.Empty(t, emptyCase.Input)
	assert.Empty(t, emptyCase.ActualOutput)

	// Test minimal valid test case
	minimalCase := LLMTestCase{
		Input:        "Question",
		ActualOutput: "Answer",
	}
	assert.Equal(t, "Question", minimalCase.Input)
	assert.Equal(t, "Answer", minimalCase.ActualOutput)
	assert.Empty(t, minimalCase.ExpectedOutput)
	assert.Empty(t, minimalCase.Context)
}

func TestDataset_Empty(t *testing.T) {
	emptyDataset := Dataset{}
	assert.Empty(t, emptyDataset.TestCases)

	ctx := context.Background()
	summary, err := Evaluate(ctx, emptyDataset)
	require.NoError(t, err)
	assert.Equal(t, 0, summary.TotalCases)
}

func TestQuickMeasure_NoMetrics(t *testing.T) {
	testCase := LLMTestCase{
		Input:        "Test",
		ActualOutput: "Output",
	}

	ctx := context.Background()
	result, err := QuickMeasure(ctx, testCase)
	require.NoError(t, err)
	assert.Equal(t, 1.0, result.Score) // No metrics should return perfect score
	assert.True(t, result.Passed)
}

func TestEvaluate_NoMetrics(t *testing.T) {
	dataset := Dataset{
		TestCases: []LLMTestCase{
			{Input: "Test", ActualOutput: "Output"},
		},
	}

	ctx := context.Background()
	summary, err := Evaluate(ctx, dataset)
	require.NoError(t, err)
	assert.Equal(t, 1, summary.TotalCases)
	assert.Equal(t, 1, summary.PassedCases) // No metrics means all pass
	assert.Equal(t, 0, summary.FailedCases)
	assert.Equal(t, 1.0, summary.PassRate)
}