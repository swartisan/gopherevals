// Package testing provides seamless integration between GopherEvals and Go's
// native testing infrastructure. This allows developers to write LLM evaluations
// as standard Go tests using familiar testing patterns.
//
// Example usage:
//
//	func TestCustomerSupport(t *testing.T) {
//		testCase := testing.TestCase{
//			Input:          "What if these shoes don't fit?",
//			ActualOutput:   llm.Generate("What if these shoes don't fit?"),
//			ExpectedOutput: "You're eligible for a 30 day refund at no extra cost.",
//			Context:        []string{"All customers are eligible for a 30 day full refund at no extra cost."},
//		}
//
//		testing.AssertEvaluation(t, testCase,
//			metrics.AnswerRelevancy().WithThreshold(0.7),
//			metrics.Faithfulness().WithThreshold(0.8),
//		)
//	}
package testing

import (
	"context"
	"fmt"
	"iter"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// TestCase represents a single test case for LLM evaluation using Go testing.
// This structure is optimized for use with Go's testing framework.
type TestCase struct {
	// Input is the user input or question
	Input string

	// ActualOutput is the LLM's actual response
	ActualOutput string

	// ExpectedOutput is the optional reference/expected response
	ExpectedOutput string

	// Context provides additional context for evaluations
	Context []string

	// RetrievalContext contains retrieved context for RAG systems
	RetrievalContext []string

	// ToolsCalled records tools used by an agent
	ToolsCalled []ToolCall

	// Metadata contains additional test case metadata
	Metadata map[string]any
}

// ConversationalTestCase represents a multi-turn conversation for evaluation.
type ConversationalTestCase struct {
	// Turns contains the conversation turns
	Turns []ConversationTurn

	// Metadata contains additional conversation metadata
	Metadata map[string]any
}

// ConversationTurn represents a single turn in a conversation.
type ConversationTurn struct {
	Role    string `json:"role"`    // "user", "assistant", "system"
	Content string `json:"content"` // The message content
}

// ToolCall represents a tool/function call made by an LLM agent.
type ToolCall struct {
	Name      string         `json:"name"`      // Tool/function name
	Reasoning string         `json:"reasoning"` // Why this tool was called
	Input     map[string]any `json:"input"`     // Tool input parameters
	Output    any            `json:"output"`    // Tool output/result
}

// Metric represents an evaluation metric optimized for Go testing.
type Metric interface {
	// Name returns the metric name
	Name() string

	// Evaluate performs the evaluation and returns a result
	Evaluate(ctx context.Context, testCase TestCase) (evaluation.EvaluationResult, error)

	// Threshold returns the pass/fail threshold for this metric
	Threshold() float64

	// SetThreshold allows setting a custom threshold
	SetThreshold(threshold float64) Metric
}

// ConversationalMetric represents metrics for conversational evaluation.
type ConversationalMetric interface {
	// Name returns the metric name
	Name() string

	// EvaluateConversation evaluates a conversation and returns a result
	EvaluateConversation(ctx context.Context, testCase ConversationalTestCase) (evaluation.EvaluationResult, error)

	// Threshold returns the pass/fail threshold
	Threshold() float64

	// SetThreshold allows setting a custom threshold
	SetThreshold(threshold float64) ConversationalMetric
}

// TestingT represents the testing interface (compatible with testing.T and testing.B).
type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
	Helper()
	Logf(format string, args ...any)
}

// AssertEvaluation performs evaluation of a test case with the given metrics.
// This is the main function for integrating with Go's testing framework.
func AssertEvaluation(t TestingT, testCase TestCase, metrics ...Metric) {
	t.Helper()

	if len(metrics) == 0 {
		t.Errorf("AssertEvaluation called with no metrics")
		return
	}

	ctx := context.Background()
	var failures []string

	for _, metric := range metrics {
		result, err := metric.Evaluate(ctx, testCase)
		if err != nil {
			t.Errorf("Metric %s failed with error: %v", metric.Name(), err)
			continue
		}

		t.Logf("Metric %s: Score=%.3f, Passed=%v, Duration=%v",
			metric.Name(), result.Score, result.Passed, result.Duration)

		if result.Explanation != "" {
			t.Logf("  Explanation: %s", result.Explanation)
		}

		if !result.Passed {
			failures = append(failures, fmt.Sprintf("%s (score: %.3f, threshold: %.3f): %s",
				metric.Name(), result.Score, metric.Threshold(), result.Explanation))
		}
	}

	if len(failures) > 0 {
		t.Errorf("Test case failed %d/%d metrics:", len(failures), len(metrics))
		for _, failure := range failures {
			t.Errorf("  - %s", failure)
		}
	}
}

// AssertConversation performs evaluation of a conversational test case.
func AssertConversation(t TestingT, testCase ConversationalTestCase, metrics ...ConversationalMetric) {
	t.Helper()

	if len(metrics) == 0 {
		t.Errorf("AssertConversation called with no metrics")
		return
	}

	ctx := context.Background()
	var failures []string

	for _, metric := range metrics {
		result, err := metric.EvaluateConversation(ctx, testCase)
		if err != nil {
			t.Errorf("Conversational metric %s failed with error: %v", metric.Name(), err)
			continue
		}

		t.Logf("Conversational Metric %s: Score=%.3f, Passed=%v, Duration=%v",
			metric.Name(), result.Score, result.Passed, result.Duration)

		if result.Explanation != "" {
			t.Logf("  Explanation: %s", result.Explanation)
		}

		if !result.Passed {
			failures = append(failures, fmt.Sprintf("%s (score: %.3f, threshold: %.3f): %s",
				metric.Name(), result.Score, metric.Threshold(), result.Explanation))
		}
	}

	if len(failures) > 0 {
		t.Errorf("Conversational test case failed %d/%d metrics:", len(failures), len(metrics))
		for _, failure := range failures {
			t.Errorf("  - %s", failure)
		}
	}
}

// Dataset represents a collection of test cases with fluent API support.
type Dataset struct {
	name      string
	testCases []TestCase
	metadata  map[string]any
}

// NewDataset creates a new dataset with the given name.
func NewDataset(name string) *Dataset {
	return &Dataset{
		name:      name,
		testCases: make([]TestCase, 0),
		metadata:  make(map[string]any),
	}
}

// AddTestCase adds a single test case to the dataset.
func (d *Dataset) AddTestCase(testCase TestCase) *Dataset {
	d.testCases = append(d.testCases, testCase)
	return d
}

// AddTestCases adds multiple test cases to the dataset.
func (d *Dataset) AddTestCases(testCases ...TestCase) *Dataset {
	d.testCases = append(d.testCases, testCases...)
	return d
}

// TestCases returns an iterator over the test cases using Go 1.24's range-over-func.
func (d *Dataset) TestCases() iter.Seq[TestCase] {
	return func(yield func(TestCase) bool) {
		for _, testCase := range d.testCases {
			if !yield(testCase) {
				return
			}
		}
	}
}

// Len returns the number of test cases in the dataset.
func (d *Dataset) Len() int {
	return len(d.testCases)
}

// Name returns the dataset name.
func (d *Dataset) Name() string {
	return d.name
}

// EvaluateWithMetrics evaluates all test cases in the dataset with the given metrics.
func (d *Dataset) EvaluateWithMetrics(t TestingT, metrics ...Metric) {
	t.Helper()

	for i, testCase := range d.testCases {
		t.Logf("Evaluating test case %d/%d", i+1, len(d.testCases))
		AssertEvaluation(t, testCase, metrics...)
	}
}

// QuickMeasure provides a quick way to evaluate a single metric without full test setup.
// This is useful for interactive development and debugging.
func QuickMeasure(metric Metric, input, actualOutput, expectedOutput string, contextStrings ...string) (evaluation.EvaluationResult, error) {
	testCase := TestCase{
		Input:          input,
		ActualOutput:   actualOutput,
		ExpectedOutput: expectedOutput,
		Context:        contextStrings,
	}

	ctx := context.Background()
	return metric.Evaluate(ctx, testCase)
}

// MockModel provides a simple mock implementation for testing and examples.
type MockModel struct {
	responses []string
	index     int
}

// NewMockModel creates a new mock model with predefined responses.
func NewMockModel(responses ...string) *MockModel {
	return &MockModel{
		responses: responses,
		index:     0,
	}
}

// Generate implements the evaluation.Model interface.
func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	if m.index >= len(m.responses) {
		m.index = 0 // Loop back to beginning
	}
	response := m.responses[m.index]
	m.index++
	return response, nil
}

// GenerateWithMessages implements the evaluation.Model interface.
func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	return m.Generate(ctx, messages[len(messages)-1].Content)
}

// GetModelName returns the mock model name.
func (m *MockModel) GetModelName() string {
	return "mock-model"
}
