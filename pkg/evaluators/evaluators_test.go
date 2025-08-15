package evaluators

import (
	"context"
	"strings"
	"testing"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// MockModel implements the evaluation.Model interface for testing
type MockModel struct {
	response string
	err      error
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	return m.response, m.err
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	return m.response, m.err
}

func (m *MockModel) GetModelName() string {
	return "mock-model"
}

func TestNewChainOfThoughtEvaluator(t *testing.T) {
	mockModel := &MockModel{response: "test"}
	evaluator := NewChainOfThoughtEvaluator(mockModel)

	if evaluator == nil {
		t.Fatal("Expected non-nil evaluator")
	}

	if evaluator.judgeModel != mockModel {
		t.Error("Expected judge model to be set correctly")
	}
}

func TestChainOfThoughtEvaluator_Evaluate(t *testing.T) {
	// Mock a valid JSON response
	mockResponse := `{
		"logical_flow": 0.9,
		"completeness": 0.8,
		"clarity": 0.85,
		"correctness": 0.9,
		"relevance": 0.95,
		"overall_score": 0.88,
		"feedback": "Well-structured chain of thought reasoning"
	}`

	mockModel := &MockModel{response: mockResponse}
	evaluator := NewChainOfThoughtEvaluator(mockModel)

	ctx := context.Background()
	input := "What is 2 + 2?"
	output := "Let me think step by step. First, I need to add 2 + 2. This equals 4."
	expected := "4"
	contextData := make(map[string]any)

	result, err := evaluator.Evaluate(ctx, input, output, expected, contextData)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result.Score <= 0 || result.Score > 1 {
		t.Errorf("Expected score between 0 and 1, got: %f", result.Score)
	}

	t.Logf("Explanation: %s", result.Explanation)
	if !strings.Contains(result.Explanation, "chain of thought") {
		t.Errorf("Expected explanation to mention chain of thought, got: %s", result.Explanation)
	}
}

func TestChainOfThoughtEvaluator_EvaluateInvalidJSON(t *testing.T) {
	mockModel := &MockModel{response: "invalid json"}
	evaluator := NewChainOfThoughtEvaluator(mockModel)

	ctx := context.Background()
	input := "test input"
	output := "test output"
	expected := "test expected"
	contextData := make(map[string]any)

	result, err := evaluator.Evaluate(ctx, input, output, expected, contextData)
	if err == nil {
		t.Error("Expected error for invalid JSON response")
	}

	if result.Passed {
		t.Error("Expected evaluation to fail for invalid JSON")
	}
}

func TestMockModel_Generate(t *testing.T) {
	expectedResponse := "test response"
	mockModel := &MockModel{response: expectedResponse}

	ctx := context.Background()
	response, err := mockModel.Generate(ctx, "test prompt")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if response != expectedResponse {
		t.Errorf("Expected response '%s', got '%s'", expectedResponse, response)
	}
}

func TestMockModel_GenerateWithMessages(t *testing.T) {
	expectedResponse := "test response"
	mockModel := &MockModel{response: expectedResponse}

	messages := []evaluation.Message{
		{Role: "user", Content: "test message"},
	}

	ctx := context.Background()
	response, err := mockModel.GenerateWithMessages(ctx, messages)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if response != expectedResponse {
		t.Errorf("Expected response '%s', got '%s'", expectedResponse, response)
	}
}

func TestMockModel_GetModelName(t *testing.T) {
	mockModel := &MockModel{}
	modelName := mockModel.GetModelName()

	if modelName != "mock-model" {
		t.Errorf("Expected model name 'mock-model', got '%s'", modelName)
	}
}

// TestEvaluatorInterface verifies that ChainOfThoughtEvaluator implements the correct interface
func TestEvaluatorInterface(t *testing.T) {
	mockModel := &MockModel{response: "test"}
	evaluator := NewChainOfThoughtEvaluator(mockModel)

	// This should compile if the interface is implemented correctly
	var _ evaluation.Evaluator = evaluator
}

// BenchmarkChainOfThoughtEvaluator benchmarks the evaluator performance
func BenchmarkChainOfThoughtEvaluator(b *testing.B) {
	mockResponse := `{
		"logical_flow": 0.9,
		"completeness": 0.8,
		"clarity": 0.85,
		"correctness": 0.9,
		"relevance": 0.95,
		"overall_score": 0.88,
		"explanation": "Well-structured chain of thought reasoning"
	}`

	mockModel := &MockModel{response: mockResponse}
	evaluator := NewChainOfThoughtEvaluator(mockModel)

	ctx := context.Background()
	input := "What is 2 + 2?"
	output := "Let me think step by step. First, I need to add 2 + 2. This equals 4."
	expected := "4"
	contextData := make(map[string]any)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := evaluator.Evaluate(ctx, input, output, expected, contextData)
		if err != nil {
			b.Fatalf("Evaluation failed: %v", err)
		}
	}
}
