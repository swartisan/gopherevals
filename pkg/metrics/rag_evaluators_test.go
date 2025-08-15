package metrics

import (
	"context"
	"strings"
	"testing"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestNewContextPrecisionEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewContextPrecisionEvaluator(mockModel)

	if evaluator.Name() != "ContextPrecision" {
		t.Errorf("Expected name 'ContextPrecision', got %s", evaluator.Name())
	}

	// Test that it implements evaluation.Evaluator interface
	var _ evaluation.Evaluator = evaluator
}

func TestNewContextRecallEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewContextRecallEvaluator(mockModel)

	if evaluator.Name() != "ContextRecall" {
		t.Errorf("Expected name 'ContextRecall', got %s", evaluator.Name())
	}

	// Test that it implements evaluation.Evaluator interface
	var _ evaluation.Evaluator = evaluator
}

func TestNewContextUtilizationEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewContextUtilizationEvaluator(mockModel)

	if evaluator.Name() != "ContextUtilization" {
		t.Errorf("Expected name 'ContextUtilization', got %s", evaluator.Name())
	}

	// Test that it implements evaluation.Evaluator interface
	var _ evaluation.Evaluator = evaluator
}

func TestNewGroundednessEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewGroundednessEvaluator(mockModel)

	if evaluator.Name() != "Groundedness" {
		t.Errorf("Expected name 'Groundedness', got %s", evaluator.Name())
	}

	// Test that it implements evaluation.Evaluator interface
	var _ evaluation.Evaluator = evaluator
}

func TestNewRetrievalRelevancyEvaluator(t *testing.T) {
	keywordWeights := map[string]float64{"machine": 1.5, "learning": 1.5}
	evaluator := NewRetrievalRelevancyEvaluator(keywordWeights)

	if evaluator.Name() != "RetrievalRelevancy" {
		t.Errorf("Expected name 'RetrievalRelevancy', got %s", evaluator.Name())
	}

	// Test that it implements evaluation.Evaluator interface
	var _ evaluation.Evaluator = evaluator
}

func TestRetrievalRelevancyEvaluator_Evaluate(t *testing.T) {
	evaluator := NewRetrievalRelevancyEvaluator(nil)
	ctx := context.Background()

	// Test with relevant context
	query := "What is the capital of France?"
	contextStr := "Paris is the capital and largest city of France. France is a country in Western Europe. The population of Paris is approximately 2.2 million."

	result, err := evaluator.Evaluate(ctx, query, "output", "expected",
		map[string]any{"context": contextStr})
	if err != nil {
		t.Fatalf("Relevancy evaluation failed: %v", err)
	}

	if result.Score < 0.5 {
		t.Errorf("Expected reasonable score for relevant context, got %f", result.Score)
	}

	// Test with irrelevant context
	irrelevantContextStr := "Python is a programming language. Machine learning is a subset of artificial intelligence. The weather today is sunny."

	result, err = evaluator.Evaluate(ctx, query, "output", "expected",
		map[string]any{"context": irrelevantContextStr})
	if err != nil {
		t.Fatalf("Irrelevant context evaluation should not error: %v", err)
	}

	if result.Score > 0.6 {
		t.Errorf("Expected low score for irrelevant context, got %f", result.Score)
	}

	// Test without context
	result, err = evaluator.Evaluate(ctx, query, "output", "expected", nil)
	if err != nil {
		t.Fatalf("Evaluation without context should not error: %v", err)
	}

	if result.Score != 0.0 {
		t.Errorf("Expected zero score without context, got %f", result.Score)
	}
}

func TestCalculateRelevancyScore(t *testing.T) {
	evaluator := NewRetrievalRelevancyEvaluator(nil)

	query := "machine learning algorithms"

	// Highly relevant context
	relevantContext := "Machine learning algorithms are computational methods used to find patterns in data. Popular machine learning algorithms include linear regression, decision trees, and neural networks. Supervised learning algorithms require labeled training data to learn from."

	score := evaluator.calculateRelevancyScore(query, relevantContext)
	if score < 0.5 {
		t.Errorf("Expected high relevancy score, got %f", score)
	}

	// Irrelevant context
	irrelevantContext := "The weather is nice today. I like to eat pizza on weekends. My favorite color is blue."

	score = evaluator.calculateRelevancyScore(query, irrelevantContext)
	if score > 0.3 {
		t.Errorf("Expected low relevancy score for irrelevant contexts, got %f", score)
	}

	// Empty context
	score = evaluator.calculateRelevancyScore(query, "")
	if score != 0.0 {
		t.Errorf("Expected zero score for empty contexts, got %f", score)
	}
}

func TestFindKeywordMatches(t *testing.T) {
	evaluator := NewRetrievalRelevancyEvaluator(nil)

	query := "artificial intelligence machine learning"
	text := "Artificial Intelligence and Machine Learning are transforming modern technology. AI algorithms can process vast amounts of data to identify patterns and make predictions."

	matches := evaluator.findKeywordMatches(query, text)

	// Should find matches for "artificial", "intelligence", "machine", "learning"
	if len(matches) < 3 { // At least some matches expected
		t.Errorf("Expected more keyword matches, got %d", len(matches))
	}

	// Check that matches are reasonable
	expectedWords := []string{"artificial", "intelligence", "machine", "learning"}
	foundExpected := false

	for _, match := range matches {
		for _, expected := range expectedWords {
			if strings.Contains(strings.ToLower(match), expected) {
				foundExpected = true
				break
			}
		}
	}

	if !foundExpected {
		t.Errorf("Expected to find some of the key terms, got matches: %v", matches)
	}

	// Test with no matches
	noMatchQuery := "xyz123 nonexistent terms"
	noMatchText := "This text contains completely different content about cooking and recipes."

	matches = evaluator.findKeywordMatches(noMatchQuery, noMatchText)
	if len(matches) > 2 { // Allow for some false positives, but not many
		t.Errorf("Expected few or no matches for unrelated content, got %d matches", len(matches))
	}
}

func TestNewSemanticSimilarityEvaluator(t *testing.T) {
	mockModel := &MockJudgeModel{}
	evaluator := NewSemanticSimilarityEvaluator(mockModel)

	if evaluator.Name() != "SemanticSimilarity" {
		t.Errorf("Expected name 'SemanticSimilarity', got %s", evaluator.Name())
	}

	// Test that it implements evaluation.Evaluator interface
	var _ evaluation.Evaluator = evaluator
}

func TestRAGEvaluatorEdgeCases(t *testing.T) {
	// Test all RAG evaluators with edge cases
	evaluators := []struct {
		name string
		eval interface {
			Evaluate(context.Context, string, string, string, map[string]any) (evaluation.EvaluationResult, error)
		}
	}{
		{"context_precision", NewContextPrecisionEvaluator(&MockJudgeModel{})},
		{"context_recall", NewContextRecallEvaluator(&MockJudgeModel{})},
		{"context_utilization", NewContextUtilizationEvaluator(&MockJudgeModel{})},
		{"groundedness", NewGroundednessEvaluator(&MockJudgeModel{})},
		{"retrieval_relevancy", NewRetrievalRelevancyEvaluator(nil)},
		{"semantic_similarity", NewSemanticSimilarityEvaluator(&MockJudgeModel{})},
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

		t.Run(test.name+"_nil_context", func(t *testing.T) {
			result, err := test.eval.Evaluate(ctx, "test query", "test output", "expected", nil)
			if err != nil {
				t.Errorf("%s should handle nil context gracefully, got error: %v", test.name, err)
			}

			// Should return some result
			if result.Score < 0.0 || result.Score > 1.0 {
				t.Errorf("%s should return score in [0,1] range with nil context, got %f", test.name, result.Score)
			}
		})
	}
}

func TestRetrievalRelevancyWithDifferentContextTypes(t *testing.T) {
	evaluator := NewRetrievalRelevancyEvaluator(nil)
	ctx := context.Background()
	query := "What is machine learning?"

	// Test with string context
	stringContext := "Machine learning is a subset of artificial intelligence. It involves training algorithms on data to make predictions."

	result, err := evaluator.Evaluate(ctx, query, "output", "expected",
		map[string]any{"context": stringContext})
	if err != nil {
		t.Fatalf("String slice context should work: %v", err)
	}
	if result.Score < 0.3 {
		t.Errorf("Expected reasonable score for relevant string context, got %f", result.Score)
	}

	// Test with invalid context type (non-string)
	result, err = evaluator.Evaluate(ctx, query, "output", "expected",
		map[string]any{"context": 123})
	if err != nil {
		t.Fatalf("Invalid context type should not error: %v", err)
	}
	if result.Score != 0.0 {
		t.Errorf("Expected zero score for invalid context type, got %f", result.Score)
	}

	// Test with empty context
	result, err = evaluator.Evaluate(ctx, query, "output", "expected",
		map[string]any{"context": ""})
	if err != nil {
		t.Fatalf("Empty context should not error: %v", err)
	}
	if result.Score != 0.0 {
		t.Errorf("Expected zero score for empty context, got %f", result.Score)
	}
}

func TestRetrievalRelevancyScoreCalculation(t *testing.T) {
	evaluator := NewRetrievalRelevancyEvaluator(nil)

	testCases := []struct {
		name         string
		query        string
		context      string
		expectedHigh bool // Whether we expect a high score
		description  string
	}{
		{
			name:         "perfect_match",
			query:        "Paris France capital",
			context:      "Paris is the capital of France",
			expectedHigh: true,
			description:  "Perfect keyword match should score high",
		},
		{
			name:         "partial_match",
			query:        "machine learning algorithms",
			context:      "Machine learning is useful. Algorithms are important",
			expectedHigh: true,
			description:  "Partial matches should score reasonably",
		},
		{
			name:         "no_match",
			query:        "cooking recipes food",
			context:      "Machine learning algorithms. Computer programming",
			expectedHigh: false,
			description:  "No relevant matches should score low",
		},
		{
			name:         "case_insensitive",
			query:        "ARTIFICIAL INTELLIGENCE",
			context:      "artificial intelligence is advancing rapidly",
			expectedHigh: true,
			description:  "Should be case insensitive",
		},
		{
			name:         "multiple_contexts",
			query:        "climate change effects",
			context:      "Climate change affects global temperatures. The effects of climate change are widespread. Environmental changes due to climate shifts",
			expectedHigh: true,
			description:  "Multiple relevant contexts should score high",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			score := evaluator.calculateRelevancyScore(tc.query, tc.context)

			if tc.expectedHigh && score < 0.4 {
				t.Errorf("%s: Expected high score (>= 0.4) but got %f", tc.description, score)
			}
			if !tc.expectedHigh && score > 0.3 {
				t.Errorf("%s: Expected low score (<= 0.3) but got %f", tc.description, score)
			}

			// Score should always be between 0 and 1
			if score < 0.0 || score > 1.0 {
				t.Errorf("Score should be between 0 and 1, got %f", score)
			}
		})
	}
}

func TestFindKeywordMatchesEdgeCases(t *testing.T) {
	evaluator := NewRetrievalRelevancyEvaluator(nil)

	// Test with empty query
	matches := evaluator.findKeywordMatches("", "some text here")
	if len(matches) != 0 {
		t.Errorf("Expected no matches for empty query, got %d", len(matches))
	}

	// Test with empty text
	matches = evaluator.findKeywordMatches("some query", "")
	if len(matches) != 0 {
		t.Errorf("Expected no matches for empty text, got %d", len(matches))
	}

	// Test with special characters
	matches = evaluator.findKeywordMatches("machine-learning AI/ML", "machine-learning and AI/ML are related")
	if len(matches) == 0 {
		t.Error("Expected some matches for special character terms")
	}

	// Test with very short words (they may not be filtered in the current implementation)
	matches = evaluator.findKeywordMatches("a an the", "a text with an article and the rest")
	// The current implementation doesn't filter short words, so expect matches
	if len(matches) == 0 {
		t.Error("Expected some matches even for short words")
	}

	// Test with repeated words
	matches = evaluator.findKeywordMatches("test test test", "this is a test of test functionality for test cases")
	// Should find matches but not duplicate them excessively
	if len(matches) == 0 {
		t.Error("Expected some matches for repeated query words")
	}
}
