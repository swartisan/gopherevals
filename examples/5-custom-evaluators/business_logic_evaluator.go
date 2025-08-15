package main

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
)

// URLValidationEvaluator checks if output contains valid URLs
type URLValidationEvaluator struct {
	metrics.BaseEvaluator
}

func NewURLValidationEvaluator() *URLValidationEvaluator {
	return &URLValidationEvaluator{
		BaseEvaluator: metrics.BaseEvaluator{},
	}
}

func (e *URLValidationEvaluator) Name() string {
	return "URLValidation"
}

func (e *URLValidationEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Simple URL pattern matching
	urlRegex := regexp.MustCompile(`https?://[^\s]+`)
	urls := urlRegex.FindAllString(output, -1)

	score := 1.0
	passed := true
	explanation := "No URLs found"

	if len(urls) > 0 {
		// Basic validation - check for common URL patterns
		validCount := 0
		for _, url := range urls {
			if strings.Contains(url, ".") && len(url) > 10 {
				validCount++
			}
		}
		score = float64(validCount) / float64(len(urls))
		passed = score >= 0.8
		explanation = fmt.Sprintf("Found %d URLs, %d appear valid", len(urls), validCount)
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"url_count":  len(urls),
			"urls_found": urls,
		},
	}, nil
}

// SentimentEvaluator checks if output matches expected sentiment
type SentimentEvaluator struct {
	metrics.BaseEvaluator
	targetSentiment string
}

func NewSentimentEvaluator(targetSentiment string) *SentimentEvaluator {
	return &SentimentEvaluator{
		BaseEvaluator:   metrics.BaseEvaluator{},
		targetSentiment: targetSentiment,
	}
}

func (e *SentimentEvaluator) Name() string {
	return "Sentiment"
}

func (e *SentimentEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Simple keyword-based sentiment analysis
	positiveWords := []string{"great", "excellent", "amazing", "wonderful", "fantastic", "good", "positive", "happy", "love"}
	negativeWords := []string{"bad", "terrible", "awful", "horrible", "hate", "disappointing", "poor", "negative", "sad"}

	output = strings.ToLower(output)

	positiveCount := 0
	negativeCount := 0

	for _, word := range positiveWords {
		if strings.Contains(output, word) {
			positiveCount++
		}
	}

	for _, word := range negativeWords {
		if strings.Contains(output, word) {
			negativeCount++
		}
	}

	var detectedSentiment string
	var score float64

	if positiveCount > negativeCount {
		detectedSentiment = "positive"
		score = float64(positiveCount) / float64(positiveCount+negativeCount)
	} else if negativeCount > positiveCount {
		detectedSentiment = "negative"
		score = float64(negativeCount) / float64(positiveCount+negativeCount)
	} else {
		detectedSentiment = "neutral"
		score = 0.5
	}

	passed := detectedSentiment == e.targetSentiment
	if detectedSentiment == "neutral" && e.targetSentiment != "neutral" {
		score = 0.3 // Neutral when specific sentiment expected
	}

	explanation := fmt.Sprintf("Detected sentiment: %s (target: %s)", detectedSentiment, e.targetSentiment)

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"detected_sentiment": detectedSentiment,
			"target_sentiment":   e.targetSentiment,
			"positive_words":     positiveCount,
			"negative_words":     negativeCount,
		},
	}, nil
}

// ProductDescriptionEvaluator validates product descriptions
type ProductDescriptionEvaluator struct {
	metrics.BaseEvaluator
}

func NewProductDescriptionEvaluator() *ProductDescriptionEvaluator {
	return &ProductDescriptionEvaluator{
		BaseEvaluator: metrics.BaseEvaluator{},
	}
}

func (e *ProductDescriptionEvaluator) Name() string {
	return "ProductDescription"
}

func (e *ProductDescriptionEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	score := 0.0
	criteria := make(map[string]bool)

	// Check for key product description elements
	criteria["has_features"] = strings.Contains(strings.ToLower(output), "feature") ||
		strings.Contains(strings.ToLower(output), "benefit")

	criteria["appropriate_length"] = len(strings.Fields(output)) >= 10 && len(strings.Fields(output)) <= 100

	criteria["professional_tone"] = !strings.Contains(strings.ToLower(output), "lol") &&
		!strings.Contains(strings.ToLower(output), "omg")

	criteria["mentions_quality"] = strings.Contains(strings.ToLower(output), "quality") ||
		strings.Contains(strings.ToLower(output), "premium") ||
		strings.Contains(strings.ToLower(output), "excellent")

	// Calculate score based on criteria met
	met := 0
	total := len(criteria)
	for _, satisfied := range criteria {
		if satisfied {
			met++
		}
	}

	score = float64(met) / float64(total)
	passed := score >= 0.75

	explanation := fmt.Sprintf("Product description criteria met: %d/%d", met, total)

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"criteria_met":   met,
			"total_criteria": total,
			"criteria":       criteria,
		},
	}, nil
}

// PricingValidationEvaluator validates pricing information
type PricingValidationEvaluator struct {
	metrics.BaseEvaluator
}

func NewPricingValidationEvaluator() *PricingValidationEvaluator {
	return &PricingValidationEvaluator{
		BaseEvaluator: metrics.BaseEvaluator{},
	}
}

func (e *PricingValidationEvaluator) Name() string {
	return "PricingValidation"
}

func (e *PricingValidationEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Look for price patterns
	priceRegex := regexp.MustCompile(`\$\d+(?:\.\d{2})?`)
	prices := priceRegex.FindAllString(output, -1)

	score := 0.0
	passed := false
	explanation := "No valid pricing found"

	if len(prices) > 0 {
		// Validate price format and reasonableness
		validPrices := 0
		for _, priceStr := range prices {
			// Remove $ and convert to float
			priceValue, err := strconv.ParseFloat(strings.TrimPrefix(priceStr, "$"), 64)
			if err == nil && priceValue > 0 && priceValue < 10000 { // Reasonable price range
				validPrices++
			}
		}

		score = float64(validPrices) / float64(len(prices))
		passed = score >= 0.8
		explanation = fmt.Sprintf("Found %d prices, %d valid", len(prices), validPrices)
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"prices_found": prices,
			"price_count":  len(prices),
		},
	}, nil
}

// CompositeEvaluator combines multiple evaluators with weights
type CompositeEvaluator struct {
	metrics.BaseEvaluator
	name          string
	subEvaluators []evaluation.Evaluator
	weights       []float64
}

func NewCompositeEvaluator(name string, subEvaluators []evaluation.Evaluator, weights []float64) *CompositeEvaluator {
	return &CompositeEvaluator{
		BaseEvaluator: metrics.BaseEvaluator{},
		name:          name,
		subEvaluators: subEvaluators,
		weights:       weights,
	}
}

func (e *CompositeEvaluator) Name() string {
	return e.name
}

func (e *CompositeEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	if len(e.subEvaluators) != len(e.weights) {
		return evaluation.EvaluationResult{}, fmt.Errorf("number of evaluators must match number of weights")
	}

	totalScore := 0.0
	totalWeight := 0.0
	subResults := make(map[string]evaluation.EvaluationResult)

	for i, evaluator := range e.subEvaluators {
		result, err := evaluator.Evaluate(ctx, input, output, expected, contextData)
		if err != nil {
			return evaluation.EvaluationResult{}, fmt.Errorf("sub-evaluator %s failed: %w", evaluator.Name(), err)
		}

		weight := e.weights[i]
		totalScore += result.Score * weight
		totalWeight += weight
		subResults[evaluator.Name()] = result
	}

	finalScore := totalScore / totalWeight
	passed := finalScore >= 0.7 // Default threshold for composite

	explanation := fmt.Sprintf("Composite score: %.3f (weighted average of %d evaluators)", finalScore, len(e.subEvaluators))

	return evaluation.EvaluationResult{
		Score:       finalScore,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"sub_results": subResults,
			"weights":     e.weights,
			"final_score": finalScore,
		},
	}, nil
}

// ConsistencyEvaluator tracks consistency across multiple evaluations
type ConsistencyEvaluator struct {
	metrics.BaseEvaluator
	threshold       float64
	previousScores  []float64
	evaluationCount int
}

func NewConsistencyEvaluator(threshold float64) *ConsistencyEvaluator {
	return &ConsistencyEvaluator{
		BaseEvaluator:   metrics.BaseEvaluator{},
		threshold:       threshold,
		previousScores:  make([]float64, 0),
		evaluationCount: 0,
	}
}

func (e *ConsistencyEvaluator) Name() string {
	return "Consistency"
}

func (e *ConsistencyEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Simple consistency check based on output length as a proxy
	currentScore := float64(len(strings.Fields(output))) / 100.0 // Normalize
	if currentScore > 1.0 {
		currentScore = 1.0
	}

	e.previousScores = append(e.previousScores, currentScore)
	e.evaluationCount++

	var consistencyScore float64 = 1.0
	if len(e.previousScores) > 1 {
		// Calculate variance as consistency measure
		mean := 0.0
		for _, score := range e.previousScores {
			mean += score
		}
		mean /= float64(len(e.previousScores))

		variance := 0.0
		for _, score := range e.previousScores {
			variance += (score - mean) * (score - mean)
		}
		variance /= float64(len(e.previousScores))

		// Convert variance to consistency (lower variance = higher consistency)
		consistencyScore = 1.0 / (1.0 + variance*10) // Scale factor for sensitivity
	}

	passed := consistencyScore >= e.threshold
	explanation := fmt.Sprintf("Consistency score: %.3f (evaluation %d)", consistencyScore, e.evaluationCount)

	return evaluation.EvaluationResult{
		Score:       consistencyScore,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"evaluation_count": e.evaluationCount,
			"current_score":    currentScore,
			"previous_scores":  append([]float64(nil), e.previousScores...), // Copy slice
		},
	}, nil
}
