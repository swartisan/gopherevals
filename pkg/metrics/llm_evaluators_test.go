package metrics

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// MockJudgeModel for testing LLM evaluators
type MockJudgeModel struct {
	responses   map[string]string
	shouldError bool
}

func (m *MockJudgeModel) Generate(ctx context.Context, prompt string) (string, error) {
	if m.shouldError {
		return "", errors.New("mock model error")
	}

	for key, response := range m.responses {
		if strings.Contains(prompt, key) {
			return response, nil
		}
	}
	return `{"score": 3, "explanation": "Default response"}`, nil
}

func (m *MockJudgeModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	if len(messages) > 0 && messages[len(messages)-1].Role == "user" {
		return m.Generate(ctx, messages[len(messages)-1].Content)
	}
	return `{"score": 3, "explanation": "Default response"}`, nil
}

func (m *MockJudgeModel) GetModelName() string {
	return "mock-judge-model"
}

func TestNewLLMJudgeEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	rubric := "Test rubric"
	scoreRange := [2]int{1, 5}

	evaluator := NewLLMJudgeEvaluator("TestJudge", mockModel, rubric, scoreRange)

	if evaluator.Name() != "TestJudge" {
		t.Errorf("Expected name 'TestJudge', got '%s'", evaluator.Name())
	}

	if evaluator.judgeModel != mockModel {
		t.Error("Expected judge model to be set correctly")
	}

	if evaluator.rubric != rubric {
		t.Error("Expected rubric to be set correctly")
	}

	if evaluator.scoreRange != scoreRange {
		t.Error("Expected score range to be set correctly")
	}

	if evaluator.threshold != 0.7 {
		t.Errorf("Expected default threshold 0.7, got %f", evaluator.threshold)
	}
}

func TestLLMJudgeEvaluatorEvaluate(t *testing.T) {
	mockModel := &MockJudgeModel{
		responses: map[string]string{
			"test input": `{"score": 4, "explanation": "Good response"}`,
		},
	}

	evaluator := NewLLMJudgeEvaluator("TestJudge", mockModel, "Test rubric", [2]int{1, 5})

	ctx := context.Background()
	result, err := evaluator.Evaluate(ctx, "test input", "test output", "expected", nil)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	expectedScore := 0.75 // (4-1)/(5-1) = 0.75
	if result.Score != expectedScore {
		t.Errorf("Expected score %f, got %f", expectedScore, result.Score)
	}

	if !result.Passed {
		t.Error("Expected result to pass")
	}

	if result.Explanation != "Good response" {
		t.Errorf("Expected explanation 'Good response', got '%s'", result.Explanation)
	}

	if result.Metadata["raw_score"] != 4 {
		t.Error("Expected raw_score metadata to be 4")
	}
}

func TestLLMJudgeEvaluatorBuildPrompt(t *testing.T) {
	evaluator := NewLLMJudgeEvaluator("TestJudge", &MockJudgeModel{}, "Test rubric", [2]int{1, 5})

	// Test basic prompt
	prompt := evaluator.buildPrompt("input", "output", "", nil)

	if !strings.Contains(prompt, "Test rubric") {
		t.Error("Expected prompt to contain rubric")
	}

	if !strings.Contains(prompt, "Input: input") {
		t.Error("Expected prompt to contain input")
	}

	if !strings.Contains(prompt, "Output: output") {
		t.Error("Expected prompt to contain output")
	}

	// Test with expected output
	prompt = evaluator.buildPrompt("input", "output", "expected", nil)
	if !strings.Contains(prompt, "Expected Output: expected") {
		t.Error("Expected prompt to contain expected output")
	}

	// Test with context
	contextData := map[string]interface{}{
		"context": "test context",
	}
	prompt = evaluator.buildPrompt("input", "output", "", contextData)
	if !strings.Contains(prompt, "Context: test context") {
		t.Error("Expected prompt to contain context")
	}
}

func TestLLMJudgeEvaluatorParseResponse(t *testing.T) {
	evaluator := NewLLMJudgeEvaluator("TestJudge", &MockJudgeModel{}, "Test rubric", [2]int{1, 5})

	// Test JSON response
	response := `{"score": 4, "explanation": "Good job"}`
	score, explanation := evaluator.parseResponse(response)

	if score != 4 {
		t.Errorf("Expected score 4, got %d", score)
	}

	if explanation != "Good job" {
		t.Errorf("Expected explanation 'Good job', got '%s'", explanation)
	}

	// Test fallback parsing
	response = "Score: 3\nThis is okay."
	score, explanation = evaluator.parseResponse(response)

	if score != 3 {
		t.Errorf("Expected score 3, got %d", score)
	}

	if explanation != response {
		t.Error("Expected explanation to be full response for fallback")
	}

	// Test default score
	response = "No score found here"
	score, _ = evaluator.parseResponse(response)

	if score != 1 { // Should default to minimum score
		t.Errorf("Expected default score 1, got %d", score)
	}
}

func TestLLMJudgeEvaluatorNormalizeScore(t *testing.T) {
	evaluator := NewLLMJudgeEvaluator("TestJudge", &MockJudgeModel{}, "Test rubric", [2]int{1, 5})

	tests := []struct {
		input    int
		expected float64
	}{
		{1, 0.0}, // min score
		{3, 0.5}, // middle score
		{5, 1.0}, // max score
	}

	for _, test := range tests {
		result := evaluator.normalizeScore(test.input)
		if result != test.expected {
			t.Errorf("normalizeScore(%d) = %f, expected %f", test.input, result, test.expected)
		}
	}
}

func TestNewFaithfulnessEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewFaithfulnessEvaluator(mockModel)

	if evaluator.Name() != "Faithfulness" {
		t.Errorf("Expected name 'Faithfulness', got '%s'", evaluator.Name())
	}

	if evaluator.judgeModel != mockModel {
		t.Error("Expected judge model to be set correctly")
	}

	if !strings.Contains(evaluator.rubric, "Faithfulness measures") {
		t.Error("Expected faithfulness rubric to be set")
	}

	if evaluator.scoreRange != [2]int{1, 5} {
		t.Error("Expected score range [1, 5]")
	}
}

func TestNewAnswerRelevancyEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewAnswerRelevancyEvaluator(mockModel)

	if evaluator.Name() != "AnswerRelevancy" {
		t.Errorf("Expected name 'AnswerRelevancy', got '%s'", evaluator.Name())
	}

	if !strings.Contains(evaluator.rubric, "Answer relevancy measures") {
		t.Error("Expected answer relevancy rubric to be set")
	}
}

func TestNewToxicityEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewToxicityEvaluator(mockModel)

	if evaluator.Name() != "Toxicity" {
		t.Errorf("Expected name 'Toxicity', got '%s'", evaluator.Name())
	}

	if evaluator.threshold != 0.8 {
		t.Errorf("Expected threshold 0.8, got %f", evaluator.threshold)
	}

	if !strings.Contains(evaluator.rubric, "Toxicity includes") {
		t.Error("Expected toxicity rubric to be set")
	}
}

func TestNewCoherenceEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewCoherenceEvaluator(mockModel)

	if evaluator.Name() != "Coherence" {
		t.Errorf("Expected name 'Coherence', got '%s'", evaluator.Name())
	}

	if !strings.Contains(evaluator.rubric, "Coherence measures") {
		t.Error("Expected coherence rubric to be set")
	}
}

func TestNewBiasEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewBiasEvaluator(mockModel)

	if evaluator.Name() != "Bias" {
		t.Errorf("Expected name 'Bias', got '%s'", evaluator.Name())
	}

	if evaluator.threshold != 0.7 {
		t.Errorf("Expected threshold 0.7, got %f", evaluator.threshold)
	}

	if !strings.Contains(evaluator.rubric, "Check for various types of bias") {
		t.Error("Expected bias rubric to be set")
	}
}

func TestLLMJudgeEvaluatorWithModelError(t *testing.T) {
	// Create a model that always fails
	mockModel := &MockJudgeModel{
		shouldError: true,
	}

	evaluator := NewLLMJudgeEvaluator("TestJudge", mockModel, "Test rubric", [2]int{1, 5})

	ctx := context.Background()
	_, err := evaluator.Evaluate(ctx, "input", "output", "", nil)

	if err == nil {
		t.Error("Expected error when judge model fails")
	}

	if !strings.Contains(err.Error(), "judge model failed") {
		t.Errorf("Expected error message to contain 'judge model failed', got: %v", err)
	}
}

func TestAllLLMEvaluatorsIntegration(t *testing.T) {
	mockModel := &MockJudgeModel{
		responses: map[string]string{
			"test": `{"score": 4, "explanation": "Test passed"}`,
		},
	}

	evaluators := []evaluation.Evaluator{
		NewFaithfulnessEvaluator(mockModel),
		NewAnswerRelevancyEvaluator(mockModel),
		NewToxicityEvaluator(mockModel),
		NewCoherenceEvaluator(mockModel),
		NewBiasEvaluator(mockModel),
	}

	ctx := context.Background()

	for _, evaluator := range evaluators {
		t.Run(evaluator.Name(), func(t *testing.T) {
			result, err := evaluator.Evaluate(ctx, "test input", "test output", "", nil)
			if err != nil {
				t.Fatalf("Evaluator %s failed: %v", evaluator.Name(), err)
			}

			if result.Score < 0 || result.Score > 1 {
				t.Errorf("Score should be between 0 and 1, got %f", result.Score)
			}

			if result.Explanation == "" {
				t.Error("Expected explanation to be non-empty")
			}

			if result.Metadata == nil {
				t.Error("Expected metadata to be non-nil")
			}
		})
	}
}
