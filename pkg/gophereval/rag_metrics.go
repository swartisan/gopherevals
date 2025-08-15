package gophereval

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// RAGASBuilder builds a comprehensive RAG evaluation suite
type RAGASBuilder struct {
	model                Model
	contextPrecision     bool
	contextRecall        bool
	faithfulness         bool
	answerRelevancy      bool
	contextUtilization   bool
	threshold            float64
}

// NewRAGAS creates a new RAGAS evaluation builder
func NewRAGAS(model Model) *RAGASBuilder {
	return &RAGASBuilder{
		model:     model,
		threshold: 0.7,
	}
}

// Components enables specific RAGAS components
func (b *RAGASBuilder) Components(contextPrecision, faithfulness, relevancy bool) *RAGASBuilder {
	b.contextPrecision = contextPrecision
	b.faithfulness = faithfulness
	b.answerRelevancy = relevancy
	return b
}

// Threshold sets the passing threshold
func (b *RAGASBuilder) Threshold(threshold float64) *RAGASBuilder {
	b.threshold = threshold
	return b
}

// Build creates the RAGAS metric suite
func (b *RAGASBuilder) Build() Metric {
	return &RAGASMetric{
		BaseMetric:         NewBaseMetric("RAGAS", b.threshold),
		model:              b.model,
		contextPrecision:   b.contextPrecision,
		faithfulness:       b.faithfulness,
		answerRelevancy:    b.answerRelevancy,
		contextUtilization: b.contextUtilization,
	}
}

// RAGASMetric implements comprehensive RAG evaluation
type RAGASMetric struct {
	BaseMetric
	model              Model
	contextPrecision   bool
	contextRecall      bool
	faithfulness       bool
	answerRelevancy    bool
	contextUtilization bool
}

// Evaluate runs the RAGAS evaluation suite
func (m *RAGASMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	start := time.Now()
	
	if m.model == nil {
		return EvaluationResult{}, fmt.Errorf("judge model not configured for RAGAS evaluation")
	}
	
	scores := make(map[string]float64)
	explanations := []string{}
	
	// Evaluate context precision if enabled
	if m.contextPrecision && len(testCase.Context) > 0 {
		score, explanation := m.evaluateContextPrecision(ctx, testCase)
		scores["context_precision"] = score
		explanations = append(explanations, fmt.Sprintf("Context Precision: %.2f - %s", score, explanation))
	}
	
	// Evaluate faithfulness if enabled
	if m.faithfulness && len(testCase.Context) > 0 {
		score, explanation := m.evaluateFaithfulness(ctx, testCase)
		scores["faithfulness"] = score
		explanations = append(explanations, fmt.Sprintf("Faithfulness: %.2f - %s", score, explanation))
	}
	
	// Evaluate answer relevancy if enabled
	if m.answerRelevancy {
		score, explanation := m.evaluateAnswerRelevancy(ctx, testCase)
		scores["answer_relevancy"] = score
		explanations = append(explanations, fmt.Sprintf("Answer Relevancy: %.2f - %s", score, explanation))
	}
	
	// Calculate average score
	totalScore := 0.0
	for _, score := range scores {
		totalScore += score
	}
	avgScore := totalScore / float64(len(scores))
	
	passed := avgScore >= m.threshold
	
	return EvaluationResult{
		Score:       avgScore,
		Passed:      passed,
		Explanation: strings.Join(explanations, "; "),
		Duration:    time.Since(start),
		Metadata: map[string]interface{}{
			"component_scores": scores,
			"judge_model":      m.model.GetModelName(),
		},
	}, nil
}

// evaluateContextPrecision checks if retrieved context is precise
func (m *RAGASMetric) evaluateContextPrecision(ctx context.Context, testCase LLMTestCase) (float64, string) {
	// Simplified implementation
	if testCase.RetrievalScore > 0 {
		return testCase.RetrievalScore, "Using provided retrieval score"
	}
	
	// Check if context is relevant to the input
	contextStr := strings.Join(testCase.Context, " ")
	if strings.Contains(strings.ToLower(contextStr), strings.ToLower(testCase.Input)) {
		return 0.8, "Context appears relevant to query"
	}
	
	return 0.5, "Context relevance unclear"
}

// evaluateFaithfulness checks if output is faithful to context
func (m *RAGASMetric) evaluateFaithfulness(ctx context.Context, testCase LLMTestCase) (float64, string) {
	// Check if output claims are supported by context
	contextStr := strings.ToLower(strings.Join(testCase.Context, " "))
	outputLower := strings.ToLower(testCase.ActualOutput)
	
	// Simple heuristic: check if key terms from output appear in context
	outputWords := strings.Fields(outputLower)
	supportedWords := 0
	
	for _, word := range outputWords {
		if len(word) > 4 && strings.Contains(contextStr, word) {
			supportedWords++
		}
	}
	
	if len(outputWords) > 0 {
		score := float64(supportedWords) / float64(len(outputWords))
		if score > 0.3 {
			return min(score*1.5, 1.0), "Output appears grounded in context"
		}
	}
	
	return 0.3, "Limited grounding in context"
}

// evaluateAnswerRelevancy checks if answer is relevant to question
func (m *RAGASMetric) evaluateAnswerRelevancy(ctx context.Context, testCase LLMTestCase) (float64, string) {
	// Check if output addresses the input question
	inputLower := strings.ToLower(testCase.Input)
	outputLower := strings.ToLower(testCase.ActualOutput)
	
	// Simple heuristic: check for question keywords in answer
	questionWords := strings.Fields(inputLower)
	relevantWords := 0
	
	for _, word := range questionWords {
		if len(word) > 3 && strings.Contains(outputLower, word) {
			relevantWords++
		}
	}
	
	if len(questionWords) > 0 {
		score := float64(relevantWords) / float64(len(questionWords))
		if score > 0.3 {
			return min(score*1.5, 1.0), "Answer addresses the question"
		}
	}
	
	return 0.3, "Answer may not fully address the question"
}

// ContextPrecision creates a context precision metric
func ContextPrecision(threshold float64, model Model) Metric {
	return &ContextPrecisionMetric{
		BaseMetric: NewBaseMetric("ContextPrecision", threshold),
		model:      model,
	}
}

// ContextPrecisionMetric evaluates context precision
type ContextPrecisionMetric struct {
	BaseMetric
	model Model
}

// Evaluate checks context precision
func (m *ContextPrecisionMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	start := time.Now()
	
	if len(testCase.Context) == 0 {
		return EvaluationResult{
			Score:       0,
			Passed:      false,
			Explanation: "No context provided",
			Duration:    time.Since(start),
		}, nil
	}
	
	// Use retrieval score if provided
	score := 0.5
	if testCase.RetrievalScore > 0 {
		score = testCase.RetrievalScore
	}
	
	passed := score >= m.threshold
	
	return EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: fmt.Sprintf("Context precision score: %.2f", score),
		Duration:    time.Since(start),
		Metadata: map[string]interface{}{
			"context_count": len(testCase.Context),
		},
	}, nil
}

// Groundedness creates a groundedness metric
func Groundedness(threshold float64, model Model) Metric {
	return &GroundednessMetric{
		BaseMetric: NewBaseMetric("Groundedness", threshold),
		model:      model,
	}
}

// GroundednessMetric evaluates if output is grounded in context
type GroundednessMetric struct {
	BaseMetric
	model Model
}

// Evaluate checks groundedness
func (m *GroundednessMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	start := time.Now()
	
	if len(testCase.Context) == 0 {
		return EvaluationResult{
			Score:       0,
			Passed:      false,
			Explanation: "No context provided for grounding evaluation",
			Duration:    time.Since(start),
		}, nil
	}
	
	// Simple grounding check
	contextStr := strings.ToLower(strings.Join(testCase.Context, " "))
	outputLower := strings.ToLower(testCase.ActualOutput)
	
	// Check overlap between output and context
	outputWords := strings.Fields(outputLower)
	groundedWords := 0
	
	for _, word := range outputWords {
		if len(word) > 4 && strings.Contains(contextStr, word) {
			groundedWords++
		}
	}
	
	score := 0.3 // Base score
	if len(outputWords) > 0 {
		score = min(float64(groundedWords)/float64(len(outputWords))*2, 1.0)
	}
	
	passed := score >= m.threshold
	
	return EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: fmt.Sprintf("Groundedness score: %.2f", score),
		Duration:    time.Since(start),
		Metadata: map[string]interface{}{
			"grounded_terms": groundedWords,
			"total_terms":    len(outputWords),
		},
	}, nil
}