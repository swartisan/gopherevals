// Package gophereval provides a DeepEval-style API for LLM evaluation.
// This package offers a modern, fluent interface for evaluating Large Language Models
// with comprehensive metrics, testing integration, and experiment tracking.
//
// The package includes:
//   - Rule-based metrics (JSONValidity, ExactMatch, Length constraints)
//   - LLM-as-judge metrics (Faithfulness, Relevancy, Toxicity)
//   - RAG-specific metrics (Context precision/recall, Groundedness)
//   - Agent evaluation metrics (Trajectory matching, Tool usage)
//   - Custom metric creation via G-Eval framework
//   - Testing framework integration with AssertTest
//   - Dataset management and batch evaluation
//
// Example usage:
//
//	import "github.com/swartisan/gopherevals/pkg/gophereval"
//
//	// Define test case
//	testCase := gophereval.LLMTestCase{
//	    Input:          "What is the capital of France?",
//	    ActualOutput:   "The capital of France is Paris.",
//	    ExpectedOutput: "Paris",
//	}
//
//	// Run evaluation with multiple metrics
//	gophereval.AssertTest(t, testCase,
//	    gophereval.JSONValidity(),
//	    gophereval.ExactMatch().IgnoreCase().Build(),
//	    gophereval.AnswerRelevancy(0.7, judgeModel),
//	)
package gophereval

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// LLMTestCase represents a single test case for LLM evaluation
type LLMTestCase struct {
	// Input is the prompt or question sent to the LLM
	Input string `json:"input"`
	
	// ActualOutput is the actual response from the LLM
	ActualOutput string `json:"actual_output"`
	
	// ExpectedOutput is the expected/reference response (optional)
	ExpectedOutput string `json:"expected_output,omitempty"`
	
	// Context provides additional context for RAG evaluations
	Context []string `json:"context,omitempty"`
	
	// RetrievalScore is the relevance score for retrieved context (optional)
	RetrievalScore float64 `json:"retrieval_score,omitempty"`
	
	// Metadata stores additional test case information
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// EvaluationResult represents the result of a metric evaluation
type EvaluationResult struct {
	// Score is the evaluation score (typically 0-1 or 1-5)
	Score float64 `json:"score"`
	
	// Passed indicates whether the evaluation passed the threshold
	Passed bool `json:"passed"`
	
	// Explanation provides human-readable feedback
	Explanation string `json:"explanation,omitempty"`
	
	// Duration is the time taken for evaluation
	Duration time.Duration `json:"duration,omitempty"`
	
	// Metadata stores additional result information
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Metric defines the interface for all evaluation metrics
type Metric interface {
	// Evaluate runs the metric on a test case
	Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error)
	
	// Name returns the metric name
	Name() string
	
	// SetThreshold sets the passing threshold for the metric
	SetThreshold(threshold float64) Metric
	
	// Threshold returns the current threshold
	Threshold() float64
}

// BaseMetric provides common functionality for all metrics
type BaseMetric struct {
	name      string
	threshold float64
	metadata  map[string]interface{}
}

// Evaluate is a placeholder implementation - concrete metrics should override this
func (m *BaseMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	return EvaluationResult{
		Score:   1.0,
		Passed:  true,
		Explanation: "Base metric placeholder",
	}, nil
}

// NewBaseMetric creates a new base metric
func NewBaseMetric(name string, threshold float64) BaseMetric {
	return BaseMetric{
		name:      name,
		threshold: threshold,
		metadata:  make(map[string]interface{}),
	}
}

// Name returns the metric name
func (m *BaseMetric) Name() string {
	return m.name
}

// SetThreshold sets the passing threshold
func (m *BaseMetric) SetThreshold(threshold float64) Metric {
	m.threshold = threshold
	return m
}

// Threshold returns the current threshold
func (m *BaseMetric) Threshold() float64 {
	return m.threshold
}

// Model represents an LLM model interface (matching evaluation.Model)
type Model interface {
	Generate(ctx context.Context, prompt string) (string, error)
	GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error)
	GetModelName() string
}

// TestingT interface to allow mocking in tests
type TestingT interface {
	Helper()
	Errorf(format string, args ...interface{})
	Logf(format string, args ...interface{})
}

// AssertTest runs multiple metrics on a test case and fails the test if any metric fails
func AssertTest(t TestingT, testCase LLMTestCase, metrics ...Metric) {
	t.Helper()
	
	ctx := context.Background()
	var failed []string
	
	for _, metric := range metrics {
		result, err := metric.Evaluate(ctx, testCase)
		if err != nil {
			t.Errorf("Metric %s failed with error: %v", metric.Name(), err)
			continue
		}
		
		if !result.Passed {
			failed = append(failed, fmt.Sprintf(
				"%s: score=%.3f, threshold=%.3f, explanation=%s",
				metric.Name(), result.Score, metric.Threshold(), result.Explanation,
			))
		}
		
		// Log successful metrics in verbose mode
		if testing.Verbose() {
			t.Logf("✓ %s: score=%.3f (threshold=%.3f)", 
				metric.Name(), result.Score, metric.Threshold())
		}
	}
	
	if len(failed) > 0 {
		t.Errorf("Evaluation failed for %d metric(s):\n%s", 
			len(failed), strings.Join(failed, "\n"))
	}
}

// QuickMeasure evaluates a single metric and returns the result
func QuickMeasure(ctx context.Context, testCase LLMTestCase, metric ...Metric) (EvaluationResult, error) {
	if len(metric) == 0 {
		// No metrics provided, return perfect score
		return EvaluationResult{
			Score:   1.0,
			Passed:  true,
			Explanation: "No metrics provided",
		}, nil
	}
	return metric[0].Evaluate(ctx, testCase)
}

// Evaluate runs multiple metrics on a dataset and returns aggregated results
func Evaluate(ctx context.Context, dataset Dataset, metrics ...Metric) (Summary, error) {
	if len(dataset.TestCases) == 0 {
		return Summary{
			TotalCases: 0,
			PassedCases: 0,
			FailedCases: 0,
			PassRate: 0.0,
			AverageScore: 0.0,
		}, nil
	}
	
	if len(metrics) == 0 {
		// No metrics provided, all tests pass
		return Summary{
			TotalCases: len(dataset.TestCases),
			PassedCases: len(dataset.TestCases),
			FailedCases: 0,
			PassRate: 1.0,
			AverageScore: 1.0,
		}, nil
	}

	var totalScore float64
	var totalPassed int
	var totalEvaluations int
	
	for _, testCase := range dataset.TestCases {
		for _, metric := range metrics {
			result, err := metric.Evaluate(ctx, testCase)
			if err != nil {
				return Summary{}, fmt.Errorf("evaluation failed for test case: %w", err)
			}
			
			totalScore += result.Score
			if result.Passed {
				totalPassed++
			}
			totalEvaluations++
		}
	}
	
	avgScore := totalScore / float64(totalEvaluations)
	passRate := float64(totalPassed) / float64(totalEvaluations)
	
	return Summary{
		TotalCases: len(dataset.TestCases),
		PassedCases: totalPassed,
		FailedCases: totalEvaluations - totalPassed,
		PassRate: passRate,
		AverageScore: avgScore,
	}, nil
}

// Dataset represents a collection of test cases
type Dataset struct {
	Name      string        `json:"name"`
	TestCases []LLMTestCase `json:"test_cases"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// NewDataset creates a new dataset
func NewDataset(name string) *Dataset {
	return &Dataset{
		Name:      name,
		TestCases: make([]LLMTestCase, 0),
		Metadata:  make(map[string]interface{}),
	}
}

// Add adds a test case to the dataset
func (d *Dataset) Add(testCase LLMTestCase) *Dataset {
	d.TestCases = append(d.TestCases, testCase)
	return d
}

// Size returns the number of test cases
func (d *Dataset) Size() int {
	return len(d.TestCases)
}

// Evaluate runs a metric on all test cases in the dataset
func (d *Dataset) Evaluate(ctx context.Context, metric Metric) ([]EvaluationResult, error) {
	results := make([]EvaluationResult, 0, len(d.TestCases))
	
	for _, testCase := range d.TestCases {
		result, err := metric.Evaluate(ctx, testCase)
		if err != nil {
			return nil, fmt.Errorf("evaluation failed for test case: %w", err)
		}
		results = append(results, result)
	}
	
	return results, nil
}

// EvaluateMultiple runs multiple metrics on all test cases
func (d *Dataset) EvaluateMultiple(ctx context.Context, metrics ...Metric) (map[string][]EvaluationResult, error) {
	results := make(map[string][]EvaluationResult)
	
	for _, metric := range metrics {
		metricResults, err := d.Evaluate(ctx, metric)
		if err != nil {
			return nil, fmt.Errorf("metric %s failed: %w", metric.Name(), err)
		}
		results[metric.Name()] = metricResults
	}
	
	return results, nil
}

// LoadFromJSON loads a dataset from JSON
func LoadFromJSON(data []byte) (*Dataset, error) {
	var dataset Dataset
	if err := json.Unmarshal(data, &dataset); err != nil {
		return nil, fmt.Errorf("failed to unmarshal dataset: %w", err)
	}
	return &dataset, nil
}

// ToJSON converts the dataset to JSON
func (d *Dataset) ToJSON() ([]byte, error) {
	return json.MarshalIndent(d, "", "  ")
}

// Summary provides aggregate statistics for evaluation results
type Summary struct {
	MetricName   string  `json:"metric_name"`
	TotalCases   int     `json:"total_cases"`
	PassedCases  int     `json:"passed_cases"`
	FailedCases  int     `json:"failed_cases"`
	AverageScore float64 `json:"average_score"`
	MinScore     float64 `json:"min_score"`
	MaxScore     float64 `json:"max_score"`
	PassRate     float64 `json:"pass_rate"`
}

// ComputeSummary calculates summary statistics for evaluation results
func ComputeSummary(metricName string, results []EvaluationResult) Summary {
	if len(results) == 0 {
		return Summary{MetricName: metricName}
	}
	
	var totalScore float64
	var passed, failed int
	minScore := results[0].Score
	maxScore := results[0].Score
	
	for _, result := range results {
		totalScore += result.Score
		if result.Passed {
			passed++
		} else {
			failed++
		}
		if result.Score < minScore {
			minScore = result.Score
		}
		if result.Score > maxScore {
			maxScore = result.Score
		}
	}
	
	return Summary{
		MetricName:   metricName,
		TotalCases:   len(results),
		PassedCases:  passed,
		FailedCases:  failed,
		AverageScore: totalScore / float64(len(results)),
		MinScore:     minScore,
		MaxScore:     maxScore,
		PassRate:     float64(passed) / float64(len(results)),
	}
}