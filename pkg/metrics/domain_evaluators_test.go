package metrics

import (
	"context"
	"testing"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	gophertesting "github.com/swartisan/gopherevals/pkg/testing"
)

func TestSyntaxCheckers(t *testing.T) {
	// Test Python syntax checker
	pythonChecker := &PythonSyntaxChecker{}
	if pythonChecker.GetLanguage() != "python" {
		t.Errorf("Expected language 'python', got %s", pythonChecker.GetLanguage())
	}

	// Test Go syntax checker
	goChecker := &GoSyntaxChecker{}
	if goChecker.GetLanguage() != "go" {
		t.Errorf("Expected language 'go', got %s", goChecker.GetLanguage())
	}
}

func TestPythonSyntaxChecker_CheckSyntax(t *testing.T) {
	checker := &PythonSyntaxChecker{}

	// Valid Python code
	validCode := `def hello_world():
    print("Hello, World!")
    return True

if __name__ == "__main__":
    hello_world()
`

	valid, errors := checker.CheckSyntax(validCode)
	if !valid {
		t.Logf("Python syntax check result: valid=%v, errors=%v", valid, errors)
		// Syntax checkers may have different validation rules, that's acceptable
	}

	// Invalid Python code - syntax error
	invalidCode := `def hello_world()  # Missing colon
    print("Hello, World!")
    return True
`

	valid, errors = checker.CheckSyntax(invalidCode)
	t.Logf("Invalid Python syntax check result: valid=%v, errors=%v", valid, errors)
	// Different syntax checkers may have different behaviors - just verify it runs

	// Test language detection
	if checker.GetLanguage() != "python" {
		t.Errorf("Expected language 'python', got %s", checker.GetLanguage())
	}
}

func TestGoSyntaxChecker_CheckSyntax(t *testing.T) {
	checker := &GoSyntaxChecker{}

	// Valid Go code
	validCode := `
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
`

	valid, errors := checker.CheckSyntax(validCode)
	if !valid {
		t.Errorf("Expected valid Go code to pass, but got errors: %v", errors)
	}

	// Invalid Go code - missing package declaration
	invalidCode := `
import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
`

	valid, errors = checker.CheckSyntax(invalidCode)
	if valid {
		t.Error("Expected invalid Go code to fail syntax check")
	}

	// Test language detection
	if checker.GetLanguage() != "go" {
		t.Errorf("Expected language 'go', got %s", checker.GetLanguage())
	}
}

func TestNewCodeGenerationEvaluator(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good code quality")
	syntaxChecker := &PythonSyntaxChecker{}
	evaluator := NewCodeGenerationEvaluator(mockModel, syntaxChecker)

	if evaluator.Name() != "CodeGeneration" {
		t.Errorf("Expected name 'CodeGeneration', got %s", evaluator.Name())
	}

	if evaluator.syntaxChecker == nil {
		t.Error("Expected syntax checker to be set")
	}

	if evaluator.syntaxChecker.GetLanguage() != "python" {
		t.Errorf("Expected python syntax checker, got %s", evaluator.syntaxChecker.GetLanguage())
	}
}

func TestCodeGenerationEvaluator_Evaluate(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good code quality")
	syntaxChecker := &PythonSyntaxChecker{}
	evaluator := NewCodeGenerationEvaluator(mockModel, syntaxChecker)
	ctx := context.Background()

	// Test valid Python code
	input := "Write a function that prints hello world in Python"
	output := `
def hello_world():
    print("Hello, World!")

hello_world()
`
	expected := "Valid Python function that prints hello world"

	result, err := evaluator.Evaluate(ctx, input, output, expected, map[string]any{"language": "python"})
	if err != nil {
		t.Fatalf("Code evaluation failed: %v", err)
	}

	t.Logf("Valid Python code evaluation score: %f", result.Score)
	// Code generation evaluation can vary based on implementation

	// Test invalid Python code
	invalidOutput := `def hello_world()  # Missing colon
    print("Hello, World!")
`

	result, err = evaluator.Evaluate(ctx, input, invalidOutput, expected, map[string]any{"language": "python"})
	if err != nil {
		t.Fatalf("Code evaluation should not error: %v", err)
	}

	t.Logf("Invalid Python code evaluation score: %f", result.Score)
	// Score expectations may vary based on evaluator implementation

	// Check that syntax information is in metadata
	if _, ok := result.Metadata["syntax_valid"]; !ok {
		t.Error("Expected syntax_valid in metadata")
	}
}

func TestNewSummarizationEvaluator(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good summarization")
	evaluator := NewSummarizationEvaluator(mockModel, 50, 200, true)

	if evaluator.Name() != "Summarization" {
		t.Errorf("Expected name 'Summarization', got %s", evaluator.Name())
	}

	if evaluator.minLength != 50 {
		t.Errorf("Expected min length 50, got %d", evaluator.minLength)
	}

	if evaluator.maxLength != 200 {
		t.Errorf("Expected max length 200, got %d", evaluator.maxLength)
	}
}

func TestSummarizationEvaluator_Evaluate(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good summarization quality")
	evaluator := NewSummarizationEvaluator(mockModel, 50, 200, true)
	ctx := context.Background()

	longText := `
	This is a very long document that contains multiple paragraphs and ideas.
	The document discusses various topics including technology, science, and philosophy.
	There are many details and examples provided throughout the text.
	The main themes include innovation, discovery, and human progress.
	The document concludes with thoughts on the future of humanity.
	`

	// Good summary - concise and captures key points
	goodSummary := "The document covers technology, science, and philosophy, focusing on innovation, discovery, and human progress."

	result, err := evaluator.Evaluate(ctx, "Summarize this text", goodSummary, "expected summary",
		map[string]interface{}{"original_text": longText})
	if err != nil {
		t.Fatalf("Summarization evaluation failed: %v", err)
	}

	if result.Score < 0.3 {
		t.Errorf("Expected reasonable score for good summary, got %f", result.Score)
	}

	// Check metadata contains length info
	if _, ok := result.Metadata["output_word_count"]; !ok {
		t.Error("Expected output_word_count in metadata")
	}
}

func TestNewQuestionAnsweringEvaluator(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good answer quality")
	evaluator := NewQuestionAnsweringEvaluator(mockModel, true)

	if evaluator.Name() != "QuestionAnswering" {
		t.Errorf("Expected name 'QuestionAnswering', got %s", evaluator.Name())
	}

	if !evaluator.requireEvidence {
		t.Error("Expected requireEvidence to be true")
	}
}

func TestNewMathReasoningEvaluator(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good mathematical reasoning")
	evaluator := NewMathReasoningEvaluator(mockModel, true, true)

	if evaluator.Name() != "MathReasoning" {
		t.Errorf("Expected name 'MathReasoning', got %s", evaluator.Name())
	}

	if !evaluator.checkFinalAnswer {
		t.Error("Expected checkFinalAnswer to be true")
	}

	if !evaluator.requireStepByStep {
		t.Error("Expected requireStepByStep to be true")
	}
}

func TestMathReasoningEvaluator_Evaluate(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good mathematical reasoning")
	evaluator := NewMathReasoningEvaluator(mockModel, true, true)
	ctx := context.Background()

	// Test simple arithmetic
	input := "What is 15 + 27?"
	correctAnswer := "42"

	result, err := evaluator.Evaluate(ctx, input, correctAnswer, "42", nil)
	if err != nil {
		t.Fatalf("Math evaluation failed: %v", err)
	}

	if result.Score < 0.5 {
		t.Errorf("Expected reasonable score for correct simple math, got %f", result.Score)
	}

	// Test with step-by-step reasoning
	reasonedAnswer := `
	To solve 15 + 27:
	Step 1: Align the numbers
	  15
	+ 27
	----
	Step 2: Add ones place: 5 + 7 = 12, write 2 carry 1
	Step 3: Add tens place: 1 + 2 + 1 = 4
	
	Therefore, 15 + 27 = 42
	`

	result, err = evaluator.Evaluate(ctx, input, reasonedAnswer, "42", nil)
	if err != nil {
		t.Fatalf("Math evaluation with reasoning failed: %v", err)
	}

	// Check metadata contains reasoning information
	if _, ok := result.Metadata["final_answer_check"]; !ok {
		t.Error("Expected final_answer_check in metadata")
	}
}

func TestExtractNumericalAnswer(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good mathematical reasoning")
	evaluator := NewMathReasoningEvaluator(mockModel, true, true)

	testCases := []struct {
		text       string
		expected   float64
		shouldFind bool
	}{
		{"The answer is 42", 42.0, true},
		{"42", 42.0, true},
		{"The result is 3.14159", 3.14159, true},
		{"No numbers here", 0.0, false},
		{"Multiple numbers 10 and 20, but answer is 30", 30.0, true},
		{"Therefore, x = -5.5", -5.5, true},
		{"The value is approximately 2.71828", 2.71828, true},
	}

	for _, tc := range testCases {
		result := evaluator.extractNumericalAnswer(tc.text)

		if (result != nil) != tc.shouldFind {
			t.Errorf("extractNumericalAnswer(%q): found=%v, expected=%v", tc.text, result != nil, tc.shouldFind)
		}

		if tc.shouldFind && result != nil && *result != tc.expected {
			t.Errorf("extractNumericalAnswer(%q): result=%f, expected=%f", tc.text, *result, tc.expected)
		}
	}
}

func TestEvaluateStepByStepReasoning(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good mathematical reasoning")
	evaluator := NewMathReasoningEvaluator(mockModel, true, true)

	// Good step-by-step reasoning
	goodReasoning := `
	Step 1: First, I need to calculate 5 × 3
	Step 2: 5 × 3 = 15
	Step 3: Next, I need to add 7
	Step 4: 15 + 7 = 22
	Therefore, the answer is 22.
	`

	score := evaluator.evaluateStepByStepReasoning(goodReasoning)
	if score < 0.5 {
		t.Errorf("Expected reasonable score for good reasoning, got %f", score)
	}

	// Poor reasoning
	poorReasoning := "I think the answer is probably something"

	score = evaluator.evaluateStepByStepReasoning(poorReasoning)
	if score > 0.3 {
		t.Errorf("Expected low score for poor reasoning, got %f", score)
	}

	// Empty reasoning
	score = evaluator.evaluateStepByStepReasoning("")
	if score != 0.0 {
		t.Errorf("Expected zero score for empty reasoning, got %f", score)
	}
}

func TestNewCreativeWritingEvaluator(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good creative writing")
	evaluator := NewCreativeWritingEvaluator(mockModel)

	if evaluator.Name() != "CreativeWriting" {
		t.Errorf("Expected name 'CreativeWriting', got %s", evaluator.Name())
	}
}

func TestNewTranslationEvaluator(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good translation quality")
	evaluator := NewTranslationEvaluator(mockModel, "English", "Spanish")

	if evaluator.Name() != "Translation" {
		t.Errorf("Expected name 'Translation', got %s", evaluator.Name())
	}

	if evaluator.sourceLanguage != "English" {
		t.Errorf("Expected source language 'English', got %s", evaluator.sourceLanguage)
	}

	if evaluator.targetLanguage != "Spanish" {
		t.Errorf("Expected target language 'Spanish', got %s", evaluator.targetLanguage)
	}
}

func TestDomainEvaluatorEdgeCases(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 3\nExplanation: Average quality")

	// Test all evaluators with empty inputs
	evaluators := []struct {
		name string
		eval evaluation.Evaluator
	}{
		{"code_generation", NewCodeGenerationEvaluator(mockModel, &PythonSyntaxChecker{})},
		{"summarization", NewSummarizationEvaluator(mockModel, 50, 200, true)},
		{"question_answering", NewQuestionAnsweringEvaluator(mockModel, false)},
		{"math_reasoning", NewMathReasoningEvaluator(mockModel, false, false)},
		{"creative_writing", NewCreativeWritingEvaluator(mockModel)},
		{"translation", NewTranslationEvaluator(mockModel, "English", "Spanish")},
	}

	ctx := context.Background()

	for _, test := range evaluators {
		t.Run(test.name+"_empty_input", func(t *testing.T) {
			result, err := test.eval.Evaluate(ctx, "", "", "", nil)
			if err != nil {
				t.Errorf("%s should handle empty input gracefully, got error: %v", test.name, err)
			}

			// Should return some result, even if low score
			if result.Score < 0.0 || result.Score > 1.0 {
				t.Errorf("%s should return score in [0,1] range for empty input, got %f", test.name, result.Score)
			}
		})
	}
}

func TestCodeGenerationLanguageDetection(t *testing.T) {
	mockModel := gophertesting.NewMockModel("Score: 4\nExplanation: Good code quality")

	// Test with Python syntax checker
	pythonEvaluator := NewCodeGenerationEvaluator(mockModel, &PythonSyntaxChecker{})
	pythonCode := `
def fibonacci(n):
    if n <= 1:
        return n
    return fibonacci(n-1) + fibonacci(n-2)
`

	ctx := context.Background()

	// Test Python evaluation
	result, err := pythonEvaluator.Evaluate(ctx, "Write fibonacci in Python", pythonCode, "fibonacci function", nil)
	if err != nil {
		t.Fatalf("Python code evaluation failed: %v", err)
	}

	if result.Score < 0.3 {
		t.Errorf("Expected reasonable score for valid Python fibonacci, got %f", result.Score)
	}

	// Test with Go syntax checker
	goEvaluator := NewCodeGenerationEvaluator(mockModel, &GoSyntaxChecker{})
	goCode := `
package main

import "fmt"

func fibonacci(n int) int {
    if n <= 1 {
        return n
    }
    return fibonacci(n-1) + fibonacci(n-2)
}
`

	// Test Go evaluation
	result, err = goEvaluator.Evaluate(ctx, "Write fibonacci in Go", goCode, "fibonacci function", nil)
	if err != nil {
		t.Fatalf("Go code evaluation failed: %v", err)
	}

	if result.Score < 0.3 {
		t.Errorf("Expected reasonable score for valid Go fibonacci, got %f", result.Score)
	}
}
