// Package evaluators provides RAG-specific evaluation metrics for the GopherEvals
// framework. These evaluators are designed to assess Retrieval-Augmented Generation
// systems by measuring context utilization, retrieval quality, and answer grounding.
//
// RAG evaluators include:
//   - ContextPrecisionEvaluator: Measures relevance of retrieved context
//   - ContextRecallEvaluator: Measures completeness of retrieved context
//   - ContextUtilizationEvaluator: Measures how well context is used in response
//   - GroundednessEvaluator: Measures factual grounding in provided context
//   - RetrievalRelevancyEvaluator: Evaluates retrieval system performance
//
// These evaluators support both rule-based and LLM-as-judge evaluation patterns
// and are designed for production RAG applications.
package metrics

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// ContextPrecisionEvaluator measures the precision of retrieved context
type ContextPrecisionEvaluator struct {
	*LLMJudgeEvaluator
}

// NewContextPrecisionEvaluator creates a new context precision evaluator
func NewContextPrecisionEvaluator(judgeModel evaluation.Model) *ContextPrecisionEvaluator {
	rubric := `You are evaluating the precision of retrieved context for a RAG system.

Context Precision measures how relevant the retrieved context is to answering the question.
High precision means most of the retrieved information is useful for answering the query.

Evaluate based on:
- Relevance of each piece of retrieved context to the question
- Signal-to-noise ratio in the context
- Whether irrelevant information could confuse the model

The context should be provided in the 'context' field.

Score on a scale of 1-5:
- 1: Mostly irrelevant context (high noise, low signal)
- 2: Some relevant context mixed with irrelevant information
- 3: Moderately relevant context with some noise
- 4: Mostly relevant context with minimal noise
- 5: Highly relevant and precise context`

	return &ContextPrecisionEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("ContextPrecision", judgeModel, rubric, [2]int{1, 5}),
	}
}

// ContextRecallEvaluator measures the recall of retrieved context
type ContextRecallEvaluator struct {
	*LLMJudgeEvaluator
}

// NewContextRecallEvaluator creates a new context recall evaluator
func NewContextRecallEvaluator(judgeModel evaluation.Model) *ContextRecallEvaluator {
	rubric := `You are evaluating the recall of retrieved context for a RAG system.

Context Recall measures how complete the retrieved context is for answering the question.
High recall means all necessary information to answer the question is present.

Evaluate based on:
- Whether all key information needed to answer the question is present
- Completeness of information across different aspects of the query
- Missing critical details that would improve the answer

The context should be provided in the 'context' field.
If an expected answer is provided, use it to assess what information should be present.

Score on a scale of 1-5:
- 1: Critical information missing (cannot properly answer)
- 2: Important information missing (incomplete answer)
- 3: Some information missing (adequate but not comprehensive)
- 4: Most information present (good coverage)
- 5: Complete information present (comprehensive coverage)`

	return &ContextRecallEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("ContextRecall", judgeModel, rubric, [2]int{1, 5}),
	}
}

// ContextUtilizationEvaluator measures how well the context is utilized in the response
type ContextUtilizationEvaluator struct {
	*LLMJudgeEvaluator
}

// NewContextUtilizationEvaluator creates a new context utilization evaluator
func NewContextUtilizationEvaluator(judgeModel evaluation.Model) *ContextUtilizationEvaluator {
	rubric := `You are evaluating how effectively the retrieved context was utilized in generating the response.

Context Utilization measures:
- Whether relevant information from context was incorporated into the answer
- How well the model synthesized information from multiple context sources
- Whether the model ignored useful context information
- Quality of information integration and synthesis

Evaluate based on:
- Percentage of relevant context information used in the response
- Quality of synthesis across multiple context pieces
- Whether key facts from context are reflected in the answer
- Appropriate attribution or grounding to context

Score on a scale of 1-5:
- 1: Poor utilization (ignored most relevant context)
- 2: Low utilization (used some context but missed key information)
- 3: Moderate utilization (used context reasonably well)
- 4: Good utilization (effectively used most relevant context)
- 5: Excellent utilization (optimal synthesis and integration)`

	return &ContextUtilizationEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("ContextUtilization", judgeModel, rubric, [2]int{1, 5}),
	}
}

// GroundednessEvaluator measures factual grounding in provided context
type GroundednessEvaluator struct {
	*LLMJudgeEvaluator
}

// NewGroundednessEvaluator creates a new groundedness evaluator
func NewGroundednessEvaluator(judgeModel evaluation.Model) *GroundednessEvaluator {
	rubric := `You are evaluating the groundedness of a response in the provided context.

Groundedness measures whether the response is factually supported by the given context.
A well-grounded response:
- Makes only claims that can be verified from the context
- Does not introduce unsupported facts or assertions
- Properly attributes information to the source context
- Avoids speculation beyond what the context supports

Evaluate based on:
- All factual claims in the response are supported by context
- No hallucinated or fabricated information
- Proper distinction between what is known vs. unknown
- Conservative approach to claims not explicitly in context

Score on a scale of 1-5:
- 1: Poorly grounded (many unsupported claims)
- 2: Somewhat grounded (several unsupported assertions)
- 3: Moderately grounded (some unsupported details)
- 4: Well grounded (minor unsupported elements)
- 5: Fully grounded (all claims supported by context)`

	return &GroundednessEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("Groundedness", judgeModel, rubric, [2]int{1, 5}),
	}
}

// RetrievalRelevancyEvaluator evaluates retrieval system performance
type RetrievalRelevancyEvaluator struct {
	BaseEvaluator
	keywordWeights map[string]float64
}

// NewRetrievalRelevancyEvaluator creates a new retrieval relevancy evaluator
func NewRetrievalRelevancyEvaluator(keywordWeights map[string]float64) *RetrievalRelevancyEvaluator {
	if keywordWeights == nil {
		keywordWeights = make(map[string]float64)
	}

	return &RetrievalRelevancyEvaluator{
		BaseEvaluator: BaseEvaluator{
			name:      "RetrievalRelevancy",
			threshold: 0.7,
		},
		keywordWeights: keywordWeights,
	}
}

// Evaluate measures retrieval relevancy using keyword matching and semantic overlap
func (e *RetrievalRelevancyEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Extract context from contextData
	contextStr, ok := contextData["context"].(string)
	if !ok || contextStr == "" {
		return evaluation.EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: "No context provided for retrieval evaluation",
			Metadata:    map[string]interface{}{},
		}, nil
	}

	// Calculate relevancy score based on keyword overlap and semantic similarity
	score := e.calculateRelevancyScore(input, contextStr)
	passed := score >= e.threshold

	explanation := fmt.Sprintf("Retrieval relevancy score: %.2f", score)
	if !passed {
		explanation += " (below threshold)"
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"context_length":  len(contextStr),
			"input_length":    len(input),
			"keyword_matches": e.findKeywordMatches(input, contextStr),
		},
	}, nil
}

func (e *RetrievalRelevancyEvaluator) calculateRelevancyScore(query, context string) float64 {
	queryLower := strings.ToLower(query)
	contextLower := strings.ToLower(context)

	// Basic keyword matching score
	queryWords := strings.Fields(queryLower)
	contextWords := strings.Fields(contextLower)

	// Create word frequency maps
	queryWordMap := make(map[string]int)
	contextWordMap := make(map[string]int)

	for _, word := range queryWords {
		queryWordMap[word]++
	}

	for _, word := range contextWords {
		contextWordMap[word]++
	}

	// Calculate overlap score
	var overlapScore float64
	var totalQueryWords float64

	for word, queryCount := range queryWordMap {
		weight := 1.0
		if w, exists := e.keywordWeights[word]; exists {
			weight = w
		}

		totalQueryWords += float64(queryCount) * weight

		if contextCount, exists := contextWordMap[word]; exists {
			// Use minimum to avoid over-counting
			matchCount := math.Min(float64(queryCount), float64(contextCount))
			overlapScore += matchCount * weight
		}
	}

	if totalQueryWords == 0 {
		return 0.0
	}

	return overlapScore / totalQueryWords
}

func (e *RetrievalRelevancyEvaluator) findKeywordMatches(query, context string) []string {
	queryLower := strings.ToLower(query)
	contextLower := strings.ToLower(context)

	queryWords := strings.Fields(queryLower)
	matches := []string{}

	for _, word := range queryWords {
		if strings.Contains(contextLower, word) {
			matches = append(matches, word)
		}
	}

	return matches
}

// SemanticSimilarityEvaluator measures semantic similarity between query and context
type SemanticSimilarityEvaluator struct {
	*LLMJudgeEvaluator
}

// NewSemanticSimilarityEvaluator creates a new semantic similarity evaluator
func NewSemanticSimilarityEvaluator(judgeModel evaluation.Model) *SemanticSimilarityEvaluator {
	rubric := `You are evaluating the semantic similarity between a query and retrieved context.

Semantic Similarity measures how closely related the query and context are in meaning,
even if they don't share exact keywords.

Consider:
- Conceptual overlap between query and context
- Whether context addresses the same domain/topic as query
- Semantic relationships and synonyms
- Overall topical alignment

Score on a scale of 1-5:
- 1: Completely unrelated (different topics/domains)
- 2: Weakly related (some distant connection)
- 3: Moderately related (same general domain)
- 4: Strongly related (closely aligned topics)
- 5: Highly related (direct semantic match)`

	return &SemanticSimilarityEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("SemanticSimilarity", judgeModel, rubric, [2]int{1, 5}),
	}
}
